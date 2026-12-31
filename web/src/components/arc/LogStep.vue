<template>
  <div ref="root" class="step">
    <button type="button" class="head" :aria-expanded="opened" @click="$emit('toggle')">
      <ArcIcon
        name="right"
        :size="16"
        class="text-[#76828d] transition-transform"
        :class="{ 'rotate-90': opened, invisible: !step.started && !opened }"
      />
      <StatusIcon :status="step.state" />
      <span class="truncate font-medium">{{ step.name }}</span>
      <span v-if="step.type === 'service'" class="rounded bg-white/8 px-1.5 text-xs text-[#a9b4be]">{{
        $t('arc.job.service')
      }}</span>
      <span v-if="step.exit_code" class="text-xs text-[#ff7a5e]">{{
        $t('arc.job.exit', { code: step.exit_code })
      }}</span>
      <LiveDuration v-if="step.started" :of="step" class="ml-auto text-xs text-[#a9b4be]" />
    </button>
    <div v-if="opened" class="body">
      <div v-if="lines.length > 0" class="tools">
        <button
          v-if="folds"
          type="button"
          class="tool"
          :title="$t(anyClosed ? 'arc.job.expand_all' : 'arc.job.collapse_all')"
          @click="foldAll"
        >
          <ArcIcon :name="anyClosed ? 'expand' : 'collapse'" :size="15" />
        </button>
        <CopyButton class="tool" :title="$t('arc.job.copy')" :text="() => lines.map((l) => l.text).join('\n')" />
        <a class="tool" :href="downloadUrl" :title="$t('arc.job.raw')" :aria-label="$t('arc.job.raw')"
          ><ArcIcon name="download" :size="15"
        /></a>
        <button
          v-if="permissions.push && step.finished"
          type="button"
          class="tool"
          :title="$t('arc.job.delete_log')"
          :aria-label="$t('arc.job.delete_log')"
          @click="remove"
        >
          <ArcIcon name="trash" :size="15" />
        </button>
      </div>
      <p v-if="failed" class="note">
        {{ $t('arc.job.load_failed') }}
        <button type="button" class="cursor-pointer underline" @click="load">{{ $t('arc.job.retry') }}</button>
      </p>
      <p v-else-if="message" class="note">{{ message }}</p>
      <div v-else-if="!ready" class="flex flex-col gap-2.5 px-5 py-4">
        <span
          v-for="i in 4"
          :key="i"
          class="h-3 animate-pulse rounded bg-white/7"
          :style="{ width: `${25 + ((i * 23) % 50)}%` }"
        />
      </div>
      <div v-else class="log" :class="{ times, nowrap: !wrap }">
        <button
          v-if="hiddenHead > 0"
          type="button"
          class="note w-full cursor-pointer text-left underline"
          @click="limit += PAGE"
        >
          {{ $t('arc.job.earlier', { n: Math.min(PAGE, hiddenHead) }) }}
        </button>
        <div
          v-for="c in chunks"
          :key="c[0].n"
          class="chunk"
          :style="{ containIntrinsicSize: `auto ${c.length * 21}px` }"
        >
          <div
            v-for="l in c"
            :id="`s${step.pid}L${l.n}`"
            :key="l.n"
            class="ln"
            :class="[
              l.level ?? noted.get(l.n),
              { cmd: l.command, group: l.isGroup, on: l.n === marked, hit: isHit(l) },
            ]"
          >
            <router-link
              class="no"
              :to="{ name: 'repo-pipeline', params: { stepId: step.pid }, hash: `#L${l.n}` }"
              replace
              :aria-label="$t('arc.job.line_link', { n: l.n })"
              >{{ l.n }}</router-link
            >
            <time v-if="times" class="at">{{ clock(l.time) }}</time>
            <button v-if="l.isGroup" type="button" class="fold" :aria-expanded="!closed.has(l.n)" @click="flip(l.n)">
              <ArcIcon
                name="right"
                :size="13"
                class="transition-transform"
                :class="{ 'rotate-90': !closed.has(l.n), invisible: l.size === 0 }"
              />
              <!-- eslint-disable-next-line vue/no-v-html -->
              <span class="tx" v-html="l.html" />
              <span v-if="closed.has(l.n) && l.size > 0" class="shrink-0 text-[#76828d]">{{
                $t('arc.job.lines', { n: l.size })
              }}</span>
            </button>
            <!-- eslint-disable-next-line vue/no-v-html -->
            <span v-else class="tx" v-html="l.html" />
          </div>
        </div>
      </div>
      <p v-if="step.error" class="note text-[#ff7a5e]!">{{ step.error }}</p>
    </div>
  </div>
</template>

<script lang="ts" setup>
import '~/style/console.css';

import { useStorage } from '@vueuse/core';
import { decode } from 'js-base64';
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, triggerRef, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import useApiClient from '~/compositions/useApiClient';
import { confirmAction } from '~/compositions/useConfirm';
import { requiredInject } from '~/compositions/useInjectProvide';
import useUserConfig from '~/compositions/useUserConfig';
import type { Pipeline, PipelineLog, PipelineStep } from '~/lib/api/types';
import type { LogLine } from '~/lib/log';
import { closedByDefault, isHidden, LogParser } from '~/lib/log';
import { isActive, isFailed } from '~/lib/status';

import ArcIcon from './ArcIcon.vue';
import CopyButton from './CopyButton.vue';
import LiveDuration from './LiveDuration.vue';
import StatusIcon from './StatusIcon.vue';

const props = defineProps<{ step: PipelineStep; run: Pipeline; opened: boolean; find: string }>();
defineEmits<{ (event: 'toggle'): void }>();

const PAGE = 5000; // 한 번에 그리는 줄 수. 나머지는 위에서 더 펼친다
const CHUNK = 200;

const { t, locale } = useI18n();
const route = useRoute();
const api = useApiClient();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const extras = requiredInject('extras');
const { userConfig } = useUserConfig();
const times = useStorage('arc:log-times', false);
const wrap = useStorage('arc:log-wrap', true);
const root = useTemplateRef('root');

let parser = new LogParser();
const lines = shallowRef<LogLine[]>(parser.lines);
const closed = ref(new Set<number>());
const ready = ref(false);
const failed = ref(false);
const limit = ref(PAGE);
const marked = ref(0);
let stream: EventSource | undefined;
let loading: Promise<void> | undefined;

const message = computed(() => {
  if (!props.step.started) {
    return t(isActive(props.step.state) ? 'arc.job.not_started' : 'arc.job.skipped');
  }
  return ready.value && lines.value.length === 0 && !isActive(props.step.state) ? t('arc.job.no_log') : '';
});

const add = (l: PipelineLog) => parser.push(l.line + 1, l.time, l.data ? decode(l.data) : '');

// 화면 아래쪽을 보고 있을 때만 새 줄을 따라 내려간다
const scroller = () =>
  (root.value?.closest('[data-scroller]') ?? document.getElementById('scroll-component')) as HTMLElement | null;
const atBottom = () => {
  const s = scroller();
  return s !== null && s.scrollHeight - s.scrollTop - s.clientHeight < 80;
};

let paint = 0;
function show() {
  cancelAnimationFrame(paint);
  paint = requestAnimationFrame(async () => {
    const follow = props.opened && isActive(props.step.state) && atBottom();
    ready.value = true;
    triggerRef(lines);
    if (follow) {
      await nextTick();
      const s = scroller();
      s?.scrollTo({ top: s.scrollHeight });
    }
  });
}

function reset() {
  stream?.close();
  stream = undefined;
  parser = new LogParser();
  lines.value = parser.lines;
  closed.value = new Set();
  failed.value = false;
}

async function fetchAll() {
  reset();
  try {
    const all = await api.getLogs(repo.value.id, props.run.number, props.step.id);
    (all ?? []).forEach(add);
    closed.value = closedByDefault(
      parser.lines,
      isFailed(props.step.state),
      userConfig.value.collapseLogGroupsByDefault,
    );
    ready.value = true;
    triggerRef(lines);
  } catch {
    failed.value = true;
    loading = undefined;
  }
}

function follow() {
  reset();
  stream = api.streamLogs(repo.value.id, props.run.number, props.step.id, (l) => {
    // 연결이 끊겼다 이어지면 서버가 처음부터 다시 보낸다
    if (l.line + 1 > (parser.lines.at(-1)?.n ?? 0)) {
      add(l);
      show();
    }
  });
}

async function load() {
  if (!props.step.started || loading) {
    return loading;
  }
  loading = isActive(props.step.state) ? Promise.resolve(follow()) : fetchAll();
  return loading;
}

watch(
  () => [props.opened, props.step.started] as const,
  ([open]) => {
    if (open) {
      void load();
    }
  },
  { immediate: true },
);
// 끝나면 전체 로그를 한 번 다시 받아 빠진 줄 없이 정리한다
watch(
  () => props.step.state,
  (state, before) => {
    if (isActive(before) && !isActive(state) && loading) {
      loading = fetchAll();
    }
  },
);
onBeforeUnmount(() => {
  stream?.close();
  cancelAnimationFrame(paint);
});

// ── 그릴 줄 고르기 ───────────────────────────────────────
const visible = computed(() =>
  closed.value.size === 0 ? lines.value.slice() : lines.value.filter((l) => !isHidden(l, closed.value)),
);
const hiddenHead = computed(() => Math.max(0, visible.value.length - limit.value));
const chunks = computed(() => {
  const list = hiddenHead.value > 0 ? visible.value.slice(hiddenHead.value) : visible.value;
  return Array.from({ length: Math.ceil(list.length / CHUNK) }, (_, i) => list.slice(i * CHUNK, (i + 1) * CHUNK));
});

const folds = computed(() => lines.value.some((l) => l.isGroup && l.size > 0));
const anyClosed = computed(() => closed.value.size > 0);
function flip(n: number) {
  const next = new Set(closed.value);
  if (!next.delete(n)) {
    next.add(n);
  }
  closed.value = next;
}
function foldAll() {
  closed.value = anyClosed.value
    ? new Set()
    : new Set(lines.value.filter((l) => l.isGroup && l.size > 0).map((l) => l.n));
}

// 오류 목록이 가리키는 줄은 도구가 찍은 평범한 글자여도 색을 입힌다
const noted = computed(
  () =>
    new Map(
      extras.value?.annotations
        .filter((a) => a.step_pid === props.step.pid && a.log_line)
        .map((a) => [a.log_line!, a.level]),
    ),
);

const needle = computed(() => (props.find.length > 1 ? props.find.toLowerCase() : ''));
const isHit = (l: LogLine) => needle.value !== '' && l.text.toLowerCase().includes(needle.value);

const clock = (sec: number) =>
  new Date(((props.step.started ?? 0) + sec) * 1000).toLocaleTimeString(locale.value, { hour12: false });

const downloadUrl = computed(() => `/api/repos/${repo.value.id}/logs/${props.run.number}/${props.step.id}/download`);

async function remove() {
  if (
    await confirmAction({
      title: t('arc.job.delete_log_ask', { step: props.step.name }),
      text: t('arc.job.delete_log_text'),
      action: t('arc.job.delete_log'),
      danger: true,
    })
  ) {
    await api.deleteLogs(repo.value.id, props.run.number, props.step.id);
    reset();
  }
}

watch(
  () => [route.params.stepId, route.hash],
  ([pid, hash]) => (marked.value = Number(pid) === props.step.pid ? Number(String(hash).slice(2)) || 0 : 0),
  { immediate: true },
);

defineExpose({
  load,
  matches(q: string) {
    const s = q.toLowerCase();
    return lines.value.filter((l) => l.text.toLowerCase().includes(s)).map((l) => l.n);
  },
  // 접힌 묶음과 잘린 앞부분을 펴서 그 줄을 화면 가운데에 놓는다
  async reveal(line: number) {
    await load();
    const target = lines.value.find((l) => l.n === line);
    if (target) {
      const next = new Set(closed.value);
      for (let g = target.group; g; g = g.group) {
        next.delete(g.n);
      }
      closed.value = next;
      marked.value = line;
      await nextTick();
      const index = visible.value.indexOf(target);
      if (index < hiddenHead.value) {
        limit.value = visible.value.length - index + 50;
      }
      await nextTick();
      document.getElementById(`s${props.step.pid}L${line}`)?.scrollIntoView({ block: 'center' });
    } else {
      root.value?.scrollIntoView({ block: 'nearest' });
    }
  },
});
</script>

<style scoped>
.step + .step {
  border-top: 1px solid #ffffff12;
}
.head {
  position: sticky;
  top: 58px;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  width: 100%;
  min-height: 42px;
  padding: 0 1rem 0 0.7rem;
  cursor: pointer;
  border-radius: 12px;
  font-size: 0.875rem;
  text-align: left;
}
.head:hover {
  background: #ffffff0d;
}
.head[aria-expanded='true'] {
  /* 펼친 단계의 제목은 화면 위에 붙어 있고 로그가 밑으로 지나간다 */
  background: color-mix(in srgb, var(--code) 82%, transparent);
  backdrop-filter: blur(14px);
  border-radius: 12px 12px 0 0;
}
.body {
  position: relative;
  padding-bottom: 0.75rem;
}
.tools {
  position: absolute;
  top: 0.15rem;
  right: 0.75rem;
  z-index: 4;
  display: flex;
  border-radius: 8px;
  background: #12171ce6;
  opacity: 0;
  transition: opacity 0.15s;
}
.body:is(:hover, :focus-within) .tools {
  opacity: 1;
}
.tool {
  display: grid;
  place-items: center;
  width: 30px;
  height: 28px;
  padding: 0;
  cursor: pointer;
  border: 0;
  border-radius: 7px;
  background: none;
  color: #a9b4be;
}
.tool:hover {
  background: #ffffff14 !important;
  color: #fff;
}
.note {
  padding: 0.6rem 1.25rem;
  font-size: 0.8125rem;
  color: #8b96a1;
}
.log {
  font: 12.5px/21px var(--font-mono);
}
/* 화면 밖의 줄은 그리지 않는다. 수천 줄이어도 스크롤이 부드럽다 */
.chunk {
  content-visibility: auto;
}
.log.nowrap {
  overflow-x: auto;
}
.log.nowrap .chunk {
  width: max-content;
  min-width: 100%;
}
.ln {
  display: flex;
  scroll-margin-block: 110px 40px;
}
.ln:hover {
  background: #ffffff0a;
}
.no {
  flex: none;
  width: 4.2rem;
  padding-right: 1.1rem;
  text-align: right;
  color: #8b96a1;
  user-select: none;
}
.no:hover {
  color: #cdd5dc;
}
.at {
  flex: none;
  padding-right: 1rem;
  color: #8b96a1;
  user-select: none;
}
.tx {
  min-width: 0;
  flex: 1;
  padding-right: 1rem;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
.nowrap .tx {
  white-space: pre;
}
.ln:not(.cmd, .group) .tx {
  padding-left: 17px;
}
.fold {
  display: flex;
  align-items: flex-start;
  gap: 4px;
  min-width: 0;
  flex: 1;
  padding-right: 1rem;
  cursor: pointer;
  text-align: left;
}
.fold > :first-child {
  margin-top: 4px;
}
.fold .tx {
  flex: 0 1 auto;
}
.cmd .tx {
  color: #7fd0ff;
}
.group:not(.cmd) .tx {
  font-weight: 600;
}
.error {
  background: #ff5a3c1f;
  color: #ffb3a2;
}
.warning {
  background: #f0b7681a;
  color: #f7d6a3;
}
.notice {
  color: #a8dcff;
}
.debug {
  color: #8b96a1;
}
.hit {
  background: #f0b76826;
}
.on {
  background: #2f8fd038;
  box-shadow: inset 3px 0 #7fd0ff;
}
</style>

<template>
  <div :class="full ? 'bg-page fixed inset-0 z-40 overflow-y-auto p-3' : ''" :data-scroller="full ? '' : undefined">
    <header class="bar panel sticky top-0 z-20 mb-3 flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2.5">
      <StatusIcon :status="job.state" :size="20" />
      <div class="min-w-0 flex-1 basis-44">
        <h2 class="truncate font-semibold">{{ jobName(job) }}</h2>
        <p class="text-ink-3 truncate text-xs">{{ subtitle }}</p>
      </div>
      <button v-if="firstError" type="button" class="btn btn-danger" @click="goto(firstError.step, firstError.line)">
        <ArcIcon name="error" :size="16" />{{ $t('arc.job.to_error') }}
      </button>
      <div class="field flex w-full! items-center gap-1 pr-1! sm:w-64!">
        <ArcIcon name="search" :size="15" class="text-ink-3" />
        <input
          v-model="query"
          data-search
          type="search"
          class="min-w-0 flex-1 bg-transparent px-1 outline-none!"
          :placeholder="$t('arc.job.search')"
          :aria-label="$t('arc.job.search')"
          @keydown.enter.prevent="(e) => move(e.shiftKey ? -1 : 1)"
          @keydown.esc="query = ''"
        />
        <template v-if="query.length > 1">
          <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
          <span class="tnum text-ink-3 px-1 text-xs whitespace-nowrap">{{
            hits.length ? `${hitAt + 1}/${hits.length}` : $t('arc.job.no_match')
          }}</span>
          <button type="button" class="mini" :aria-label="$t('arc.job.prev')" @click="move(-1)">
            <ArcIcon name="up" :size="15" />
          </button>
          <button type="button" class="mini" :aria-label="$t('arc.job.next')" @click="move(1)">
            <ArcIcon name="caret" :size="15" />
          </button>
        </template>
      </div>
      <DropMenu width="18rem">
        <template #button="menu">
          <button
            type="button"
            class="btn btn-ghost btn-icon"
            :title="$t('arc.job.options')"
            :aria-label="$t('arc.job.options')"
            :aria-expanded="menu.open"
            @click="menu.toggle"
          >
            <ArcIcon name="options" />
          </button>
        </template>
        <template #default>
          <button
            v-for="o in toggles"
            :key="o.text"
            type="button"
            class="menu-item"
            role="menuitemcheckbox"
            :aria-checked="o.on"
            @click="o.flip()"
          >
            <ArcIcon name="check" :size="15" :class="o.on ? 'text-arc' : 'invisible'" />{{ o.text }}
          </button>
        </template>
      </DropMenu>
      <button
        type="button"
        class="btn btn-ghost btn-icon max-sm:hidden"
        :title="$t('arc.job.fullscreen')"
        :aria-label="$t('arc.job.fullscreen')"
        :aria-pressed="full"
        @click="full = !full"
      >
        <ArcIcon :name="full ? 'fullscreen-exit' : 'fullscreen'" />
      </button>
      <button
        v-if="permissions.push && canRerun(run.status)"
        type="button"
        class="btn"
        :title="$t('arc.run.rerun_job_text')"
        @click="rerun({ workflow: job.pid })"
      >
        <ArcIcon name="refresh" :size="16" />{{ $t('arc.run.rerun_job') }}
      </button>
    </header>

    <p v-if="job.error" class="panel border-bad/50! mb-3 px-4 py-3 text-sm">
      <strong class="font-medium">{{ $t('arc.run.job_error', { job: jobName(job) }) }}</strong><br />
      <span class="text-ink-2 break-words">{{ job.error }}</span>
    </p>

    <section class="log-panel">
      <LogStep
        v-for="s in job.children ?? []"
        :key="s.pid"
        :ref="(el) => remember(s.pid, el as unknown as StepView | null)"
        :step="s"
        :run="run"
        :find="query"
        :opened="opened.has(s.pid)"
        @toggle="toggle(s.pid)"
      />
      <p v-if="!job.children?.length" class="p-10 text-center text-sm text-[#76828d]">{{ $t('arc.run.no_jobs') }}</p>
    </section>
  </div>
</template>

<script lang="ts" setup>
import { onKeyStroke, useStorage, watchDebounced } from '@vueuse/core';
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import { requiredInject } from '~/compositions/useInjectProvide';
import { useNow } from '~/compositions/useNow';
import { useRunActions } from '~/compositions/useRunActions';
import useUserConfig from '~/compositions/useUserConfig';
import type { PipelineWorkflow } from '~/lib/api/types';
import { duration, relative } from '~/lib/format';
import { jobName } from '~/lib/run';
import { canRerun, isFailed } from '~/lib/status';

import ArcIcon from './ArcIcon.vue';
import DropMenu from './DropMenu.vue';
import LogStep from './LogStep.vue';
import StatusIcon from './StatusIcon.vue';

interface StepView {
  load: () => Promise<void>;
  matches: (q: string) => number[];
  reveal: (line: number) => Promise<void>;
}

const props = defineProps<{ job: PipelineWorkflow; stepPid?: number }>();

const { t } = useI18n();
const route = useRoute();
const now = useNow();
const run = requiredInject('pipeline');
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const extras = requiredInject('extras');
const { rerun } = useRunActions(
  () => repo.value.id,
  () => run.value,
);

const full = ref(false);
onKeyStroke('Escape', () => (full.value = false));

// ── 어느 단계를 펼칠지 ───────────────────────────────────
const views = new Map<number, StepView>();
function remember(pid: number, view: StepView | null) {
  if (view) {
    views.set(pid, view);
  } else {
    views.delete(pid);
  }
}
const opened = reactive(new Set<number>());
const touched = new Set<number>(); // 사람이 여닫은 단계는 자동으로 바꾸지 않는다
function toggle(pid: number) {
  touched.add(pid);
  if (!opened.delete(pid)) {
    opened.add(pid);
  }
}
watch(
  () => props.job.children?.map((s) => [s.pid, s.state] as const) ?? [],
  (list, before = []) => {
    for (const [pid, state] of list) {
      const old = before.find(([p]) => p === pid)?.[1];
      if (touched.has(pid) || state === old) {
        continue;
      }
      if (state === 'running' || isFailed(state)) {
        opened.add(pid);
      } else if (old === 'running') {
        opened.delete(pid); // 무사히 끝난 단계는 접고 다음 단계로 눈을 옮긴다
      }
    }
  },
  { immediate: true },
);
onMounted(async () => {
  const line = Number(/^#L(\d+)$/.exec(route.hash)?.[1]);
  if (props.stepPid !== undefined) {
    touched.add(props.stepPid);
    opened.add(props.stepPid);
    await nextTick();
    await views.get(props.stepPid)?.reveal(line || 0);
  }
});
watch(
  () => [props.stepPid, route.hash] as const,
  async ([pid, hash], [oldPid]) => {
    if (pid !== undefined && (pid !== oldPid || hash)) {
      await goto(pid, Number(hash.slice(2)) || 0);
    }
  },
);

async function goto(pid: number, line: number) {
  touched.add(pid);
  opened.add(pid);
  await nextTick();
  await views.get(pid)?.reveal(line);
}

const firstError = computed(() => {
  const a = extras.value?.annotations.find(
    (x) => x.workflow_pid === props.job.pid && x.level === 'error' && x.log_line,
  );
  return a ? { step: a.step_pid, line: a.log_line! } : undefined;
});

// ── 로그에서 찾기: 접힌 단계까지 모두 뒤진다 ─────────────
const query = ref('');
const hits = ref<{ pid: number; line: number }[]>([]);
const hitAt = ref(0);
watchDebounced(
  query,
  async (q) => {
    if (q.length < 2) {
      hits.value = [];
      return;
    }
    const steps = (props.job.children ?? []).filter((s) => s.started);
    await Promise.all(steps.map(async (s) => views.get(s.pid)?.load()));
    if (q !== query.value) {
      return;
    }
    hits.value = steps.flatMap((s) => (views.get(s.pid)?.matches(q) ?? []).map((line) => ({ pid: s.pid, line })));
    hitAt.value = 0;
    if (hits.value.length > 0) {
      await goto(hits.value[0].pid, hits.value[0].line);
    }
  },
  { debounce: 250 },
);
async function move(by: number) {
  if (hits.value.length > 0) {
    hitAt.value = (hitAt.value + by + hits.value.length) % hits.value.length;
    await goto(hits.value[hitAt.value].pid, hits.value[hitAt.value].line);
  }
}

// ── 표시 설정 ────────────────────────────────────────────
const times = useStorage('arc:log-times', false);
const wrap = useStorage('arc:log-wrap', true);
const { userConfig, setUserConfig } = useUserConfig();
const toggles = computed(() => [
  { text: t('arc.job.timestamps'), on: times.value, flip: () => (times.value = !times.value) },
  { text: t('arc.job.wrap'), on: wrap.value, flip: () => (wrap.value = !wrap.value) },
  {
    text: t('arc.job.outline'),
    on: userConfig.value.collapseLogGroupsByDefault,
    flip: () => setUserConfig('collapseLogGroupsByDefault', !userConfig.value.collapseLogGroupsByDefault),
  },
]);

const subtitle = computed(() => {
  const w = props.job;
  const runner = extras.value?.agents[String(w.agent_id)];
  const where = runner ? ` · ${t('arc.run.on_runner', { name: runner })}` : '';
  if (w.started && w.finished) {
    return (
      t('arc.job.finished_in', { ago: relative(w.finished, now.value), time: duration(w.finished - w.started) }) + where
    );
  }
  if (w.started) {
    const usual = extras.value?.expected[w.name];
    return `${duration(now.value / 1000 - w.started)}${usual ? ` · ${t('arc.run.expected', { time: duration(usual) })}` : ''}${where}`;
  }
  if (w.state !== 'pending') {
    return t(`arc.status.${w.state}`);
  }
  const waiting = (w.depends_on ?? []).filter((d) =>
    run.value.workflows?.some((x: PipelineWorkflow) => x.name === d && !x.finished),
  );
  return waiting.length > 0 ? t('arc.run.waiting_for', { names: waiting.join(', ') }) : t('arc.run.waiting_runner');
});
</script>

<style scoped>
.bar {
  /* 로그가 밑으로 지나가므로 판보다 덜 비치게 하고 더 흐린다 */
  background: var(--glass-top);
  backdrop-filter: blur(14px);
}
.mini {
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  cursor: pointer;
  border-radius: 6px;
  color: var(--ink-2);
}
.mini:hover {
  background: var(--hover);
}
/* 로그는 밝은 테마에서도 어둡게 둔다. 도구의 색 출력이 어두운 바탕을 기준으로 만들어졌다 */
.log-panel {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--glass-code);
  backdrop-filter: var(--glass-filter);
  color: #cdd5dc;
  color-scheme: dark;
}
</style>

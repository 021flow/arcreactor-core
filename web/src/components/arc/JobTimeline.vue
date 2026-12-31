<!-- 작업과 단계가 언제 시작해 언제 끝났는지. 앞의 빗금은 기다린 시간이다. -->
<template>
  <div class="overflow-x-auto p-5">
    <div class="min-w-[36rem]">
      <div class="axis tnum text-ink-3 relative mb-2 h-4 text-xs">
        <span v-for="k in ticks" :key="k" class="absolute -translate-x-1/2" :style="{ left: pos(k) }">{{
          duration(k)
        }}</span>
      </div>
      <template v-for="w in jobs" :key="w.pid">
        <div class="line">
          <button type="button" class="name cursor-pointer" :aria-expanded="open.has(w.pid)" @click="toggle(w.pid)">
            <ArcIcon
              name="right"
              :size="14"
              class="text-ink-3 transition-transform"
              :class="{ 'rotate-90': open.has(w.pid) }"
            />
            <StatusIcon :status="w.state" :size="14" /><span class="truncate">{{ jobName(w) }}</span>
          </button>
          <div class="track">
            <span v-for="k in ticks" :key="k" class="grid" :style="{ left: pos(k) }" />
            <span class="wait" :style="bar(run.created, w.started || (isActive(w.state) ? end : run.created))" />
            <router-link
              v-if="w.started"
              class="run"
              :class="`tone-${TONE[w.state]}`"
              :style="bar(w.started, w.finished || end)"
              :to="{ name: 'repo-pipeline', params: { stepId: w.pid } }"
              :title="`${jobName(w)} · ${duration((w.finished || end) - w.started)}`"
            />
            <span v-if="w.started" class="len tnum" :style="after(w.finished || end)">{{
              duration((w.finished || end) - w.started)
            }}</span>
          </div>
        </div>
        <template v-if="open.has(w.pid)">
          <div v-for="s in (w.children ?? []).filter((x) => x.started)" :key="s.pid" class="line sub">
            <span class="name pl-7!"
              ><span class="text-ink-2 truncate">{{ s.name }}</span></span
            >
            <div class="track">
              <router-link
                class="run"
                :class="`tone-${TONE[s.state]}`"
                :style="bar(s.started!, s.finished || end)"
                :to="{ name: 'repo-pipeline', params: { stepId: s.pid } }"
                :title="`${s.name} · ${duration((s.finished || end) - s.started!)}`"
              />
              <span class="len tnum" :style="after(s.finished || end)">{{
                duration((s.finished || end) - s.started!)
              }}</span>
            </div>
          </div>
        </template>
      </template>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useNow } from '~/compositions/useNow';
import type { Pipeline } from '~/lib/api/types';
import { duration } from '~/lib/format';
import { jobColumns, jobName } from '~/lib/run';
import { isActive, TONE } from '~/lib/status';

import ArcIcon from './ArcIcon.vue';
import StatusIcon from './StatusIcon.vue';

const props = defineProps<{ run: Pipeline }>();
const now = useNow();

const jobs = computed(() =>
  jobColumns(props.run.workflows ?? [])
    .flat()
    .flatMap((g) => g.jobs),
);
const open = ref(new Set<number>());
if (jobs.value.length <= 2) {
  jobs.value.forEach((w) => open.value.add(w.pid));
}
const toggle = (pid: number) => (open.value.has(pid) ? open.value.delete(pid) : open.value.add(pid));

const end = computed(() =>
  Math.max(
    props.run.created + 1,
    ...(isActive(props.run.status) ? [now.value / 1000] : [props.run.finished]),
    ...jobs.value.map((w) => w.finished ?? 0),
  ),
);
const span = computed(() => (end.value - props.run.created) * 1.09); // 오른쪽에 걸린 시간을 적을 자리를 둔다

const STEPS = [1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200, 14400];
const ticks = computed(() => {
  const step = STEPS.find((s) => span.value / s <= 7) ?? 28800;
  return Array.from({ length: Math.floor(span.value / step) + 1 }, (_, i) => i * step);
});
const pos = (sec: number) => `${(sec / span.value) * 100}%`;
const bar = (from: number, to: number) => ({
  left: pos(from - props.run.created),
  width: `max(2px, ${pos(Math.max(0, to - from))})`,
});
const after = (to: number) => ({ left: `calc(${pos(to - props.run.created)} + 6px)` });
</script>

<style scoped>
.axis {
  margin-left: 13rem;
}
.line {
  display: grid;
  grid-template-columns: 13rem 1fr;
  align-items: center;
  min-height: 34px;
}
.line.sub {
  min-height: 26px;
}
.name {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  min-width: 0;
  padding-right: 0.75rem;
  font-size: 0.8125rem;
  text-align: left;
}
.track {
  position: relative;
  align-self: stretch;
}
.grid {
  position: absolute;
  inset-block: 0;
  width: 1px;
  background: var(--line);
}
.wait,
.run {
  position: absolute;
  top: 50%;
  height: 14px;
  translate: 0 -50%;
  border-radius: 4px;
}
.sub .run {
  height: 8px;
  opacity: 0.8;
}
.wait {
  background: repeating-linear-gradient(
    -45deg,
    color-mix(in srgb, var(--ink) 16%, transparent) 0 2px,
    transparent 2px 6px
  );
}
.run {
  background: var(--tone);
}
.run:hover {
  filter: brightness(1.15);
}
.len {
  position: absolute;
  top: 50%;
  translate: 0 -50%;
  font-size: 0.75rem;
  color: var(--ink-3);
  white-space: nowrap;
}
.tone-ok {
  --tone: var(--ok);
}
.tone-bad {
  --tone: var(--bad);
}
.tone-warn {
  --tone: var(--warn);
}
.tone-run {
  --tone: var(--run);
}
.tone-idle {
  --tone: var(--idle);
}
</style>

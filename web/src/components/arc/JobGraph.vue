<template>
  <div class="scroll overflow-x-auto">
    <div ref="board" class="relative flex w-max min-w-full items-start gap-x-16 p-6">
      <svg class="pointer-events-none absolute inset-0 h-full w-full" aria-hidden="true">
        <path
          v-for="e in edges"
          :key="e.key"
          :d="e.d"
          fill="none"
          stroke-width="1.6"
          :class="e.done ? 'stroke-ok/60' : 'stroke-line-2'"
        />
      </svg>
      <div v-for="(col, i) in columns" :key="i" class="relative flex w-64 shrink-0 flex-col gap-4">
        <div
          v-for="g in col"
          :key="g.name"
          :ref="(el) => remember(g.name, el as HTMLElement | null)"
          class="card"
          :class="{ matrix: g.jobs.length > 1 }"
        >
          <p v-if="g.jobs.length > 1" class="text-ink-3 flex justify-between px-3 pt-2 pb-1 text-xs">
            <span class="text-ink-2 truncate font-medium">{{ g.name }}</span>
            <span class="tnum shrink-0">{{
              $t('arc.run.matrix_done', { total: g.jobs.length, done: g.jobs.filter((j) => !isActive(j.state)).length })
            }}</span>
          </p>
          <router-link
            v-for="w in g.jobs"
            :key="w.pid"
            class="job"
            :to="{ name: 'repo-pipeline', params: { stepId: w.pid } }"
            :title="hint(w)"
          >
            <StatusIcon :status="w.state" :size="17" />
            <span class="min-w-0 flex-1 truncate">{{
              g.jobs.length > 1 ? Object.values(w.environ ?? {}).join(', ') : jobName(w)
            }}</span>
            <LiveDuration v-if="w.started" :of="w" class="text-ink-3 text-xs" />
            <span v-if="w.state === 'running' && expected[w.name]" class="bar" :style="{ width: `${progress(w)}%` }" />
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useResizeObserver } from '@vueuse/core';
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { useNow } from '~/compositions/useNow';
import type { PipelineWorkflow } from '~/lib/api/types';
import { duration } from '~/lib/format';
import { jobColumns, jobName } from '~/lib/run';
import { isActive } from '~/lib/status';

import LiveDuration from './LiveDuration.vue';
import StatusIcon from './StatusIcon.vue';

const props = defineProps<{ workflows: PipelineWorkflow[]; expected: Record<string, number> }>();

const { t } = useI18n();
const now = useNow();
const board = useTemplateRef('board');
const nodes = new Map<string, HTMLElement>();
const columns = computed(() => jobColumns(props.workflows));

function remember(name: string, el: HTMLElement | null) {
  if (el) {
    nodes.set(name, el);
  } else {
    nodes.delete(name);
  }
}

// 카드의 실제 위치를 재서 선을 잇는다
const edges = ref<{ key: string; d: string; done: boolean }[]>([]);
function connect() {
  const origin = board.value?.getBoundingClientRect();
  if (!origin) {
    return;
  }
  const groups = columns.value.flat();
  edges.value = groups.flatMap((g) =>
    g.deps.flatMap((d) => {
      const a = nodes.get(d)?.getBoundingClientRect();
      const b = nodes.get(g.name)?.getBoundingClientRect();
      const from = groups.find((x) => x.name === d);
      if (!a || !b || !from) {
        return [];
      }
      const [x1, y1] = [a.right - origin.left, a.top + a.height / 2 - origin.top];
      const [x2, y2] = [b.left - origin.left, b.top + b.height / 2 - origin.top];
      const bend = Math.min(48, (x2 - x1) / 2);
      return [
        {
          key: `${d}>${g.name}`,
          d: `M${x1} ${y1} C${x1 + bend} ${y1} ${x2 - bend} ${y2} ${x2} ${y2}`,
          done: from.jobs.every((j) => j.state === 'success'),
        },
      ];
    }),
  );
}
useResizeObserver(board, connect);
watch(columns, async () => {
  await nextTick();
  connect();
});

const progress = (w: PipelineWorkflow) =>
  Math.min(96, ((now.value / 1000 - (w.started ?? 0)) / props.expected[w.name]) * 100);

function hint(w: PipelineWorkflow) {
  const usual = props.expected[w.name];
  return `${jobName(w)} · ${t(`arc.status.${w.state}`)}${usual ? ` · ${t('arc.run.expected', { time: duration(usual) })}` : ''}`;
}
</script>

<style scoped>
.scroll {
  background-image: radial-gradient(color-mix(in srgb, var(--ink) 9%, transparent) 1px, transparent 1px);
  background-size: 18px 18px;
  border-radius: 0 0 12px 12px;
}
.card {
  overflow: hidden;
  border: 1px solid var(--line-2);
  border-radius: 10px;
  background: var(--glass);
  box-shadow: 0 6px 18px -12px #0008;
}
.job {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  min-height: 42px;
  padding: 0 0.75rem;
  font-size: 0.875rem;
  font-weight: 500;
}
.job:hover {
  background: color-mix(in srgb, var(--arc) 9%, transparent);
}
.job:focus-visible {
  outline-offset: -3px;
  border-radius: 10px;
}
.matrix .job {
  border-top: 1px solid var(--line);
}
.bar {
  position: absolute;
  left: 0;
  bottom: 0;
  height: 2px;
  background: var(--run);
  transition: width 1s linear;
}
</style>

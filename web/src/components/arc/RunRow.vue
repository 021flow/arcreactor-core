<template>
  <li class="row group relative grid items-center gap-x-3 gap-y-1 px-4 py-3">
    <StatusIcon :status="shown" :size="18" class="self-start" style="grid-area: icon; margin-top: 2px" />
    <div class="min-w-0" style="grid-area: title">
      <router-link class="open text-ink block truncate font-medium" :to="to">{{ runTitle(run) }}</router-link>
      <p class="text-ink-3 mt-0.5 flex min-w-0 items-center gap-1.5 text-xs">
        <!-- eslint-disable @intlify/vue-i18n/no-raw-text -->
        <span class="shrink-0">{{ repoName ? `${repoName} #${run.number}` : `#${run.number}` }}</span>
        <span>·</span>
        <span class="shrink-0">{{ $t(`arc.event.${run.event}`) }}</span>
        <template v-if="run.commit">
          <span>·</span>
          <code class="bg-transparent! p-0! font-mono">{{ run.commit.slice(0, 7) }}</code>
        </template>
        <span class="max-sm:hidden">·</span>
        <span class="truncate max-sm:hidden">{{ run.author }}</span>
        <template v-if="run.parent">
          <span>·</span>
          <span class="shrink-0">{{ $t('arc.run.rerun_of', { n: run.parent }) }}</span>
        </template>
        <!-- eslint-enable @intlify/vue-i18n/no-raw-text -->
      </p>
    </div>
    <div v-if="jobs.length > 1" class="flex items-center gap-1 max-lg:hidden" style="grid-area: jobs">
      <router-link
        v-for="w in jobs"
        :key="w.pid"
        class="relative z-1 rounded-full p-0.5 hover:bg-(--hover)"
        :to="{ ...to, params: { ...to.params, stepId: w.pid } }"
        :title="`${jobName(w)}: ${$t(`arc.status.${w.state}`)}`"
      >
        <StatusIcon :status="w.state" :size="14" />
      </router-link>
    </div>
    <RefChip :run="run" :repo-id="run.repo_id" class="relative z-1 justify-self-start" style="grid-area: ref" />
    <div class="text-ink-3 flex flex-col gap-0.5 text-xs whitespace-nowrap" style="grid-area: time">
      <span class="flex items-center gap-1.5"><ArcIcon name="clock" :size="13" /><RelTime :at="run.created" /></span>
      <span class="flex items-center gap-1.5"><ArcIcon name="timer" :size="13" /><LiveDuration :of="span" /></span>
    </div>
    <div class="relative z-1" style="grid-area: menu">
      <RunMenu v-if="canPush" :run="run" :repo-id="run.repo_id" @changed="$emit('changed')" />
    </div>
  </li>
</template>

<script lang="ts" setup>
import { computed } from 'vue';

import type { Run } from '~/lib/arc';
import { jobName, runTitle } from '~/lib/run';

import ArcIcon from './ArcIcon.vue';
import LiveDuration from './LiveDuration.vue';
import RefChip from './RefChip.vue';
import RelTime from './RelTime.vue';
import RunMenu from './RunMenu.vue';
import StatusIcon from './StatusIcon.vue';

const props = defineProps<{ run: Run; repoName?: string; canPush?: boolean; workflow?: string }>();
defineEmits<{ (event: 'changed'): void }>();

const to = computed(() => ({
  name: 'repo-pipeline',
  params: { repoId: props.run.repo_id, pipelineId: props.run.number, stepId: '' as string | number },
}));

const jobs = computed(() => (props.run.workflows ?? []).filter((w) => !props.workflow || w.name === props.workflow));

// 워크플로를 고른 목록에서는 실행 전체가 아니라 그 워크플로의 결과와 시간을 보여 준다
const ORDER = ['failure', 'error', 'running', 'pending', 'blocked', 'killed', 'canceled', 'success', 'skipped'];
const shown = computed(() =>
  props.workflow && jobs.value.length > 0
    ? [...jobs.value].sort((a, b) => ORDER.indexOf(a.state) - ORDER.indexOf(b.state))[0].state
    : props.run.status,
);
const span = computed(() => {
  if (!props.workflow || jobs.value.length === 0) {
    return props.run;
  }
  const starts = jobs.value.map((w) => w.started ?? 0).filter((x) => x > 0);
  const ends = jobs.value.map((w) => w.finished ?? 0);
  return { started: starts.length ? Math.min(...starts) : 0, finished: ends.includes(0) ? 0 : Math.max(...ends) };
});
</script>

<style scoped>
.row {
  grid-template: 'icon title jobs ref time menu' auto / 18px minmax(0, 1fr) auto minmax(0, 13rem) 8rem 34px;
  border-top: 1px solid var(--line);
}
.row:first-child {
  border-top: 0;
}
.row:hover {
  background: var(--hover);
}
/* 줄 어디를 눌러도 실행이 열린다. 안쪽 단추와 링크는 그 위에 있다 */
.open::after {
  content: '';
  position: absolute;
  inset: 0;
}
.open:focus-visible {
  outline: none;
}
.open:focus-visible::after {
  outline: 2px solid var(--arc);
  outline-offset: -3px;
  border-radius: 10px;
}
@media (max-width: 767px) {
  .row {
    grid-template: 'icon title title menu' auto '. ref time time' auto / 18px minmax(0, 1fr) auto 34px;
  }
  .row > [style*='time'] {
    flex-direction: row;
    gap: 0.6rem;
  }
}
</style>

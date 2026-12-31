<template>
  <div class="flex flex-col gap-5">
    <!-- 승인·거절·취소·설정 오류: 지금 무엇을 해야 하는지 먼저 보여 준다 -->
    <section v-if="run.status === 'blocked'" class="panel border-warn/50! flex flex-wrap items-center gap-4 p-5">
      <StatusIcon status="blocked" :size="26" />
      <div class="min-w-60 flex-1">
        <h2 class="font-semibold">{{ $t('arc.run.blocked') }}</h2>
        <p class="text-ink-2 mt-0.5 text-sm text-pretty">{{ $t('arc.run.blocked_text') }}</p>
      </div>
      <div v-if="permissions.push" class="flex gap-2">
        <button type="button" class="btn btn-danger" :disabled="busy !== undefined" @click="decline()">
          {{ $t('arc.run.decline') }}
        </button>
        <button type="button" class="btn btn-primary" :disabled="busy !== undefined" @click="approve()">
          <ArcIcon name="check" :size="16" />{{ $t('arc.run.approve') }}
        </button>
      </div>
    </section>
    <section v-else-if="note" class="panel flex items-center gap-3 px-5 py-3 text-sm">
      <StatusIcon :status="run.status" />
      <router-link
        v-if="run.cancel_info?.superseded_by"
        class="link"
        :to="{ name: 'repo-pipeline', params: { pipelineId: run.cancel_info.superseded_by } }"
        >{{ note }}</router-link
      >
      <span v-else>{{ note }}</span>
    </section>
    <section v-if="hardErrors" class="panel border-bad/50! flex flex-wrap items-center gap-4 p-5">
      <ArcIcon name="error" :size="24" class="text-bad" />
      <h2 class="flex-1 font-semibold">{{ $t('arc.run.config_errors') }}</h2>
      <router-link class="btn" :to="{ name: 'repo-pipeline-errors' }">{{
        $t('repo.pipeline.show_errors')
      }}</router-link>
    </section>

    <section class="panel grid grid-cols-2 gap-x-8 gap-y-4 p-5 xl:grid-cols-[minmax(0,2.2fr)_repeat(4,minmax(0,1fr))]">
      <div class="col-span-2 min-w-0 xl:col-span-1">
        <p class="text-ink-3 flex items-center gap-2 text-xs">
          <img v-if="run.author_avatar" :src="run.author_avatar" alt="" class="size-5 rounded-full" />
          <span class="truncate">{{ $t('arc.run.by', { who: run.author, event: $t(`arc.event.${run.event}`) }) }}</span>
          <RelTime :at="run.created" class="shrink-0" />
        </p>
        <div class="mt-2.5 flex flex-wrap items-center gap-2">
          <RefChip :run="run" :repo-id="repo.id" />
          <a v-if="run.commit" class="chip hover:underline" :href="commitUrl" target="_blank" rel="noopener noreferrer"
            ><ArcIcon name="commit" :size="13" />{{ run.commit.slice(0, 7) }}</a
          >
        </div>
      </div>
      <div class="fact">
        <span>{{ $t('arc.run.state') }}</span>
        <strong :class="tone">{{ $t(`arc.status.${run.status}`) }}</strong>
      </div>
      <div class="fact">
        <span>{{ $t('arc.run.total') }}</span>
        <strong><LiveDuration :of="run" /></strong>
      </div>
      <div class="fact">
        <span>{{ $t('arc.run.queued') }}</span>
        <strong class="tnum">{{ duration(Math.max(0, (run.started || now / 1000) - run.created)) }}</strong>
      </div>
      <div class="fact">
        <span>{{ $t('arc.run.artifacts') }}</span>
        <strong class="tnum">{{ extras?.artifacts.length ?? 0 }}</strong>
      </div>
    </section>

    <section v-if="run.workflows?.length" class="panel min-w-0">
      <div class="panel-head">
        <div class="bg-hover flex rounded-lg p-0.5" role="tablist">
          <button
            v-for="v in ['graph', 'timeline'] as const"
            :key="v"
            type="button"
            role="tab"
            class="seg"
            :aria-selected="shape === v"
            @click="shape = v"
          >
            {{ $t(`arc.run.${v}`) }}
          </button>
        </div>
      </div>
      <JobGraph v-if="shape === 'graph'" :workflows="run.workflows" :expected="extras?.expected ?? {}" />
      <JobTimeline v-else :run="run" />
    </section>
    <p v-else-if="run.status !== 'blocked' && !hardErrors" class="panel text-ink-3 p-8 text-center text-sm">
      {{ $t('arc.run.no_jobs') }}
    </p>

    <AnnotationList v-if="extras?.annotations.length" :list="extras.annotations" :commit="run.commit" />
    <TestResults v-if="extras?.tests.length" :runs="extras.tests" />

    <section v-for="s in summaries" :key="s.pid" class="panel min-w-0">
      <div class="panel-head">
        <ArcIcon name="file" class="text-ink-3" />
        <h2 class="font-semibold">{{ $t('arc.run.summaries') }}</h2>
        <router-link
          class="text-ink-3 hover:text-ink truncate"
          :to="{ name: 'repo-pipeline', params: { stepId: s.pid } }"
          >{{ s.job }}</router-link
        >
      </div>
      <SafeMarkdown class="p-5" :text="s.body" />
    </section>

    <section v-if="extras?.artifacts.length" class="panel min-w-0 overflow-x-auto">
      <div class="panel-head">
        <ArcIcon name="artifact" class="text-ink-3" />
        <h2 class="font-semibold">{{ $t('arc.run.artifacts') }}</h2>
      </div>
      <ArtifactTable :list="extras.artifacts" @changed="reload()" />
    </section>
  </div>
</template>

<script lang="ts" setup>
import { useStorage } from '@vueuse/core';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import { requiredInject } from '~/compositions/useInjectProvide';
import { useNow } from '~/compositions/useNow';
import { useRunActions } from '~/compositions/useRunActions';
import { duration } from '~/lib/format';
import { pipelineHasNonWarningErrors } from '~/lib/pipeline';
import { findStep, jobName } from '~/lib/run';
import { TONE } from '~/lib/status';
import { usePipelineStore } from '~/store/pipelines';

import AnnotationList from './AnnotationList.vue';
import ArcIcon from './ArcIcon.vue';
import ArtifactTable from './ArtifactTable.vue';
import JobGraph from './JobGraph.vue';
import JobTimeline from './JobTimeline.vue';
import LiveDuration from './LiveDuration.vue';
import RefChip from './RefChip.vue';
import RelTime from './RelTime.vue';
import SafeMarkdown from './SafeMarkdown.vue';
import StatusIcon from './StatusIcon.vue';
import TestResults from './TestResults.vue';

const { t } = useI18n();
const now = useNow();
const run = requiredInject('pipeline');
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const extras = requiredInject('extras');
const reload = requiredInject('reload-extras');
const store = usePipelineStore();

const shape = useStorage<'graph' | 'timeline'>('arc:run-shape', 'graph');
const { busy, approve, decline } = useRunActions(
  () => repo.value.id,
  () => run.value,
  () => void store.loadPipeline(repo.value.id, run.value.number),
);

const hardErrors = computed(() => pipelineHasNonWarningErrors(run.value));
const tone = computed(() => `text-${TONE[run.value.status] ?? 'idle'}`);
const commitUrl = computed(() =>
  repo.value.forge_url ? `${repo.value.forge_url}/commit/${run.value.commit}` : run.value.forge_url,
);

const note = computed(() => {
  const c = run.value.cancel_info;
  if (run.value.status === 'declined') {
    return t('arc.run.declined', { who: run.value.reviewed_by });
  }
  if (run.value.status !== 'killed' && run.value.status !== 'canceled') {
    return '';
  }
  if (c?.superseded_by) {
    return t('arc.run.superseded', { n: c.superseded_by });
  }
  return c?.canceled_by_user ? t('arc.run.canceled_by', { who: c.canceled_by_user }) : '';
});

// 한 작업의 여러 단계가 남긴 요약은 하나로 잇는다
const summaries = computed(() => {
  const out = new Map<number, { pid: number; job: string; body: string }>();
  for (const s of extras.value?.summaries ?? []) {
    const have = out.get(s.workflow_pid);
    if (have) {
      have.body += `\n\n${s.body}`;
    } else {
      const w = findStep(run.value, s.workflow_pid)?.[0];
      out.set(s.workflow_pid, { pid: s.workflow_pid, job: w ? jobName(w) : s.workflow, body: s.body });
    }
  }
  return [...out.values()];
});
</script>

<style scoped>
.fact {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}
.fact > span {
  font-size: 0.75rem;
  color: var(--ink-3);
}
.fact > strong {
  font-size: 1.05rem;
  font-weight: 600;
}
.seg {
  cursor: pointer;
  padding: 0.25rem 0.8rem;
  border-radius: 7px;
  font-size: 0.8125rem;
  font-weight: 500;
  color: var(--ink-2);
}
.seg[aria-selected='true'] {
  background: var(--panel);
  color: var(--ink);
  box-shadow: 0 1px 3px #0003;
}
</style>

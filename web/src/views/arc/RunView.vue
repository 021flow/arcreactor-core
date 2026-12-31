<template>
  <div v-if="run" class="mx-auto w-full max-w-[96rem] px-4 py-5">
    <header class="mb-5 flex flex-wrap items-start gap-x-4 gap-y-3">
      <div class="min-w-0 flex-1 basis-80">
        <router-link
          :to="{ name: 'repo', params: { repoId } }"
          class="text-ink-3 hover:text-ink inline-flex items-center gap-1 text-sm"
        >
          <ArcIcon name="back" :size="15" />{{ $t('arc.side.all') }}
        </router-link>
        <h1 class="mt-1.5 flex min-w-0 items-center gap-2.5 text-xl font-semibold">
          <StatusIcon :status="run.status" :size="22" />
          <span class="truncate" :title="run.message">{{ runTitle(run) }}</span>
          <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
          <span class="text-ink-3 shrink-0 font-normal">#{{ run.number }}</span>
        </h1>
      </div>
      <div class="flex flex-wrap items-center gap-2 pt-1">
        <DropMenu v-if="extras && extras.attempts.length > 1">
          <template #button="{ open, toggle }">
            <button type="button" class="btn" :aria-expanded="open" @click="toggle">
              {{ $t('arc.run.attempt', { n: attempt }) }}<ArcIcon name="caret" :size="12" />
            </button>
          </template>
          <template #default="{ close }">
            <router-link
              v-for="(a, i) in extras.attempts"
              :key="a.number"
              class="menu-item"
              :to="{ name: 'repo-pipeline', params: { pipelineId: a.number, stepId: '' } }"
              @click="close()"
            >
              <StatusIcon :status="a.status" />
              <span class="flex-1">{{ $t('arc.run.attempt', { n: i + 1 }) }}</span>
              <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
              <span class="text-ink-3 text-xs">#{{ a.number }}</span>
            </router-link>
          </template>
        </DropMenu>
        <button
          v-if="isActive(run.status)"
          type="button"
          class="btn"
          :aria-pressed="watching.isWatched(id, run.number)"
          @click="watching.toggle(id, run.number)"
        >
          <ArcIcon
            :name="watching.isWatched(id, run.number) ? 'bell-on' : 'bell'"
            :size="16"
            :class="{ 'text-arc': watching.isWatched(id, run.number) }"
          />
          {{ $t(watching.isWatched(id, run.number) ? 'arc.run.watching' : 'arc.run.watch') }}
        </button>
        <template v-if="permissions.push">
          <button
            v-if="isActive(run.status)"
            type="button"
            class="btn btn-danger"
            :disabled="busy !== undefined"
            @click="cancel()"
          >
            <ArcIcon name="stop" :size="16" />{{ $t('arc.run.cancel') }}
          </button>
          <button
            v-if="run.status === 'success' && repo.allow_deploy"
            type="button"
            class="btn"
            @click="deploying = true"
          >
            <ArcIcon name="deploy" :size="16" />{{ $t('arc.run.deploy') }}
          </button>
          <RunMenu v-if="canRerun(run.status)" :run="run" :repo-id="id" @removed="router.push({ name: 'repo' })">
            <template #default="{ toggle, open }">
              <button type="button" class="btn" :aria-expanded="open" @click="toggle">
                <ArcIcon name="refresh" :size="16" />{{ $t('arc.run.rerun') }}<ArcIcon name="caret" :size="12" />
              </button>
            </template>
          </RunMenu>
        </template>
      </div>
    </header>

    <div class="flex flex-col gap-5 lg:flex-row lg:gap-7">
      <aside class="shrink-0 lg:w-60">
        <nav
          class="flex gap-1 max-lg:overflow-x-auto max-lg:pb-1 lg:sticky lg:top-5 lg:max-h-[calc(100dvh-7rem)] lg:flex-col lg:overflow-y-auto"
        >
          <router-link
            class="nav"
            :class="{ on: view === 'summary' }"
            :to="{ name: 'repo-pipeline', params: { stepId: '' } }"
            ><ArcIcon name="home" />{{ $t('arc.run.summary') }}</router-link
          >
          <p class="cap">{{ $t('arc.run.jobs') }}</p>
          <router-link
            v-for="w in jobs"
            :key="w.pid"
            class="nav"
            :class="{ on: job?.pid === w.pid }"
            :to="{ name: 'repo-pipeline', params: { stepId: w.pid } }"
            :title="jobName(w)"
          >
            <StatusIcon :status="w.state" /><span class="truncate">{{ jobName(w) }}</span>
          </router-link>
          <p class="cap">{{ $t('arc.run.details') }}</p>
          <router-link v-if="problems > 0" class="nav" active-class="on" :to="{ name: 'repo-pipeline-errors' }">
            <ArcIcon :name="hardError ? 'error' : 'warning'" :class="hardError ? 'text-bad' : 'text-warn'" />{{
              $t(hardError ? 'arc.run.errors' : 'arc.run.warnings')
            }}
            <span class="tnum text-ink-3 ml-auto text-xs">{{ problems }}</span>
          </router-link>
          <router-link class="nav" active-class="on" :to="{ name: 'repo-pipeline-config' }"
            ><ArcIcon name="code" />{{ $t('arc.run.file') }}</router-link
          >
          <router-link
            v-if="run.changed_files?.length"
            class="nav"
            active-class="on"
            :to="{ name: 'repo-pipeline-changed-files' }"
          >
            <ArcIcon name="file" />{{ $t('arc.run.changed')
            }}<span class="tnum text-ink-3 ml-auto text-xs">{{ run.changed_files.length }}</span>
          </router-link>
          <router-link v-if="permissions.push" class="nav" active-class="on" :to="{ name: 'repo-pipeline-debug' }"
            ><ArcIcon name="console" />{{ $t('arc.run.debug') }}</router-link
          >
        </nav>
      </aside>
      <main class="min-w-0 flex-1"><router-view /></main>
    </div>
    <DeployPipelinePopup :pipeline-number="pipelineId" :open="deploying" @close="deploying = false" />
  </div>
  <LoadError v-else-if="failed" :message="failed" @retry="loadRun" />
</template>

<script lang="ts" setup>
import type { Ref } from 'vue';
import { computed, ref, toRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import DropMenu from '~/components/arc/DropMenu.vue';
import LoadError from '~/components/arc/LoadError.vue';
import RunMenu from '~/components/arc/RunMenu.vue';
import StatusIcon from '~/components/arc/StatusIcon.vue';
import DeployPipelinePopup from '~/components/layout/popups/DeployPipelinePopup.vue';
import useApiClient from '~/compositions/useApiClient';
import { useArc } from '~/compositions/useArc';
import { useFavicon } from '~/compositions/useFavicon';
import { provide, requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useRunActions } from '~/compositions/useRunActions';
import { useWatchRun } from '~/compositions/useWatchRun';
import type { Pipeline, PipelineConfig } from '~/lib/api/types';
import { pipelineHasErrorsToShow, workflowsWithErrors } from '~/lib/pipeline';
import { findStep, jobColumns, jobName, runTitle } from '~/lib/run';
import { canRerun, isActive } from '~/lib/status';
import { usePipelineStore } from '~/store/pipelines';

const props = defineProps<{ repoId: string; pipelineId: string }>();

const api = useApiClient();
const arc = useArc();
const route = useRoute();
const router = useRouter();
const store = usePipelineStore();
const favicon = useFavicon();
const watching = useWatchRun();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');

const id = computed(() => Number(props.repoId));
const number = computed(() => Number(props.pipelineId));
const run = store.getPipeline(id, toRef(props, 'pipelineId'));
provide('pipeline', run as Ref<Pipeline>); // 화면은 run 이 있을 때만 그린다

const configs = ref<PipelineConfig[]>();
provide('pipeline-configs', configs);

const { data: extras, load: loadExtras, soon } = useLoad(async () => arc.extras(id.value, number.value));
provide('extras', extras);
provide('reload-extras', loadExtras);

const failed = ref<string>();
async function loadRun() {
  failed.value = undefined;
  try {
    await store.loadPipeline(id.value, number.value);
    configs.value = await api.getPipelineConfig(id.value, number.value);
  } catch (e) {
    failed.value = e instanceof Error ? e.message : String(e);
  }
}
watch(
  [id, number],
  () => {
    extras.value = undefined;
    void loadRun();
    void loadExtras();
  },
  { immediate: true },
);

// 작업이 끝날 때마다 새 아티팩트와 요약을 가져온다
watch(
  () => run.value?.workflows?.map((w) => w.state).join(),
  () => soon(800),
);
// 오류 위치는 실행이 끝나고 몇 초 안에 정리된다. 그때까지 다시 묻는다(정리가 멈춘 서버를 끝없이 부르지는 않는다)
let asks = 0;
watch(number, () => (asks = 0));
watch([extras, () => run.value?.status], ([e, status]) => {
  if (e && !e.ingested && status && !isActive(status) && status !== 'blocked' && asks++ < 10) {
    soon(2000);
  }
});
watch(
  () => run.value?.status,
  (status) => favicon.updateStatus(status),
  { immediate: true },
);

const jobs = computed(() =>
  jobColumns(run.value?.workflows ?? [])
    .flat()
    .flatMap((g) => g.jobs),
);
const job = computed(() =>
  route.name === 'repo-pipeline' && route.params.stepId
    ? findStep(run.value, Number(route.params.stepId))?.[0]
    : undefined,
);
const view = computed(() => (route.name === 'repo-pipeline' && !route.params.stepId ? 'summary' : 'other'));
const problems = computed(() => (run.value?.errors?.length ?? 0) + workflowsWithErrors(run.value).length);
const hardError = computed(() => pipelineHasErrorsToShow(run.value));
const attempt = computed(() => (extras.value?.attempts.findIndex((a) => a.number === number.value) ?? 0) + 1);
const deploying = ref(false);
const { busy, cancel } = useRunActions(
  () => id.value,
  () => run.value!,
  () => void loadRun(),
);
</script>

<style scoped>
.nav {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  flex: none;
  min-height: 34px;
  padding: 0 0.625rem;
  border-radius: 8px;
  font-size: 0.875rem;
  color: var(--ink-2);
}
.nav:hover {
  background: var(--hover);
  color: var(--ink);
}
.nav.on {
  background: color-mix(in srgb, var(--arc) 12%, transparent);
  color: var(--ink);
  font-weight: 500;
}
.cap {
  padding: 0.9rem 0.625rem 0.25rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--ink-3);
}
@media (max-width: 1023px) {
  .cap {
    display: none;
  }
}
</style>

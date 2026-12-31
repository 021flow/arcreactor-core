<template>
  <main class="mx-auto w-full max-w-5xl px-4 py-6">
    <PageHead :title="$t('arc.runners.title')">
      <RouterLink v-if="user?.admin" class="btn" :to="{ name: 'admin-settings-agents' }"
        ><ArcIcon name="settings" :size="16" />{{ $t('arc.runners.manage') }}</RouterLink
      >
    </PageHead>
    <section v-if="error && !data" class="panel"><LoadError :message="error" @retry="load" /></section>
    <div v-else-if="!data" class="skeleton h-40 rounded-xl!" />
    <div v-else class="flex flex-col gap-5">
      <section v-if="data.agents.length === 0" class="panel">
        <EmptyState icon="runner" :title="$t('arc.runners.none')" />
      </section>
      <section v-for="a in data.agents" :key="a.id" class="panel">
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2 p-5">
          <ArcIcon name="runner" :size="26" :class="online(a) ? 'text-ok' : 'text-ink-3'" />
          <div class="min-w-48 flex-1">
            <h2 class="font-semibold">{{ a.name || `#${a.id}` }}</h2>
            <p class="text-ink-3 mt-0.5 flex flex-wrap items-center gap-2 text-xs">
              <span>{{ a.platform }}</span><span v-for="(v, k) in a.labels ?? {}" :key="k" class="chip">{{
                label(k, v)
              }}</span>
            </p>
          </div>
          <div class="text-right text-sm">
            <p :class="online(a) ? 'text-ok' : 'text-bad'" class="font-medium">
              {{ $t(a.no_schedule ? 'arc.runners.paused' : online(a) ? 'arc.runners.online' : 'arc.runners.offline') }}
            </p>
            <p class="text-ink-3 text-xs">
              <template v-if="online(a)">{{
                a.running.length
                  ? $t('arc.runners.busy', { n: a.running.length, cap: a.capacity })
                  : $t('arc.runners.idle')
              }}</template>
              <template v-else>{{ $t('arc.runners.seen', { ago: relative(a.last_contact, now) }) }}</template>
            </p>
          </div>
        </div>
        <ul v-if="a.running.length" class="border-line border-t">
          <li v-for="(j, i) in a.running" :key="i" class="flex items-center gap-3 px-5 py-2.5 text-sm">
            <StatusIcon status="running" /><RunnerJob :job="j" /><LiveDuration
              :of="{ started: j.started }"
              class="text-ink-3 ml-auto text-xs"
            />
          </li>
        </ul>
      </section>
      <section class="panel">
        <div class="panel-head">
          <h2 class="font-semibold">{{ $t('arc.runners.queue') }}</h2>
          <span class="tnum text-ink-3">{{ data.pending.length }}</span>
        </div>
        <p v-if="data.pending.length === 0" class="text-ink-3 p-5 text-sm">{{ $t('arc.runners.queue_none') }}</p>
        <ul>
          <li
            v-for="(j, i) in data.pending"
            :key="i"
            class="border-line flex items-center gap-3 border-t px-5 py-2.5 text-sm first:border-0"
          >
            <StatusIcon status="pending" /><RunnerJob :job="j" />
            <span class="text-ink-3 ml-auto text-xs">{{
              j.waiting_for?.length
                ? $t('arc.run.waiting_for', { names: j.waiting_for.join(', ') })
                : $t('arc.runners.waited', { time: duration(now / 1000 - j.created) })
            }}</span>
          </li>
        </ul>
      </section>
    </div>
  </main>
</template>

<script lang="ts" setup>
import { computed, h } from 'vue';
import type { FunctionalComponent } from 'vue';
import { useI18n } from 'vue-i18n';
import { RouterLink } from 'vue-router';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import LiveDuration from '~/components/arc/LiveDuration.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import StatusIcon from '~/components/arc/StatusIcon.vue';
import { useArc } from '~/compositions/useArc';
import useAuthentication from '~/compositions/useAuthentication';
import { useLoad } from '~/compositions/useLoad';
import { useNow } from '~/compositions/useNow';
import { useWPTitle } from '~/compositions/useWPTitle';
import type { Runner, RunnerTask } from '~/lib/arc';
import { duration, relative } from '~/lib/format';

const { t } = useI18n();
const now = useNow();
const { user } = useAuthentication();
const { data, error, load } = useLoad(useArc().runners, {});
void load();

// 라벨 이름 앞의 ! 는 그 라벨을 적은 작업만 받는다는 뜻이다
const label = (k: string, v: string) =>
  k.startsWith('!') ? `${k.slice(1)}=${v} ${t('arc.runners.only')}` : `${k}=${v}`;

// 실행기는 몇 초마다 연락한다. 2분 넘게 소식이 없으면 끊긴 것으로 본다
const online = (a: Runner) => data.value!.now - a.last_contact < 120;

const RunnerJob: FunctionalComponent<{ job: RunnerTask }> = ({ job }) =>
  job.number
    ? h(
        RouterLink,
        {
          class: 'link truncate',
          to: { name: 'repo-pipeline', params: { repoId: job.repo_id, pipelineId: job.number } },
        },
        () => `${job.repo} #${job.number} · ${job.workflow}`,
      )
    : h('span', { class: 'text-ink-3' }, t('arc.runners.private'));
RunnerJob.props = ['job'];

useWPTitle(computed(() => [t('arc.runners.title')]));
</script>

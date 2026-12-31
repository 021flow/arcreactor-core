<template>
  <PageHead :title="$t('arc.side.deployments')" />
  <section v-if="error && !data" class="panel"><LoadError :message="error" @retry="load" /></section>
  <div v-else-if="!data" class="skeleton h-40 rounded-xl!" />
  <section v-else-if="data.length === 0" class="panel">
    <EmptyState icon="deploy" :title="$t('arc.deploy.none')" :text="$t('arc.deploy.none_text')" />
  </section>
  <div v-else class="flex flex-col gap-5">
    <section v-for="[target, runs] in targets" :key="target" class="panel overflow-hidden">
      <div class="panel-head flex-wrap">
        <ArcIcon name="deploy" class="text-ink-3" />
        <h2 class="font-semibold">{{ target }}</h2>
        <p class="text-ink-3 ml-auto flex items-center gap-2 text-sm">
          <template v-if="live(runs)"
            >{{ $t('arc.deploy.current') }}<code class="text-ink font-mono">{{ live(runs)!.commit.slice(0, 7) }}</code
            ><RelTime :at="live(runs)!.finished"
          /></template>
          <template v-else>{{ $t('arc.deploy.never') }}</template>
        </p>
      </div>
      <ul>
        <RunRow v-for="r in runs.slice(0, 10)" :key="r.id" :run="r" :can-push="permissions.push" @changed="soon(200)" />
      </ul>
    </section>
  </div>
</template>

<script lang="ts" setup>
import { computed, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import RelTime from '~/components/arc/RelTime.vue';
import RunRow from '~/components/arc/RunRow.vue';
import { useArc } from '~/compositions/useArc';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import type { Run } from '~/lib/arc';

const { t } = useI18n();
const arc = useArc();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const { data, error, load, soon } = useLoad(async () => arc.deployments(repo.value.id), { repo: () => repo.value.id });
watch(() => repo.value.id, load, { immediate: true });

const targets = computed(() => {
  const out = new Map<string, Run[]>();
  data.value?.forEach((r) => out.set(r.deploy_to, [...(out.get(r.deploy_to) ?? []), r]));
  return [...out];
});
const live = (runs: Run[]) => runs.find((r) => r.status === 'success');
useWPTitle(computed(() => [t('arc.side.deployments'), repo.value.full_name]));
</script>

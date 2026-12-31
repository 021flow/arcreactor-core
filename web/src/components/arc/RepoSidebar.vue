<template>
  <aside class="side shrink-0 md:w-60 lg:w-64">
    <button
      type="button"
      class="btn mb-2 w-full justify-between! md:hidden"
      :aria-expanded="open"
      @click="open = !open"
    >
      <span class="flex items-center gap-2"><ArcIcon name="menu" />{{ $t('arc.nav.menu') }}</span>
      <ArcIcon name="caret" :size="14" :class="{ 'rotate-180': open }" />
    </button>
    <nav
      class="flex flex-col gap-5 max-md:pb-4 md:sticky md:top-6"
      :class="{ 'max-md:hidden': !open }"
      @click="open = false"
    >
      <section>
        <h2 class="head">
          {{ $t('arc.side.workflows') }}
          <router-link
            v-if="permissions.push"
            :to="{ name: 'repo-new-workflow' }"
            class="hover:text-ink ml-auto rounded"
            :title="$t('arc.side.new')"
            :aria-label="$t('arc.side.new')"
          >
            <ArcIcon name="plus" :size="16" />
          </router-link>
        </h2>
        <router-link class="item" :class="{ on: onRuns && !route.query.workflow }" :to="{ name: 'repo' }">
          <ArcIcon name="list" />{{ $t('arc.side.all') }}
        </router-link>
        <router-link
          v-for="w in workflows"
          :key="w.name"
          class="item"
          :class="{ on: onRuns && route.query.workflow === w.name, 'opacity-55': w.disabled }"
          :to="{ name: 'repo', query: { workflow: w.name } }"
        >
          <StatusIcon v-if="w.runs > 0 && !w.disabled" :status="w.state" />
          <ArcIcon v-else name="stop" :size="16" />
          <span class="truncate">{{ w.name }}</span>
        </router-link>
      </section>
      <section v-for="s in sections" :key="s.title">
        <h2 class="head">{{ s.title }}</h2>
        <router-link v-for="l in s.links" :key="l.name" class="item" active-class="on" :to="{ name: l.name }">
          <ArcIcon :name="l.icon" />{{ l.text }}
        </router-link>
      </section>
    </nav>
  </aside>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import { requiredInject } from '~/compositions/useInjectProvide';
import type { WorkflowState } from '~/lib/arc';

import type { ArcIconName } from './ArcIcon.vue';
import ArcIcon from './ArcIcon.vue';
import StatusIcon from './StatusIcon.vue';

defineProps<{ workflows: WorkflowState[] }>();

const { t } = useI18n();
const route = useRoute();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const open = ref(false);
const onRuns = computed(() => route.name === 'repo');

interface Link {
  name: string;
  icon: ArcIconName;
  text: string;
}

const sections = computed<{ title: string; links: Link[] }[]>(() => [
  {
    title: t('arc.side.explore'),
    links: [
      { name: 'repo-insights', icon: 'insights', text: t('arc.side.insights') },
      { name: 'repo-tests', icon: 'tests', text: t('arc.side.tests') },
      { name: 'repo-branches', icon: 'branch', text: t('arc.side.branches') },
      ...(repo.value.pr_enabled && repo.value.allow_pr
        ? [{ name: 'repo-pull-requests', icon: 'pull-request', text: t('arc.side.pulls') } as Link]
        : []),
      { name: 'repo-deployments', icon: 'deploy', text: t('arc.side.deployments') },
    ],
  },
  {
    title: t('arc.side.resources'),
    links: [
      { name: 'repo-artifacts', icon: 'artifact', text: t('arc.side.artifacts') },
      { name: 'repo-caches', icon: 'cache', text: t('arc.side.caches') },
      { name: 'runners', icon: 'runner', text: t('arc.side.runners') },
      ...(permissions.value.admin
        ? ([
            { name: 'repo-settings-crons', icon: 'cron', text: t('arc.side.crons') },
            { name: 'repo-settings', icon: 'settings', text: t('arc.side.settings') },
          ] as Link[])
        : []),
    ],
  },
]);
</script>

<style scoped>
.head {
  display: flex;
  align-items: center;
  padding: 0 0.625rem 0.375rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--ink-3);
}
.item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  min-height: 34px;
  padding: 0 0.625rem;
  border-radius: 8px;
  font-size: 0.875rem;
  color: var(--ink-2);
}
.item:hover {
  background: var(--hover);
  color: var(--ink);
}
.item.on {
  background: color-mix(in srgb, var(--arc) 12%, transparent);
  color: var(--ink);
  font-weight: 500;
}
</style>

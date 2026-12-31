<template>
  <PageHead :title="workflow || $t('arc.side.all')" :text="data ? $t('arc.runs.count', { n: data.total }) : undefined">
    <label class="relative w-full sm:w-80">
      <ArcIcon name="search" :size="16" class="text-ink-3 absolute top-2.5 left-3" />
      <input
        v-model="text"
        data-search
        type="search"
        class="field pl-9!"
        :placeholder="$t('arc.runs.search')"
        :aria-label="$t('arc.runs.search')"
      />
    </label>
    <button v-if="permissions.push" type="button" class="btn btn-primary" @click="dispatching = true">
      <ArcIcon name="play" :size="16" />{{ $t('arc.dispatch.title') }}
    </button>
    <DropMenu v-if="workflow && permissions.push">
      <template #button="{ open, toggle }">
        <button
          type="button"
          class="btn btn-icon"
          :aria-expanded="open"
          :aria-label="$t('arc.nav.menu')"
          @click="toggle"
        >
          <ArcIcon name="more" />
        </button>
      </template>
      <template #default="{ close }">
        <button type="button" class="menu-item" @click="(close(), toggleWorkflow())">
          <ArcIcon :name="current?.disabled ? 'play' : 'stop'" />{{
            $t(current?.disabled ? 'arc.runs.enable' : 'arc.runs.disable')
          }}
        </button>
        <a class="menu-item" :href="badgeUrl" target="_blank"
          ><ArcIcon name="tag" />{{ $t('repo.settings.badge.badge') }}</a
        >
      </template>
    </DropMenu>
  </PageHead>

  <div v-if="current?.disabled" class="panel border-warn/40! mb-4 flex flex-wrap items-center gap-3 px-4 py-3 text-sm">
    <ArcIcon name="stop" class="text-warn" />
    <span class="flex-1">{{ $t('arc.runs.disabled') }}</span>
    <button v-if="permissions.push" type="button" class="btn" @click="toggleWorkflow">
      {{ $t('arc.runs.enable') }}
    </button>
  </div>

  <section class="panel overflow-hidden">
    <div class="panel-head flex-wrap gap-1! pl-2!">
      <FilterMenu
        v-for="f in filters"
        :key="f.key"
        :model-value="q(f.key)"
        :title="f.title"
        :options="f.options"
        :kind="f.kind"
        @update:model-value="(v) => set({ [f.key]: v })"
      />
      <span v-if="q('pr')" class="chip ml-1">
        <ArcIcon name="pull-request" :size="13" />{{ $t('arc.runs.pull', { n: q('pr') }) }}
        <button type="button" class="cursor-pointer" :aria-label="$t('arc.runs.clear')" @click="set({ pr: '' })">
          <ArcIcon name="close" :size="12" />
        </button>
      </span>
      <button v-if="filtered" type="button" class="btn btn-ghost ml-auto h-8!" @click="clear">
        <ArcIcon name="close" :size="14" />{{ $t('arc.runs.clear') }}
      </button>
    </div>
    <LoadError v-if="error && !data" :message="error" @retry="load" />
    <ul v-else-if="!data" aria-hidden="true">
      <li v-for="i in 8" :key="i" class="border-line flex items-center gap-3 border-t px-4 py-3.5 first:border-0">
        <span class="skeleton size-[18px] rounded-full!" />
        <span class="flex flex-1 flex-col gap-2"
          ><span class="skeleton h-3.5" :style="{ width: `${30 + ((i * 17) % 40)}%` }" /><span
            class="skeleton h-2.5 w-44"
        /></span>
      </li>
    </ul>
    <ul v-else-if="data.runs.length > 0" :class="{ 'opacity-60 transition-opacity delay-200': loading && moved }">
      <RunRow
        v-for="r in data.runs"
        :key="r.id"
        :run="r"
        :workflow="workflow"
        :can-push="permissions.push"
        @changed="soon(200)"
      />
    </ul>
    <EmptyState
      v-else-if="filtered || workflow"
      icon="search"
      :title="$t('arc.runs.none')"
      :text="$t('arc.runs.none_text')"
    >
      <button v-if="filtered" type="button" class="btn" @click="clear">{{ $t('arc.runs.clear') }}</button>
    </EmptyState>
    <NewWorkflow v-else />
    <PagerBar
      v-if="data"
      :page="page"
      :per-page="25"
      :total="data.total"
      class="border-line border-t"
      @update:page="(p) => set({ page: p > 1 ? String(p) : '' })"
    />
  </section>

  <RunWorkflowBox v-if="dispatching" :workflow="workflow" @close="dispatching = false" />
</template>

<script lang="ts" setup>
import { watchDebounced } from '@vueuse/core';
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import DropMenu from '~/components/arc/DropMenu.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import FilterMenu from '~/components/arc/FilterMenu.vue';
import LoadError from '~/components/arc/LoadError.vue';
import NewWorkflow from '~/components/arc/NewWorkflow.vue';
import PageHead from '~/components/arc/PageHead.vue';
import PagerBar from '~/components/arc/PagerBar.vue';
import RunRow from '~/components/arc/RunRow.vue';
import RunWorkflowBox from '~/components/arc/RunWorkflowBox.vue';
import { useArc } from '~/compositions/useArc';
import { confirmAction } from '~/compositions/useConfirm';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';

const arc = useArc();
const route = useRoute();
const router = useRouter();
const { t } = useI18n();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const workflows = requiredInject('workflows');
const reloadWorkflows = requiredInject('reload-workflows');

// 거르기 조건은 주소에 둔다. 뒤로 가기와 링크 공유가 그대로 된다.
const q = (k: string) => (typeof route.query[k] === 'string' ? route.query[k] : '');
const FILTERS = ['event', 'status', 'branch', 'actor', 'pr', 'q'];
const workflow = computed(() => q('workflow'));
const page = computed(() => Number(q('page')) || 1);
const filtered = computed(() => FILTERS.some((k) => q(k)));
const moved = ref(false);

function set(change: Record<string, string>) {
  moved.value = true;
  const next = { ...route.query, page: '', ...change };
  void router.push({ query: Object.fromEntries(Object.entries(next).filter(([, v]) => v)) });
}
const clear = () => set(Object.fromEntries(FILTERS.map((k) => [k, ''])));

const text = ref(q('q'));
watch(
  () => q('q'),
  (v) => (text.value = v),
);
watchDebounced(text, (v) => v.trim() !== q('q') && set({ q: v.trim() }), { debounce: 250 });

const live = { repo: () => repo.value.id };
const { data, error, loading, load, soon } = useLoad(
  async () =>
    arc.runs(repo.value.id, {
      workflow: workflow.value,
      page: page.value,
      ...Object.fromEntries(FILTERS.map((k) => [k, q(k)])),
    }),
  live,
);
const { data: facets, load: loadFacets } = useLoad(async () => arc.facets(repo.value.id), live);
watch(
  [() => route.query, () => repo.value.id],
  async ([, id], old) => {
    if (route.name !== 'repo') {
      return;
    }
    if (old?.[1] !== id) {
      void loadFacets();
    }
    await load();
    moved.value = false;
  },
  { immediate: true },
);

const filters = computed(() => [
  { key: 'event', title: t('arc.runs.event'), options: facets.value?.events ?? [], kind: 'event' as const },
  { key: 'status', title: t('arc.runs.status'), options: facets.value?.statuses ?? [], kind: 'status' as const },
  { key: 'branch', title: t('arc.runs.branch'), options: facets.value?.branches ?? [] },
  { key: 'actor', title: t('arc.runs.actor'), options: facets.value?.actors ?? [] },
]);

const current = computed(() => workflows.value?.find((w) => w.name === workflow.value));
const badgeUrl = computed(
  () => `/api/badges/${repo.value.id}/status.svg?workflow=${encodeURIComponent(workflow.value)}`,
);

async function toggleWorkflow() {
  const off = !current.value?.disabled;
  if (
    off &&
    !(await confirmAction({
      title: t('arc.runs.disable_ask', { name: workflow.value }),
      text: t('arc.runs.disable_text'),
      action: t('arc.runs.disable'),
    }))
  ) {
    return;
  }
  await arc.setWorkflowDisabled(repo.value.id, workflow.value, off);
  await reloadWorkflows();
}

const dispatching = computed({
  get: () => q('dispatch') !== '' && permissions.value.push,
  set: (v) => {
    const { dispatch: _, ...rest } = route.query;
    void router.replace({ query: v ? { ...rest, dispatch: '1' } : rest });
  },
});

useWPTitle(computed(() => [workflow.value || t('arc.side.all'), repo.value.full_name]));
</script>

<template>
  <ModalBox width="40rem" @close="$emit('close')">
    <label class="border-line flex items-center gap-3 border-b px-4">
      <ArcIcon name="search" class="text-ink-3" />
      <input
        v-model="query"
        autofocus
        type="text"
        class="h-13 w-full bg-transparent text-base outline-none!"
        :placeholder="$t('arc.palette.hint')"
        :aria-label="$t('arc.palette.hint')"
        role="combobox"
        aria-expanded="true"
        aria-controls="palette-list"
        @keydown="onKey"
      />
    </label>
    <div id="palette-list" ref="list" role="listbox" class="max-h-[60vh] overflow-y-auto p-1.5">
      <template v-for="group in groups" :key="group.title">
        <p class="text-ink-3 px-2.5 pt-2 pb-1 text-xs">{{ group.title }}</p>
        <button
          v-for="item in group.items"
          :key="item.key"
          type="button"
          role="option"
          class="menu-item"
          :aria-selected="flat[at]?.key === item.key"
          @pointermove="at = flat.findIndex((x) => x.key === item.key)"
          @click="run(item)"
        >
          <StatusIcon v-if="item.status" :status="item.status" />
          <ArcIcon v-else :name="item.icon ?? 'right'" class="text-ink-3" />
          <span class="min-w-0 flex-1 truncate">{{ item.text }}</span>
          <span v-if="item.hint" class="text-ink-3 max-w-52 truncate text-xs">{{ item.hint }}</span>
        </button>
      </template>
      <p v-if="flat.length === 0" class="text-ink-3 p-6 text-center text-sm">{{ $t('arc.palette.none') }}</p>
    </div>
  </ModalBox>
</template>

<script lang="ts" setup>
import { watchDebounced } from '@vueuse/core';
import Fuse from 'fuse.js';
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { RouteLocationRaw } from 'vue-router';
import { useRoute, useRouter } from 'vue-router';

import { useArc } from '~/compositions/useArc';
import useAuthentication from '~/compositions/useAuthentication';
import { useHelp } from '~/compositions/useHelp';
import { useTheme } from '~/compositions/useTheme';
import type { PipelineStatus } from '~/lib/api/types';
import type { Run } from '~/lib/arc';
import { runTitle } from '~/lib/run';
import { useRepoStore } from '~/store/repos';

import type { ArcIconName } from './ArcIcon.vue';
import ArcIcon from './ArcIcon.vue';
import ModalBox from './ModalBox.vue';
import StatusIcon from './StatusIcon.vue';

const emit = defineEmits<{ (event: 'close'): void }>();

interface Item {
  key: string;
  text: string;
  hint?: string;
  icon?: ArcIconName;
  status?: PipelineStatus;
  to?: RouteLocationRaw;
  act?: () => void;
}

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const arc = useArc();
const { user } = useAuthentication();
const { theme, storeTheme } = useTheme();
const repoStore = useRepoStore();

const query = ref('');
const at = ref(0);
const list = useTemplateRef('list');
const found = ref<Run[]>([]);
const repoId = computed(() => (route.params.repoId === undefined ? undefined : Number(route.params.repoId)));

watchDebounced(
  query,
  async (q) => {
    const text = q.trim();
    const mine = text;
    const res = await arc.allRuns({ q: text, repo: repoId.value, limit: text ? 8 : 5 });
    if (query.value.trim() === mine) {
      found.value = res.runs;
    }
  },
  { debounce: 180, immediate: true },
);

const pages = computed<Item[]>(() => {
  const out: Item[] = [];
  if (repoId.value !== undefined) {
    const params = { repoId: repoId.value };
    const add = (name: string, icon: ArcIconName, text: string) =>
      out.push({ key: name, icon, text, to: { name, params } });
    add('repo', 'list', t('arc.side.all'));
    add('repo-branches', 'branch', t('arc.side.branches'));
    add('repo-pull-requests', 'pull-request', t('arc.side.pulls'));
    add('repo-tests', 'tests', t('arc.side.tests'));
    add('repo-insights', 'insights', t('arc.side.insights'));
    add('repo-artifacts', 'artifact', t('arc.side.artifacts'));
    add('repo-caches', 'cache', t('arc.side.caches'));
    add('repo-deployments', 'deploy', t('arc.side.deployments'));
    add('repo-settings', 'settings', t('arc.side.settings'));
  }
  out.push({ key: 'home', icon: 'home', text: t('arc.nav.home'), to: { name: 'repos' } });
  out.push({ key: 'runners', icon: 'runner', text: t('arc.side.runners'), to: { name: 'runners' } });
  out.push({ key: 'help', icon: 'help', text: t('arc.help.title'), to: { name: 'help' } });
  if (user?.admin) {
    out.push({ key: 'admin', icon: 'admin', text: t('arc.nav.admin'), to: { name: 'admin-settings' } });
  }
  return out;
});

const actions = computed<Item[]>(() => [
  ...(repoId.value === undefined
    ? []
    : [
        {
          key: 'dispatch',
          icon: 'play',
          text: t('arc.dispatch.title'),
          to: { name: 'repo', params: { repoId: repoId.value }, query: { dispatch: '1' } },
        } as Item,
      ]),
  { key: 'add', icon: 'plus', text: t('arc.nav.add_repo'), to: { name: 'repo-add' } },
  {
    key: 'theme',
    icon: theme.value === 'dark' ? 'sun' : 'moon',
    text: t(theme.value === 'dark' ? 'arc.nav.theme_light' : 'arc.nav.theme_dark'),
    act: () => (storeTheme.value = theme.value === 'dark' ? 'light' : 'dark'),
  },
]);

const repos = computed<Item[]>(() =>
  repoStore.ownedRepos.map((r) => ({
    key: `repo-${r.id}`,
    icon: 'folder',
    text: r.full_name,
    to: { name: 'repo', params: { repoId: r.id } },
  })),
);

// 도움말의 제목은 무언가를 찾을 때만 보여 준다
const help = useHelp();
const topics = computed<Item[]>(() =>
  (help.value?.sections ?? []).flatMap((s) => [
    { key: `help-${s.id}`, icon: 'help' as const, text: s.title, to: { name: 'help', hash: `#${s.id}` } },
    ...s.blocks.flatMap((b) =>
      'h' in b && b.id
        ? [{ key: `help-${b.id}`, icon: 'help' as const, text: b.h, to: { name: 'help', hash: `#${b.id}` } }]
        : [],
    ),
  ]),
);

const runs = computed<Item[]>(() =>
  found.value.map((r) => ({
    key: `run-${r.id}`,
    status: r.status,
    text: runTitle(r),
    hint: `${repoStore.repos.get(r.repo_id)?.name ?? ''} #${r.number}`,
    to: { name: 'repo-pipeline', params: { repoId: r.repo_id, pipelineId: r.number } },
  })),
);

function narrow(items: Item[], limit: number): Item[] {
  const q = query.value.trim();
  if (!q) {
    return items.slice(0, limit);
  }
  return new Fuse(items, { keys: ['text'], threshold: 0.35, ignoreLocation: true })
    .search(q, { limit })
    .map((r) => r.item);
}

const groups = computed(() =>
  [
    { title: t('arc.palette.repos'), items: narrow(repos.value, 6) },
    { title: t('arc.palette.pages'), items: narrow(pages.value, query.value ? 6 : 12) },
    { title: t('arc.palette.runs'), items: runs.value },
    { title: t('arc.palette.actions'), items: narrow(actions.value, 5) },
    { title: t('arc.help.title'), items: query.value.trim() ? narrow(topics.value, 4) : [] },
  ].filter((g) => g.items.length > 0),
);
const flat = computed(() => groups.value.flatMap((g) => g.items));
watch(flat, () => (at.value = Math.min(at.value, Math.max(0, flat.value.length - 1))));
watch(query, () => (at.value = 0));

async function run(item: Item) {
  emit('close');
  item.act?.();
  if (item.to) {
    await router.push(item.to);
  }
}

async function onKey(e: KeyboardEvent) {
  if (e.isComposing) {
    return;
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault();
    const n = flat.value.length;
    at.value = n === 0 ? 0 : (at.value + (e.key === 'ArrowDown' ? 1 : -1) + n) % n;
    await nextTick();
    list.value?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
  } else if (e.key === 'Enter' && flat.value[at.value]) {
    e.preventDefault();
    await run(flat.value[at.value]);
  }
}
</script>

<template>
  <PageHead :title="$t('arc.side.branches')" />
  <section class="panel overflow-hidden">
    <ul>
      <li v-for="b in sorted" :key="b" class="border-line border-t first:border-0">
        <router-link
          class="hover:bg-hover flex items-center gap-3 px-5 py-3 text-sm"
          :to="{ name: 'repo', query: { branch: b } }"
        >
          <ArcIcon name="branch" class="text-ink-3" />
          <span class="min-w-0 truncate font-mono">{{ b }}</span>
          <span v-if="b === repo.default_branch" class="chip">{{ $t('default') }}</span>
          <ArcIcon name="right" :size="16" class="text-ink-3 ml-auto" />
        </router-link>
      </li>
    </ul>
    <div v-if="loading" class="skeleton m-5 h-4 w-1/3" />
    <EmptyState
      v-else-if="branches.length === 0"
      icon="branch"
      :title="$t('empty_list', { entity: $t('repo.branches') })"
    />
  </section>
</template>

<script lang="ts" setup>
import { computed, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import PageHead from '~/components/arc/PageHead.vue';
import useApiClient from '~/compositions/useApiClient';
import { requiredInject } from '~/compositions/useInjectProvide';
import { usePagination } from '~/compositions/usePaginate';
import { useWPTitle } from '~/compositions/useWPTitle';

const api = useApiClient();
const { t } = useI18n();
const repo = requiredInject('repo');
const {
  resetPage,
  data: branches,
  loading,
} = usePagination<string>(async (page) => api.getRepoBranches(repo.value.id, { page }));
watch(repo, resetPage);

// 기본 브랜치를 맨 위에 둔다
const sorted = computed(() => {
  const main = repo.value.default_branch;
  return branches.value.toSorted((a, b) => Number(b === main) - Number(a === main));
});
useWPTitle(computed(() => [t('arc.side.branches'), repo.value.full_name]));
</script>

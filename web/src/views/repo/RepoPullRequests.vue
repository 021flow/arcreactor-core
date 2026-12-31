<template>
  <PageHead :title="$t('arc.side.pulls')" />
  <section class="panel overflow-hidden">
    <ul>
      <li v-for="p in pulls" :key="p.index" class="border-line border-t first:border-0">
        <router-link
          class="hover:bg-hover flex items-center gap-3 px-5 py-3 text-sm"
          :to="{ name: 'repo', query: { pr: p.index } }"
        >
          <ArcIcon name="pull-request" class="text-ink-3" />
          <span class="min-w-0 truncate">{{ p.title }}</span>
          <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
          <span class="tnum text-ink-3 shrink-0">#{{ p.index }}</span>
          <ArcIcon name="right" :size="16" class="text-ink-3 ml-auto" />
        </router-link>
      </li>
    </ul>
    <div v-if="loading" class="skeleton m-5 h-4 w-1/3" />
    <EmptyState
      v-else-if="pulls.length === 0"
      icon="pull-request"
      :title="$t('empty_list', { entity: $t('repo.pull_requests') })"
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
import type { PullRequest } from '~/lib/api/types';

const api = useApiClient();
const { t } = useI18n();
const repo = requiredInject('repo');
const {
  resetPage,
  data: pulls,
  loading,
} = usePagination<PullRequest>(async (page) => api.getRepoPullRequests(repo.value.id, { page }));
watch(repo, resetPage);
useWPTitle(computed(() => [t('arc.side.pulls'), repo.value.full_name]));
</script>

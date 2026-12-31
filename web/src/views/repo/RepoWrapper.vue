<template>
  <template v-if="repo && repoPermissions">
    <router-view v-if="route.meta.wide" />
    <div v-else class="mx-auto flex w-full max-w-[84rem] flex-col px-4 py-6 md:flex-row md:gap-8">
      <RepoSidebar :workflows="workflows ?? []" />
      <main class="min-w-0 flex-1">
        <Warning v-if="permSyncFailed" class="mb-4 text-sm" :text="$t('repo.perm_sync_failed')" />
        <router-view />
      </main>
    </div>
  </template>
</template>

<script lang="ts" setup>
import type { Ref } from 'vue';
import { computed, onMounted, ref, toRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import RepoSidebar from '~/components/arc/RepoSidebar.vue';
import Warning from '~/components/atomic/Warning.vue';
import useApiClient from '~/compositions/useApiClient';
import { useArc } from '~/compositions/useArc';
import useAuthentication from '~/compositions/useAuthentication';
import useConfig from '~/compositions/useConfig';
import { provide } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import useNotifications from '~/compositions/useNotifications';
import useRepos from '~/compositions/useRepos';
import useUserConfig from '~/compositions/useUserConfig';
import type { Repo, RepoPermissions } from '~/lib/api/types';
import { usePipelineStore } from '~/store/pipelines';
import { useRepoStore } from '~/store/repos';

const props = defineProps<{
  repoId: string;
}>();

const _repoId = toRef(props, 'repoId');
const repositoryId = computed(() => Number.parseInt(_repoId.value, 10));
const repoStore = useRepoStore();
const pipelineStore = usePipelineStore();
const apiClient = useApiClient();
const notifications = useNotifications();
const { isAuthenticated, user } = useAuthentication();
const route = useRoute();
const router = useRouter();
const i18n = useI18n();
const config = useConfig();
const { updateLastAccess } = useRepos();
const { setUserConfig } = useUserConfig();

const repo = repoStore.getRepo(repositoryId);
const repoPermissions = ref<RepoPermissions>();
const pipelines = pipelineStore.getRepoPipelines(repositoryId);
provide('repo', repo as Ref<Repo>); // can't be undefined because of v-if in template
provide('repo-permissions', repoPermissions as Ref<RepoPermissions>); // can't be undefined because of v-if in template
provide('pipelines', pipelines);

const arc = useArc();
const { data: workflows, load: loadWorkflows } = useLoad(async () => arc.workflows(repositoryId.value), {
  repo: () => repositoryId.value,
});
provide('workflows', workflows);
provide('reload-workflows', loadWorkflows);

async function loadRepo() {
  repoPermissions.value = await apiClient.getRepoPermissions(repositoryId.value);
  if (!repoPermissions.value.pull) {
    notifications.notify({ type: 'error', title: i18n.t('repo.not_allowed') });
    // no access and not authenticated, redirect to login
    if (!isAuthenticated) {
      setUserConfig('redirectUrl', route.fullPath); // 로그인하면 이 화면으로 돌아온다
      await router.replace({ name: 'login' });
      return;
    }
    await router.replace({ name: 'home' });
    return;
  }

  await repoStore.loadRepo(repositoryId.value);
  void loadWorkflows();
  updateLastAccess(repositoryId.value);
}

onMounted(() => {
  loadRepo();
});

watch([repositoryId], () => {
  loadRepo();
});

// the server re-syncs permissions older than the interval with the forge on every request,
// so a still-outdated timestamp means the sync failed
const permSyncFailed = computed(() => {
  if (!user || user.admin || !repo.value || !repoPermissions.value || user.forge_id !== repo.value.forge_id) {
    return false;
  }
  return repoPermissions.value.synced + config.permSyncInterval < Date.now() / 1000;
});
</script>

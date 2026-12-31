<template>
  <nav class="bar flex h-14 shrink-0 items-center gap-2 px-3 text-sm md:px-4">
    <router-link
      :to="{ name: 'home' }"
      class="flex shrink-0 items-center gap-2.5 rounded-lg p-1"
      :title="$t('arc.nav.home')"
    >
      <img src="/favicon.svg" alt="" class="size-8" :style="{ filter: 'drop-shadow(0 0 7px var(--glow))' }" />
      <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
      <span v-if="!repo" class="font-brand text-[0.8rem] tracking-tight">arcreactor</span>
    </router-link>
    <template v-if="repo">
      <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
      <span class="text-ink-3">/</span>
      <router-link
        :to="{ name: 'org', params: { orgId: repo.org_id } }"
        class="text-ink-2 hover:text-ink hidden rounded px-1 md:inline"
        >{{ repo.owner }}</router-link
      >
      <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
      <span class="text-ink-3 hidden md:inline">/</span>
      <router-link
        :to="{ name: 'repo', params: { repoId: repo.id } }"
        class="min-w-0 truncate rounded px-1 font-semibold"
        >{{ repo.name }}</router-link
      >
      <a
        :href="httpUrl(repo.forge_url)"
        target="_blank"
        rel="noopener noreferrer"
        class="btn btn-ghost btn-icon"
        :title="$t('repo.open_in_forge')"
        :aria-label="$t('repo.open_in_forge')"
      >
        <ArcIcon name="github" :size="18" />
      </a>
    </template>

    <div class="ml-auto flex items-center gap-1.5">
      <template v-if="user">
        <button
          type="button"
          class="field text-ink-3! hidden w-64 cursor-pointer items-center gap-2 md:flex"
          @click="$emit('search')"
        >
          <ArcIcon name="search" :size="16" />
          <span class="flex-1 text-left">{{ $t('arc.nav.search') }}</span>
          <kbd class="border-line-2 rounded border px-1.5 font-sans text-[0.7rem]">{{ shortcut }}</kbd>
        </button>
        <button
          type="button"
          class="btn btn-ghost btn-icon md:hidden"
          :aria-label="$t('arc.nav.search')"
          @click="$emit('search')"
        >
          <ArcIcon name="search" />
        </button>

        <DropMenu width="22rem">
          <template #button="{ open, toggle }">
            <button
              type="button"
              class="btn btn-ghost px-2!"
              :aria-expanded="open"
              :title="activeLabel"
              :aria-label="activeLabel"
              @click="toggle"
            >
              <StatusIcon v-if="active.length > 0" status="running" :size="17" />
              <ArcIcon v-else name="list" />
              <span v-if="active.length > 0" class="tnum text-ink">{{ active.length }}</span>
            </button>
          </template>
          <template #default="{ close }">
            <router-link
              v-for="r in active"
              :key="`${r.repo_id}/${r.number}`"
              class="menu-item"
              :to="{ name: 'repo-pipeline', params: { repoId: r.repo_id, pipelineId: r.number } }"
              @click="close()"
            >
              <StatusIcon :status="r.status" />
              <span class="min-w-0 flex-1">
                <span class="block truncate">{{ runTitle(r) }}</span>
                <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
                <span class="text-ink-3 block truncate text-xs">{{ repoName(r.repo_id) }} #{{ r.number }}</span>
              </span>
              <LiveDuration :of="r" class="text-ink-3 text-xs" />
            </router-link>
            <p v-if="active.length === 0" class="text-ink-3 p-2 text-sm">{{ $t('arc.nav.active_none') }}</p>
          </template>
        </DropMenu>

        <router-link
          :to="{ name: 'help' }"
          class="btn btn-ghost btn-icon max-sm:hidden"
          :title="$t('arc.help.title')"
          :aria-label="$t('arc.help.title')"
        >
          <ArcIcon name="help" />
        </router-link>

        <DropMenu>
          <template #button="{ open, toggle }">
            <button
              type="button"
              class="ml-1 cursor-pointer rounded-full"
              :aria-expanded="open"
              :aria-label="$t('arc.nav.menu')"
              @click="toggle"
            >
              <img :src="user.avatar_url" alt="" class="border-line-2 size-8 rounded-full border" />
            </button>
          </template>
          <template #default="{ close }">
            <p class="text-ink-3 px-2.5 py-1 text-xs">{{ user.login }}</p>
            <router-link :to="{ name: 'user' }" class="menu-item" @click="close()"
              ><ArcIcon name="account" />{{ $t('arc.nav.account') }}</router-link
            >
            <router-link v-if="user.admin" :to="{ name: 'admin-settings' }" class="menu-item" @click="close()"
              ><ArcIcon name="admin" />{{ $t('arc.nav.admin') }}</router-link
            >
            <router-link :to="{ name: 'help' }" class="menu-item" @click="close()"
              ><ArcIcon name="help" />{{ $t('arc.help.title') }}</router-link
            >
            <button type="button" class="menu-item" @click="storeTheme = theme === 'dark' ? 'light' : 'dark'">
              <ArcIcon :name="theme === 'dark' ? 'sun' : 'moon'" />{{
                $t(theme === 'dark' ? 'arc.nav.theme_light' : 'arc.nav.theme_dark')
              }}
            </button>
            <a href="/logout" class="menu-item"><ArcIcon name="logout" />{{ $t('arc.nav.logout') }}</a>
          </template>
        </DropMenu>
      </template>
      <router-link v-else :to="{ name: 'login' }" class="btn" @click="setUserConfig('redirectUrl', route.fullPath)">{{
        $t('login')
      }}</router-link>
    </div>
  </nav>
</template>

<script lang="ts" setup>
import { computed, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import DropMenu from '~/components/arc/DropMenu.vue';
import LiveDuration from '~/components/arc/LiveDuration.vue';
import StatusIcon from '~/components/arc/StatusIcon.vue';
import useAuthentication from '~/compositions/useAuthentication';
import { useTheme } from '~/compositions/useTheme';
import useUserConfig from '~/compositions/useUserConfig';
import { runTitle } from '~/lib/run';
import { httpUrl } from '~/lib/utils';
import { usePipelineStore } from '~/store/pipelines';
import { useRepoStore } from '~/store/repos';

defineEmits<{ (event: 'search'): void }>();

const { t } = useI18n();
const route = useRoute();
const { user } = useAuthentication();
const { theme, storeTheme } = useTheme();
const { setUserConfig } = useUserConfig();
const repoStore = useRepoStore();
const pipelineStore = usePipelineStore();

const shortcut = /Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘K' : 'Ctrl K';
const repo = computed(() =>
  route.params.repoId === undefined ? undefined : repoStore.repos.get(Number(route.params.repoId)),
);
const active = computed(() => pipelineStore.activePipelines);
const activeLabel = computed(() =>
  active.value.length > 0 ? t('arc.nav.active', { n: active.value.length }) : t('arc.nav.active_none'),
);
const repoName = (id: number) => repoStore.repos.get(id)?.name ?? '';

onMounted(async () => {
  if (user) {
    await pipelineStore.loadPipelineFeed();
  }
});
</script>

<style scoped>
.bar {
  border-bottom: 1px solid var(--line);
  background: var(--glass-top);
  backdrop-filter: blur(14px);
}
</style>

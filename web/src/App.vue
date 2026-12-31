<template>
  <div class="relative z-1 flex h-full w-full flex-col antialiased">
    <router-view v-if="layout === 'blank'" />
    <template v-else>
      <Navbar @search="palette = true" />
      <div id="scroll-component" class="min-h-0 flex-1 overflow-y-auto">
        <router-view />
      </div>
    </template>
    <CommandPalette v-if="palette" @close="palette = false" />
    <ConfirmBox />
    <notifications position="bottom right" :duration="5000" />
  </div>
</template>

<script lang="ts" setup>
import { useEventListener } from '@vueuse/core';
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import CommandPalette from '~/components/arc/CommandPalette.vue';
import ConfirmBox from '~/components/arc/ConfirmBox.vue';
import Navbar from '~/components/layout/header/Navbar.vue';
import useApiClient from '~/compositions/useApiClient';
import useAuthentication from '~/compositions/useAuthentication';
import useNotifications from '~/compositions/useNotifications';
import { setReactorView } from '~/lib/reactor';

const route = useRoute();
const router = useRouter();
const { notify } = useNotifications();
const { t, locale } = useI18n();
const { user } = useAuthentication();

// eslint-disable-next-line promise/prefer-await-to-callbacks
useApiClient().setErrorHandler((err) => {
  notify({ title: err.status === 404 ? t('errors.not_found') : err.message || t('unknown_error'), type: 'error' });
});

const layout = computed(() => route.meta.layout ?? 'default');
watch(layout, (v) => setReactorView(v === 'blank' ? 'login' : 'app'), { immediate: true });
watch(locale, () => document.documentElement.setAttribute('lang', locale.value), { immediate: true });

const palette = ref(false);
useEventListener(window, 'keydown', (e) => {
  if (!user) {
    return;
  }
  const typing = (e.target as HTMLElement).closest('input, textarea, select, [contenteditable]') !== null;
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault();
    palette.value = !palette.value;
  } else if (e.key === '/' && !typing && !e.metaKey && !e.ctrlKey) {
    // 화면에 찾기 칸이 있으면 그 칸으로, 없으면 전체 찾기로 간다
    e.preventDefault();
    const box = document.querySelector<HTMLInputElement>('[data-search]');
    if (box) {
      box.focus();
      box.select();
    } else {
      palette.value = true;
    }
  } else if (e.key === '?' && !typing) {
    void router.push({ name: 'help' });
  }
});
</script>

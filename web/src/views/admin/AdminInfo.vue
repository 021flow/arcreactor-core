<template>
  <Settings :title="$t('info')">
    <div class="flex flex-col items-center gap-3 py-6 text-center">
      <img src="/favicon.svg" alt="" class="size-24" />
      <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
      <p class="font-brand text-lg">arcreactor</p>
      <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
      <p class="text-ink-2 text-sm">arc-hub {{ hub }} · Woodpecker {{ version }}</p>
    </div>
  </Settings>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import Settings from '~/components/layout/Settings.vue';
import { useArc } from '~/compositions/useArc';
import useConfig from '~/compositions/useConfig';
import { useWPTitle } from '~/compositions/useWPTitle';

const { version } = useConfig();
const arc = useArc();
const hub = ref('');
onMounted(async () => {
  hub.value = (await arc.overview()).version;
});

const { t } = useI18n();
useWPTitle(computed(() => [t('info'), t('admin.settings.settings')]));
</script>

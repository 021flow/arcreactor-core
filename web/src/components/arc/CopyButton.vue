<template>
  <button
    type="button"
    class="btn btn-ghost btn-icon"
    :title="$t('arc.common.copy')"
    :aria-label="$t('arc.common.copy')"
    @click="copy"
  >
    <ArcIcon :name="done ? 'check' : 'copy'" :size="16" :class="{ 'text-ok': done }" />
  </button>
</template>

<script lang="ts" setup>
import { refAutoReset } from '@vueuse/core';

import ArcIcon from './ArcIcon.vue';

const props = defineProps<{ text: string | (() => string) }>();
const done = refAutoReset(false, 1500);

async function copy() {
  await navigator.clipboard.writeText(typeof props.text === 'string' ? props.text : props.text());
  done.value = true;
}
</script>

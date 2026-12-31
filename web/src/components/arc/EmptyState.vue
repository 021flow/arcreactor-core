<template>
  <div class="mx-auto flex max-w-xl flex-col items-center gap-3 px-6 py-14 text-center">
    <ArcIcon :name="icon" :size="34" class="text-ink-3" />
    <h2 class="text-base font-semibold">{{ title }}</h2>
    <p v-if="text" class="text-ink-2 text-sm text-pretty">{{ text }}</p>
    <div v-if="code" class="relative w-full">
      <pre class="code-box overflow-x-auto pr-12 text-left font-mono text-xs whitespace-pre!">{{ code }}</pre>
      <CopyButton class="absolute top-1.5 right-1.5" :text="code" />
    </div>
    <slot />
  </div>
</template>

<script lang="ts" setup>
import type { ArcIconName } from './ArcIcon.vue';
import ArcIcon from './ArcIcon.vue';
import CopyButton from './CopyButton.vue';

defineProps<{ icon: ArcIconName; title: string; text?: string; code?: string }>();
</script>

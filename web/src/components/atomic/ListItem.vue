<template>
  <component
    :is="to ? 'router-link' : clickable ? 'button' : 'div'"
    :to="to"
    class="border-line bg-panel/45 flex w-full items-center overflow-hidden rounded-xl border px-4 py-3 text-sm"
    :class="{
      'hover:border-line-2 cursor-pointer transition-colors': clickable || to,
    }"
  >
    <slot />
  </component>
</template>

<script lang="ts" setup>
import type { RouteLocationRaw } from 'vue-router';

defineProps<{
  clickable?: boolean;
  to?: RouteLocationRaw;
}>();
</script>

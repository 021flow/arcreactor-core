<template>
  <header class="mb-4 flex flex-wrap items-center gap-x-4 gap-y-3">
    <div class="min-w-0 flex-1">
      <h1 class="truncate text-xl font-semibold">{{ title }}</h1>
      <p v-if="text" class="text-ink-3 mt-0.5 text-sm">{{ text }}</p>
    </div>
    <slot />
  </header>
</template>

<script lang="ts" setup>
defineProps<{ title: string; text?: string }>();
</script>

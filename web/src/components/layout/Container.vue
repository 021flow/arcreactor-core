<template>
  <div
    class="mx-auto w-full px-4 py-4 in-[main]:px-0!"
    :class="{ 'max-w-5xl': !fullWidth && !fillWidth, 'md:px-0': fullWidth }"
  >
    <slot />
  </div>
</template>

<script setup lang="ts">
defineProps<{
  fullWidth?: boolean;
  fillWidth?: boolean;
}>();
</script>

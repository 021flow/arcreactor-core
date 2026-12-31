<template>
  <div class="flex flex-col items-center gap-3 p-10 text-center">
    <ArcIcon name="error" :size="28" class="text-bad" />
    <p class="font-medium">{{ $t('arc.common.load_failed') }}</p>
    <p class="text-ink-3 text-sm">{{ message }}</p>
    <button type="button" class="btn" @click="$emit('retry')">{{ $t('arc.common.retry') }}</button>
  </div>
</template>

<script lang="ts" setup>
import ArcIcon from './ArcIcon.vue';

defineProps<{ message: string }>();
defineEmits<{ (event: 'retry'): void }>();
</script>

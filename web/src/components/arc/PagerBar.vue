<template>
  <nav v-if="total > perPage" class="flex items-center justify-center gap-3 p-3 text-sm">
    <button type="button" class="btn btn-ghost" :disabled="page <= 1" @click="$emit('update:page', page - 1)">
      <ArcIcon name="left" :size="16" />{{ $t('arc.common.prev') }}
    </button>
    <span class="tnum text-ink-3">{{
      $t('arc.common.page', { from: (page - 1) * perPage + 1, to: Math.min(total, page * perPage), total })
    }}</span>
    <button
      type="button"
      class="btn btn-ghost"
      :disabled="page * perPage >= total"
      @click="$emit('update:page', page + 1)"
    >
      {{ $t('arc.common.next') }}<ArcIcon name="right" :size="16" />
    </button>
  </nav>
</template>

<script lang="ts" setup>
import ArcIcon from './ArcIcon.vue';

defineProps<{ page: number; perPage: number; total: number }>();
defineEmits<{ (event: 'update:page', page: number): void }>();
</script>

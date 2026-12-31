<template>
  <time :datetime="new Date(at * 1000).toISOString()" :title="dateTime(at)">{{ relative(at, now) }}</time>
</template>

<script lang="ts" setup>
import { useNow } from '~/compositions/useNow';
import { dateTime, relative } from '~/lib/format';

defineProps<{ at: number }>();
const now = useNow();
</script>

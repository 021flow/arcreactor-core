<template>
  <span v-if="value !== undefined" class="tnum">{{ duration(value) }}</span>
  <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
  <span v-else class="text-ink-3">–</span>
</template>

<script lang="ts" setup>
import { computed } from 'vue';

import { useNow } from '~/compositions/useNow';
import { duration } from '~/lib/format';
import { seconds } from '~/lib/run';

const props = defineProps<{ of: { started?: number; finished?: number } }>();
const now = useNow();
const value = computed(() => seconds(props.of, now.value));
</script>

<template>
  <component
    :is="info.to ? 'router-link' : 'span'"
    :to="info.to"
    class="chip"
    :class="{ 'hover:underline': info.to }"
    :title="info.label"
  >
    <ArcIcon :name="info.kind" :size="13" />
    <span class="truncate">{{ info.label }}</span>
  </component>
</template>

<script lang="ts" setup>
import { computed } from 'vue';

import type { Pipeline } from '~/lib/api/types';
import type { Run } from '~/lib/arc';
import { runRef } from '~/lib/run';

import ArcIcon from './ArcIcon.vue';

const props = defineProps<{ run: Run | Pipeline; repoId: number }>();
const info = computed(() => runRef(props.run, props.repoId));
</script>

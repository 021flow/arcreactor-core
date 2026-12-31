<template>
  <svg
    viewBox="0 0 16 16"
    class="status shrink-0"
    :class="`tone-${TONE[status] ?? 'idle'}`"
    :width="size"
    :height="size"
    role="img"
    :aria-label="label"
  >
    <title>{{ label }}</title>
    <!-- 도는 중: 코어가 빛나고 코일이 돈다 -->
    <g v-if="kind === 'running'">
      <circle cx="8" cy="8" r="6.2" fill="none" stroke="currentColor" stroke-width="1.8" opacity="0.22" />
      <circle
        class="spin"
        cx="8"
        cy="8"
        r="6.2"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-dasharray="13 26"
      />
      <circle class="core" cx="8" cy="8" r="2.4" fill="currentColor" />
    </g>
    <g v-else-if="kind === 'pending'" fill="none" stroke="currentColor" stroke-width="1.6">
      <circle cx="8" cy="8" r="6.2" stroke-dasharray="2.6 1.9" />
      <circle cx="8" cy="8" r="1.5" fill="currentColor" stroke="none" />
    </g>
    <g v-else>
      <circle v-if="solid" cx="8" cy="8" r="7.5" fill="currentColor" />
      <circle v-else cx="8" cy="8" r="6.6" fill="none" stroke="currentColor" stroke-width="1.6" />
      <path
        :d="mark"
        fill="none"
        :stroke="solid ? 'var(--panel)' : 'currentColor'"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </g>
  </svg>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import type { PipelineStatus } from '~/lib/api/types';
import { TONE } from '~/lib/status';

const props = withDefaults(defineProps<{ status: PipelineStatus; size?: number }>(), { size: 16 });
const { t } = useI18n();
const label = computed(() => t(`arc.status.${props.status}`));

const kind = computed(() => {
  switch (props.status) {
    case 'running':
    case 'started':
      return 'running';
    case 'pending':
    case 'created':
      return 'pending';
    default:
      return props.status;
  }
});
const solid = computed(() => ['success', 'failure', 'error', 'blocked'].includes(props.status));
const mark = computed(() => {
  switch (props.status) {
    case 'success':
      return 'M4.8 8.3 7 10.5 11.3 5.8';
    case 'failure':
    case 'error':
    case 'declined':
      return 'M5.6 5.6 10.4 10.4 M10.4 5.6 5.6 10.4';
    case 'blocked':
      return 'M8 4.4V8.6 M8 11.3V11.35';
    case 'skipped':
      return 'M5 8H11';
    default:
      return 'M4.6 11.4 11.4 4.6';
  }
});
</script>

<style scoped>
.tone-ok {
  color: var(--ok);
}
.tone-bad {
  color: var(--bad);
}
.tone-warn {
  color: var(--warn);
}
.tone-run {
  color: var(--run);
  filter: drop-shadow(0 0 4px var(--glow));
}
.tone-idle {
  color: var(--idle);
}
.spin {
  transform-origin: 8px 8px;
  animation: spin 1.1s linear infinite;
}
.core {
  transform-origin: 8px 8px;
  animation: core 1.6s ease-in-out infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@keyframes core {
  50% {
    opacity: 0.45;
    transform: scale(0.8);
  }
}
</style>

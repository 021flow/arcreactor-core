<!-- 목록 위의 거르기 단추: 이벤트·상태·브랜치·작성자 -->
<template>
  <DropMenu width="17rem">
    <template #button="{ open, toggle }">
      <button
        type="button"
        class="btn btn-ghost h-8! px-2.5!"
        :class="{ 'text-arc!': modelValue }"
        aria-haspopup="true"
        :aria-expanded="open"
        @click="toggle"
      >
        <span class="max-w-36 truncate">{{ modelValue ? labelOf(modelValue) : title }}</span>
        <ArcIcon name="caret" :size="12" />
      </button>
    </template>
    <template #default="{ close }">
      <input
        v-if="options.length > 8"
        v-model="find"
        class="field mb-1.5 shrink-0"
        type="search"
        :placeholder="$t('arc.common.find')"
        :aria-label="$t('arc.common.find')"
      />
      <button v-if="modelValue" type="button" class="menu-item" @click="pick('', close)">
        {{ $t('arc.runs.any') }}
      </button>
      <button
        v-for="o in shown"
        :key="o.value"
        type="button"
        class="menu-item"
        :aria-pressed="o.value === modelValue"
        @click="pick(o.value, close)"
      >
        <StatusIcon v-if="kind === 'status'" :status="o.value as PipelineStatus" />
        <span class="min-w-0 flex-1 truncate">{{ labelOf(o.value) }}</span>
        <ArcIcon v-if="o.value === modelValue" name="check" class="text-arc" :size="14" />
        <span v-else class="tnum text-ink-3 text-xs">{{ o.count }}</span>
      </button>
      <p v-if="shown.length === 0" class="text-ink-3 p-2 text-sm">{{ $t('arc.common.none_found') }}</p>
    </template>
  </DropMenu>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import type { PipelineStatus } from '~/lib/api/types';
import type { Facet } from '~/lib/arc';

import ArcIcon from './ArcIcon.vue';
import DropMenu from './DropMenu.vue';
import StatusIcon from './StatusIcon.vue';

const props = defineProps<{ modelValue: string; title: string; options: Facet[]; kind?: 'status' | 'event' }>();
const emit = defineEmits<{ (event: 'update:modelValue', value: string): void }>();

const { t } = useI18n();
const find = ref('');
const labelOf = (v: string) => (props.kind ? t(`arc.${props.kind}.${v}`) : v);
const shown = computed(() => {
  const q = find.value.trim().toLowerCase();
  return props.options.filter((o) => labelOf(o.value).toLowerCase().includes(q));
});

function pick(value: string, close: () => void) {
  emit('update:modelValue', value);
  find.value = '';
  close();
}
</script>

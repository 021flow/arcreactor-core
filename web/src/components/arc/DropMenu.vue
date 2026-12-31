<!-- 단추를 누르면 열리는 목록. 화살표로 고르고 Esc 로 닫는다. 화면 가장자리를 넘지 않게 자리를 잡는다. -->
<template>
  <span ref="anchor" class="inline-flex">
    <slot name="button" :open="open" :toggle="toggle" />
  </span>
  <Teleport to="body">
    <div
      v-if="open"
      ref="panel"
      class="menu fixed z-50 flex max-h-[70vh] flex-col overflow-y-auto"
      :style="{ ...place, ...(width ? { width } : {}) }"
      @keydown="onKey"
    >
      <slot :close="close" />
    </div>
  </Teleport>
</template>

<script lang="ts" setup>
import { useEventListener } from '@vueuse/core';
import { nextTick, ref, useTemplateRef } from 'vue';

const props = withDefaults(defineProps<{ align?: 'left' | 'right'; width?: string }>(), { align: 'right' });

const open = ref(false);
const anchor = useTemplateRef('anchor');
const panel = useTemplateRef('panel');
const place = ref<Record<string, string>>({});

function locate() {
  const a = anchor.value?.getBoundingClientRect();
  const p = panel.value;
  if (!a || !p) {
    return;
  }
  const up = a.bottom + p.offsetHeight + 12 > window.innerHeight && a.top > p.offsetHeight + 12;
  const want = props.align === 'left' ? a.left : a.right - p.offsetWidth;
  place.value = {
    left: `${Math.max(8, Math.min(want, window.innerWidth - p.offsetWidth - 8))}px`,
    ...(up ? { bottom: `${window.innerHeight - a.top + 6}px` } : { top: `${a.bottom + 6}px` }),
  };
}

const items = () =>
  [...(panel.value?.querySelectorAll<HTMLElement>('.menu-item:not(:disabled), input') ?? [])].filter(
    (e) => e.offsetParent !== null,
  );

async function show() {
  open.value = true;
  await nextTick();
  locate();
  items()[0]?.focus();
}

function close(refocus = true) {
  if (open.value) {
    open.value = false;
    if (refocus) {
      anchor.value?.querySelector<HTMLElement>('button, a')?.focus();
    }
  }
}

function toggle() {
  if (open.value) {
    close();
  } else {
    void show();
  }
}

function onKey(e: KeyboardEvent) {
  const list = items();
  const at = list.indexOf(document.activeElement as HTMLElement);
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault();
    list[(at + (e.key === 'ArrowDown' ? 1 : -1) + list.length) % list.length]?.focus();
  } else if (e.key === 'Escape') {
    e.stopPropagation();
    close();
  } else if (e.key === 'Tab') {
    close(false);
  }
}

useEventListener(document, 'pointerdown', (e) => {
  const t = e.target as Node;
  if (!panel.value?.contains(t) && !anchor.value?.contains(t)) {
    close(false);
  }
});
useEventListener(window, 'resize', locate);
useEventListener(
  document,
  'scroll',
  (e) => {
    if (!panel.value?.contains(e.target as Node)) {
      locate();
    }
  },
  true,
);

defineExpose({ close });
</script>

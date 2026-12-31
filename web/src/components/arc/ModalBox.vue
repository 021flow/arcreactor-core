<!-- 브라우저의 <dialog> 를 써서 초점 가두기와 Esc 를 맡긴다 -->
<template>
  <dialog
    ref="box"
    class="modal menu m-auto w-full p-0!"
    :style="{ maxWidth: width }"
    @close="$emit('close')"
    @pointerdown="outside"
  >
    <slot />
  </dialog>
</template>

<script lang="ts" setup>
import { onMounted, useTemplateRef } from 'vue';

withDefaults(defineProps<{ width?: string }>(), { width: '32rem' });
defineEmits<{ (event: 'close'): void }>();

const box = useTemplateRef('box');
onMounted(() => box.value?.showModal());

function outside(e: PointerEvent) {
  if (e.target === box.value) {
    box.value?.close();
  }
}

defineExpose({ close: () => box.value?.close() });
</script>

<style scoped>
.modal {
  max-height: calc(100dvh - 2rem);
  color: var(--ink);
  overflow-y: auto;
}
.modal::backdrop {
  background: #04070bb8;
  backdrop-filter: blur(3px);
}
.modal[open] {
  animation: rise 0.16s ease-out;
}
@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(8px) scale(0.985);
  }
}
</style>

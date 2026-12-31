<!-- CI 단계가 쓴 마크다운이다. 관리자 화면에 그대로 넣으므로 스크립트·폼·스타일을 모두 걸러 낸다. -->
<template>
  <!-- eslint-disable-next-line vue/no-v-html -->
  <div class="markdown" v-html="html" />
</template>

<script lang="ts" setup>
import DOMPurify from 'dompurify';
import { marked } from 'marked';
import { computed } from 'vue';

const props = defineProps<{ text: string }>();
const html = computed(() => {
  const clean = DOMPurify.sanitize(marked.parse(props.text, { async: false, gfm: true }), {
    USE_PROFILES: { html: true },
    FORBID_TAGS: ['style', 'form', 'input', 'button', 'select', 'textarea', 'iframe'],
    FORBID_ATTR: ['style', 'class', 'id', 'name'],
    RETURN_DOM_FRAGMENT: true,
  });
  clean.querySelectorAll('a').forEach((a) => {
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
  });
  const box = document.createElement('div');
  box.append(clean);
  return box.innerHTML;
});
</script>

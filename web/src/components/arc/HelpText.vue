<!-- 도움말의 한 줄. 마크다운을 그리고, {repo} 를 고른 저장소로 바꾼다. 안쪽 주소의 이동은 HelpView 가 처리한다. -->
<template>
  <!-- eslint-disable-next-line vue/no-v-html -->
  <span class="help-text" v-html="html" />
</template>

<script lang="ts" setup>
import DOMPurify from 'dompurify';
import { marked } from 'marked';
import { computed } from 'vue';

const props = defineProps<{ text: string; repo?: number }>();
const html = computed(() => {
  const clean = DOMPurify.sanitize(marked.parseInline(props.text, { async: false }), { RETURN_DOM_FRAGMENT: true });
  clean.querySelectorAll('a').forEach((a) => {
    const href = decodeURI(a.getAttribute('href') ?? '');
    if (/^https?:/.test(href)) {
      a.target = '_blank';
      a.rel = 'noopener noreferrer';
    } else if (href.includes('{repo}')) {
      a.setAttribute('href', props.repo === undefined ? '/repos/add' : href.replace('{repo}', String(props.repo)));
    }
  });
  const box = document.createElement('div');
  box.append(clean);
  return box.innerHTML;
});
</script>

<style scoped>
.help-text :deep(a) {
  color: color-mix(in srgb, var(--arc), var(--ink) 12%);
  text-decoration: underline;
  text-decoration-color: color-mix(in srgb, currentColor 40%, transparent);
  text-underline-offset: 3px;
}
.help-text :deep(a:hover) {
  text-decoration-color: currentColor;
}
.help-text :deep(strong) {
  font-weight: 600;
  color: var(--ink);
}
</style>

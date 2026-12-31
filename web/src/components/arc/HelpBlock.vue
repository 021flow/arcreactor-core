<template>
  <p v-if="'p' in block"><HelpText :text="block.p" :repo="repo" /></p>
  <ul v-else-if="'list' in block" class="list-disc space-y-1.5 pl-5">
    <li v-for="t in block.list" :key="t"><HelpText :text="t" :repo="repo" /></li>
  </ul>
  <ol v-else-if="'steps' in block" class="space-y-2.5">
    <li v-for="(t, i) in block.steps" :key="t" class="flex gap-3">
      <span class="num">{{ i + 1 }}</span><HelpText :text="t" :repo="repo" />
    </li>
  </ol>
  <figure v-else-if="'code' in block" class="relative">
    <figcaption v-if="block.name" class="text-ink-3 mb-1.5 font-mono text-xs">{{ block.name }}</figcaption>
    <pre class="code-box overflow-x-auto pr-12 font-mono text-[0.8rem] leading-relaxed whitespace-pre!">{{
      block.code
    }}</pre>
    <CopyButton class="absolute right-1.5" :class="block.name ? 'top-7' : 'top-1.5'" :text="block.code" />
  </figure>
  <div v-else-if="'table' in block" class="border-line overflow-x-auto rounded-lg border">
    <table class="data">
      <thead>
        <tr>
          <th v-for="h in block.table.head" :key="h">{{ h }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in block.table.rows" :key="r[0]">
          <td v-for="(c, i) in r" :key="i" :class="i === 0 ? 'min-w-28 font-medium' : 'text-ink-2'">
            <HelpText :text="c" :repo="repo" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
  <p v-else-if="'tip' in block" class="tip">
    <ArcIcon name="notice" class="text-arc mt-0.5" /><HelpText :text="block.tip" :repo="repo" />
  </p>
  <dl v-else-if="'status' in block" class="grid gap-x-8 gap-y-2.5 sm:grid-cols-2">
    <div v-for="[status, text] in block.status" :key="status" class="flex items-start gap-2.5">
      <StatusIcon :status="status" :size="17" class="mt-1" />
      <dt class="text-ink w-18 shrink-0 font-medium">{{ $t(`arc.status.${status}`) }}</dt>
      <dd>{{ text }}</dd>
    </div>
  </dl>
  <dl v-else-if="'keys' in block" class="space-y-2.5">
    <div v-for="[keys, text] in block.keys" :key="text" class="flex items-baseline gap-4">
      <dt class="flex w-24 shrink-0 justify-end gap-1">
        <kbd v-for="k in keys" :key="k">{{ k }}</kbd>
      </dt>
      <dd>{{ text }}</dd>
    </div>
  </dl>
  <div v-else-if="'faq' in block" class="divide-line -my-2 divide-y">
    <details v-for="f in block.faq" :key="f.q" class="group py-3" :open="expand">
      <summary class="text-ink flex cursor-pointer list-none items-start gap-2 font-medium">
        <ArcIcon name="right" :size="18" class="text-ink-3 mt-0.5 transition-transform group-open:rotate-90" />{{ f.q }}
      </summary>
      <p class="mt-2 pl-6.5"><HelpText :text="f.a" :repo="repo" /></p>
    </details>
  </div>
</template>

<script lang="ts" setup>
import type { Block } from '~/help/types';

import ArcIcon from './ArcIcon.vue';
import CopyButton from './CopyButton.vue';
import HelpText from './HelpText.vue';
import StatusIcon from './StatusIcon.vue';

defineProps<{ block: Block; repo?: number; expand?: boolean }>();
</script>

<style scoped>
.num {
  display: grid;
  place-items: center;
  flex: none;
  width: 1.5rem;
  height: 1.5rem;
  margin-top: 0.1rem;
  border-radius: 50%;
  background: color-mix(in srgb, var(--arc) 16%, transparent);
  color: var(--ink);
  font-size: 0.8rem;
  font-weight: 600;
}
.tip {
  display: flex;
  gap: 0.6rem;
  padding: 0.75rem 1rem;
  border-radius: 10px;
  background: color-mix(in srgb, var(--arc) 9%, transparent);
}
kbd {
  min-width: 1.6rem;
  padding: 0.1rem 0.45rem;
  border: 1px solid var(--line-2);
  border-bottom-width: 2px;
  border-radius: 6px;
  background: var(--panel-2);
  color: var(--ink);
  font-family: var(--font-sans);
  font-size: 0.78rem;
  text-align: center;
}
summary::-webkit-details-marker {
  display: none;
}
</style>

<template>
  <div class="p-5">
    <h2 class="text-base font-semibold">{{ $t('arc.new.title') }}</h2>
    <p class="text-ink-2 mt-1 text-sm text-pretty">
      {{ $t('arc.new.text') }}
      <router-link class="link" :to="{ name: 'help', hash: '#write' }">{{ $t('arc.new.help') }}</router-link>
    </p>
    <div class="mt-4 grid gap-4 lg:grid-cols-2">
      <article v-for="s in STARTERS" :key="s.key" class="border-line flex flex-col rounded-xl border p-4">
        <h3 class="font-medium">{{ $t(`arc.new.${s.key}`) }}</h3>
        <p class="text-ink-3 mt-0.5 text-sm">{{ $t(`arc.new.${s.key}_text`) }}</p>
        <pre class="code-box mt-3 max-h-44 flex-1 overflow-auto font-mono text-xs whitespace-pre!">{{ s.body }}</pre>
        <div class="mt-3 flex gap-2">
          <a class="btn" :href="createUrl(repo, s)" target="_blank" rel="noopener noreferrer"
            ><ArcIcon name="external" :size="16" />{{ $t('arc.new.use') }}</a
          >
          <CopyButton :text="s.body" />
        </div>
      </article>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { requiredInject } from '~/compositions/useInjectProvide';
import { createUrl, STARTERS } from '~/lib/starters';

import ArcIcon from './ArcIcon.vue';
import CopyButton from './CopyButton.vue';

const repo = requiredInject('repo');
</script>

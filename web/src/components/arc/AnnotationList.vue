<template>
  <section class="panel min-w-0">
    <div class="panel-head">
      <ArcIcon name="error" class="text-ink-3" />
      <h2 class="font-semibold">{{ $t('arc.run.annotations') }}</h2>
      <p class="text-ink-3 text-sm">{{ counts }}</p>
    </div>
    <ul>
      <li v-for="(a, i) in shown" :key="i" class="border-line flex gap-3 border-t px-5 py-3 text-sm first:border-0">
        <ArcIcon
          :name="a.level"
          :class="{ error: 'text-bad', warning: 'text-warn', notice: 'text-run' }[a.level]"
          class="mt-px"
        />
        <div class="min-w-0 flex-1">
          <p v-if="a.title" class="font-medium">{{ a.title }}</p>
          <p class="break-words whitespace-pre-wrap">{{ a.message }}</p>
          <p class="text-ink-3 mt-1 flex flex-wrap gap-x-3 gap-y-0.5 text-xs">
            <!-- eslint-disable @intlify/vue-i18n/no-raw-text -->
            <a
              v-if="a.path && repo.forge_url"
              class="link font-mono"
              :href="fileUrl(a)"
              target="_blank"
              rel="noopener noreferrer"
              >{{ a.path }}<template v-if="a.line">:{{ a.line }}</template></a
            >
            <router-link
              class="hover:text-ink hover:underline"
              :to="{ name: 'repo-pipeline', params: { stepId: a.step_pid }, hash: a.log_line ? `#L${a.log_line}` : '' }"
            >
              {{ a.workflow }} / {{ a.step
              }}<template v-if="a.log_line"> · {{ $t('arc.run.to_log', { n: a.log_line }) }}</template>
            </router-link>
            <!-- eslint-enable @intlify/vue-i18n/no-raw-text -->
          </p>
        </div>
      </li>
    </ul>
    <button
      v-if="list.length > shown.length"
      type="button"
      class="text-ink-2 hover:text-ink border-line w-full cursor-pointer border-t py-2.5 text-sm"
      @click="all = true"
    >
      {{ $t('arc.run.show_all', { n: list.length }) }}
    </button>
  </section>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import { requiredInject } from '~/compositions/useInjectProvide';
import type { Annotation } from '~/lib/arc';

import ArcIcon from './ArcIcon.vue';

const props = defineProps<{ list: Annotation[]; commit: string }>();
const { t } = useI18n();
const repo = requiredInject('repo');
const all = ref(false);
const shown = computed(() => (all.value ? props.list : props.list.slice(0, 8)));

const counts = computed(() =>
  (['error', 'warning', 'notice'] as const)
    .map((l) => [l, props.list.filter((a) => a.level === l).length] as const)
    .filter(([, n]) => n > 0)
    .map(([l, n]) => t(`arc.run.level_${l}`, { n }))
    .join(', '),
);

const fileUrl = (a: Annotation) =>
  `${repo.value.forge_url}/blob/${props.commit}/${a.path!.split('/').map(encodeURIComponent).join('/')}${a.line ? `#L${a.line}` : ''}`;
</script>

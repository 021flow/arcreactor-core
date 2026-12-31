<template>
  <ModalBox ref="modal" width="44rem" @close="$emit('close')">
    <header class="panel-head">
      <ArcIcon name="artifact" class="text-ink-3" />
      <h2 class="min-w-0 flex-1 truncate text-base font-semibold">{{ artifact.name }}</h2>
      <a
        v-if="index"
        class="btn btn-primary"
        :href="data!.base + encode(index)"
        target="_blank"
        rel="noopener noreferrer"
        ><ArcIcon name="external" :size="16" />{{ $t('arc.artifact.open') }}</a
      >
      <a class="btn" :href="arc.artifactUrl(repo.id, artifact.id)"
        ><ArcIcon name="download" :size="16" />{{ $t('arc.artifact.download') }}</a
      >
      <button type="button" class="btn btn-ghost btn-icon" :aria-label="$t('arc.common.close')" @click="modal?.close()">
        <ArcIcon name="close" />
      </button>
    </header>
    <LoadError v-if="error" :message="error" @retry="load" />
    <div v-else-if="!data" class="flex flex-col gap-3 p-5"><div v-for="i in 4" :key="i" class="skeleton h-4" /></div>
    <ul v-else class="max-h-[60vh] overflow-y-auto py-2 text-sm">
      <li v-for="f in data.files" :key="f.name">
        <a
          class="hover:bg-hover flex items-center gap-2.5 px-5 py-1.5"
          :href="data.base + encode(f.name)"
          target="_blank"
          rel="noopener noreferrer"
        >
          <ArcIcon name="file" :size="16" class="text-ink-3" />
          <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ f.name }}</span>
          <span class="tnum text-ink-3 text-xs">{{ bytes(f.size) }}</span>
        </a>
      </li>
    </ul>
  </ModalBox>
</template>

<script lang="ts" setup>
import { computed, useTemplateRef } from 'vue';

import { useArc } from '~/compositions/useArc';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import type { Artifact } from '~/lib/arc';
import { bytes } from '~/lib/format';

import ArcIcon from './ArcIcon.vue';
import LoadError from './LoadError.vue';
import ModalBox from './ModalBox.vue';

const props = defineProps<{ artifact: Artifact }>();
defineEmits<{ (event: 'close'): void }>();
const arc = useArc();
const repo = requiredInject('repo');
const modal = useTemplateRef('modal');
const { data, error, load } = useLoad(async () => arc.artifactFiles(repo.value.id, props.artifact.id));
void load();

const encode = (name: string) => name.split('/').map(encodeURIComponent).join('/');
// 보고서처럼 index.html 이 있으면 바로 열 수 있게 한다
const index = computed(
  () =>
    data.value?.files
      .map((f) => f.name)
      .filter((n) => /(?:^|\/)index\.html$/.test(n))
      .sort((a, b) => a.length - b.length)[0],
);
</script>

<template>
  <table class="data">
    <thead>
      <tr>
        <th>{{ $t('arc.artifact.name') }}</th>
        <th v-if="showRun">{{ $t('arc.artifact.run') }}</th>
        <th class="max-md:hidden">{{ $t('arc.artifact.from') }}</th>
        <th class="num">{{ $t('arc.artifact.size') }}</th>
        <th class="max-sm:hidden">{{ $t('arc.artifact.expires_head') }}</th>
        <th>
          <span class="sr-only">{{ $t('arc.nav.menu') }}</span>
        </th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="a in list" :key="a.id">
        <td class="max-w-72">
          <button type="button" class="link block max-w-full cursor-pointer truncate font-medium" @click="opened = a">
            {{ a.name }}
          </button>
          <span class="text-ink-3 text-xs">{{ $t('arc.artifact.files', { n: a.files }) }}</span>
        </td>
        <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
        <td v-if="showRun">
          <router-link class="link tnum" :to="{ name: 'repo-pipeline', params: { pipelineId: a.number } }"
            >#{{ a.number }}</router-link
          >
        </td>
        <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
        <td class="text-ink-2 max-md:hidden">{{ a.workflow }} / {{ a.step }}</td>
        <td class="num whitespace-nowrap">{{ bytes(a.size) }}</td>
        <td class="text-ink-3 whitespace-nowrap max-sm:hidden"><RelTime :at="a.expires" /></td>
        <td class="w-0">
          <div class="flex justify-end">
            <button
              type="button"
              class="btn btn-ghost btn-icon"
              :title="$t('arc.artifact.browse')"
              :aria-label="$t('arc.artifact.browse')"
              @click="opened = a"
            >
              <ArcIcon name="folder" />
            </button>
            <a
              class="btn btn-ghost btn-icon"
              :href="arc.artifactUrl(repo.id, a.id)"
              :title="$t('arc.artifact.download')"
              :aria-label="$t('arc.artifact.download')"
              ><ArcIcon name="download"
            /></a>
            <button
              v-if="permissions.push"
              type="button"
              class="btn btn-ghost btn-icon"
              :title="$t('arc.artifact.delete')"
              :aria-label="$t('arc.artifact.delete')"
              @click="remove(a)"
            >
              <ArcIcon name="trash" />
            </button>
          </div>
        </td>
      </tr>
    </tbody>
  </table>
  <ArtifactFiles v-if="opened" :artifact="opened" @close="opened = undefined" />
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';

import { useArc } from '~/compositions/useArc';
import { confirmAction } from '~/compositions/useConfirm';
import { requiredInject } from '~/compositions/useInjectProvide';
import type { Artifact } from '~/lib/arc';
import { bytes } from '~/lib/format';

import ArcIcon from './ArcIcon.vue';
import ArtifactFiles from './ArtifactFiles.vue';
import RelTime from './RelTime.vue';

defineProps<{ list: Artifact[]; showRun?: boolean }>();
const emit = defineEmits<{ (event: 'changed'): void }>();

const { t } = useI18n();
const arc = useArc();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const opened = ref<Artifact>();

async function remove(a: Artifact) {
  if (
    await confirmAction({
      title: t('arc.artifact.delete_ask', { name: a.name }),
      text: t('arc.artifact.delete_text'),
      action: t('arc.artifact.delete'),
      danger: true,
    })
  ) {
    await arc.deleteArtifact(repo.value.id, a.id);
    emit('changed');
  }
}
</script>

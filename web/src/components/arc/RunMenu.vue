<template>
  <DropMenu width="17rem">
    <template #button="{ open, toggle }">
      <slot :open="open" :toggle="toggle">
        <button
          type="button"
          class="btn btn-ghost btn-icon"
          :title="$t('arc.runs.menu')"
          :aria-label="$t('arc.runs.menu')"
          :aria-expanded="open"
          @click="toggle"
        >
          <ArcIcon name="more" />
        </button>
      </slot>
    </template>
    <template #default="{ close }">
      <button v-if="isActive(run.status)" type="button" class="menu-item" @click="(close(), actions.cancel())">
        <ArcIcon name="stop" />{{ $t('arc.run.cancel') }}
      </button>
      <template v-if="canRerun(run.status)">
        <button v-if="hasFailed" type="button" class="menu-item" @click="(close(), actions.rerun({ failed: true }))">
          <ArcIcon name="refresh" />{{ $t('arc.run.rerun_failed') }}
        </button>
        <button type="button" class="menu-item" @click="(close(), actions.rerun())">
          <ArcIcon name="refresh" />{{ $t('arc.run.rerun_all') }}
        </button>
      </template>
      <router-link
        class="menu-item"
        :to="{ name: 'repo-pipeline-config', params: { repoId, pipelineId: run.number } }"
        @click="close()"
      >
        <ArcIcon name="code" />{{ $t('arc.run.file') }}
      </router-link>
      <a class="menu-item" :href="arc.logsUrl(repoId, run.number)" @click="close()"
        ><ArcIcon name="download" />{{ $t('arc.run.logs') }}</a
      >
      <button
        v-if="!isActive(run.status)"
        type="button"
        class="menu-item text-bad!"
        @click="(close(), actions.remove())"
      >
        <ArcIcon name="trash" />{{ $t('arc.run.delete') }}
      </button>
    </template>
  </DropMenu>
</template>

<script lang="ts" setup>
import { computed } from 'vue';

import { useArc } from '~/compositions/useArc';
import { useRunActions } from '~/compositions/useRunActions';
import type { Pipeline } from '~/lib/api/types';
import type { Run } from '~/lib/arc';
import { canRerun, isActive } from '~/lib/status';

import ArcIcon from './ArcIcon.vue';
import DropMenu from './DropMenu.vue';

const props = defineProps<{ run: Run | Pipeline; repoId: number }>();
const emit = defineEmits<{ (event: 'changed'): void; (event: 'removed'): void }>();

const arc = useArc();
const actions = useRunActions(
  () => props.repoId,
  () => props.run,
  (what) => (what === 'removed' ? (emit('changed'), emit('removed')) : emit('changed')),
);
// 전부 실패했으면 "모두 다시"와 같으므로 따로 보여 주지 않는다
const hasFailed = computed(() => {
  const all = props.run.workflows ?? [];
  const bad = all.filter((w) => w.state !== 'success');
  return bad.length > 0 && bad.length < all.length;
});
</script>

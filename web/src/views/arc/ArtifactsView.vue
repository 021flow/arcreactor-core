<template>
  <PageHead
    :title="$t('arc.side.artifacts')"
    :text="data?.total ? $t('arc.artifact.total', { n: data.total, size: bytes(data.used) }) : undefined"
  />
  <section class="panel overflow-x-auto">
    <LoadError v-if="error && !data" :message="error" @retry="load" />
    <div v-else-if="!data" class="skeleton h-40" />
    <EmptyState
      v-else-if="data.total === 0"
      icon="artifact"
      :title="$t('arc.artifact.none')"
      :text="$t('arc.artifact.none_text')"
      code="arc artifact upload dist ./dist"
    />
    <ArtifactTable v-else :list="data.artifacts" show-run @changed="load" />
    <PagerBar v-if="data" v-model:page="page" :per-page="30" :total="data.total" />
  </section>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import ArtifactTable from '~/components/arc/ArtifactTable.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import PagerBar from '~/components/arc/PagerBar.vue';
import { useArc } from '~/compositions/useArc';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import { bytes } from '~/lib/format';

const { t } = useI18n();
const arc = useArc();
const repo = requiredInject('repo');
const page = ref(1);
const { data, error, load } = useLoad(async () => arc.artifacts(repo.value.id, page.value), {
  repo: () => repo.value.id,
});
watch([page, () => repo.value.id], load, { immediate: true });
useWPTitle(computed(() => [t('arc.side.artifacts'), repo.value.full_name]));
</script>

<template>
  <PageHead
    :title="$t('arc.side.caches')"
    :text="data?.caches.length ? $t('arc.cache.usage', { used: bytes(data.used) }) : undefined"
  />
  <section class="panel overflow-x-auto">
    <LoadError v-if="error && !data" :message="error" @retry="load" />
    <div v-else-if="!data" class="skeleton h-40" />
    <EmptyState
      v-else-if="data.caches.length === 0"
      icon="cache"
      :title="$t('arc.cache.none')"
      :text="$t('arc.cache.none_text')"
      :code="'arc cache run --key &quot;npm-$(arc hash package-lock.json)&quot; --restore-key npm- --path ~/.npm -- npm ci'"
    />
    <template v-else>
      <table class="data">
        <thead>
          <tr>
            <th>{{ $t('arc.cache.key') }}</th>
            <th>{{ $t('arc.cache.scope') }}</th>
            <th class="num">{{ $t('arc.cache.size') }}</th>
            <th class="num max-md:hidden">{{ $t('arc.cache.hits') }}</th>
            <th class="max-sm:hidden">{{ $t('arc.cache.used') }}</th>
            <th>
              <span class="sr-only">{{ $t('arc.artifact.delete') }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in data.caches" :key="c.id">
            <td class="max-w-96 truncate font-mono text-xs" :title="c.key">{{ c.key }}</td>
            <td>
              <span class="chip">{{ c.scope.replace(/^heads\//, '').replace(/^pr-/, '#') }}</span>
            </td>
            <td class="num whitespace-nowrap">{{ bytes(c.size) }}</td>
            <td class="num max-md:hidden">{{ c.hits }}</td>
            <td class="text-ink-3 whitespace-nowrap max-sm:hidden"><RelTime :at="c.last_used" /></td>
            <td class="w-0">
              <button
                v-if="permissions.push"
                type="button"
                class="btn btn-ghost btn-icon"
                :title="$t('arc.artifact.delete')"
                :aria-label="$t('arc.artifact.delete')"
                @click="remove(c.id)"
              >
                <ArcIcon name="trash" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <p class="text-ink-3 border-line border-t px-4 py-3 text-xs">{{ $t('arc.cache.policy') }}</p>
    </template>
  </section>
</template>

<script lang="ts" setup>
import { computed, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import RelTime from '~/components/arc/RelTime.vue';
import { useArc } from '~/compositions/useArc';
import { confirmAction } from '~/compositions/useConfirm';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import { bytes } from '~/lib/format';

const { t } = useI18n();
const arc = useArc();
const repo = requiredInject('repo');
const permissions = requiredInject('repo-permissions');
const { data, error, load } = useLoad(async () => arc.caches(repo.value.id), { repo: () => repo.value.id });
watch(() => repo.value.id, load, { immediate: true });

async function remove(id: number) {
  if (
    await confirmAction({
      title: t('arc.cache.delete_ask'),
      text: t('arc.cache.delete_text'),
      action: t('arc.artifact.delete'),
      danger: true,
    })
  ) {
    await arc.deleteCache(repo.value.id, id);
    await load();
  }
}
useWPTitle(computed(() => [t('arc.side.caches'), repo.value.full_name]));
</script>

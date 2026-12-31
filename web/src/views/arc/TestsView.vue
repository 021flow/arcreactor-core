<template>
  <PageHead :title="$t('arc.tests.title')">
    <select v-model="days" class="field w-auto!" :aria-label="$t('arc.tests.title')">
      <option v-for="d in [7, 30, 60]" :key="d" :value="d">{{ $t('arc.insights.days', { n: d }) }}</option>
    </select>
  </PageHead>
  <section v-if="error && !data" class="panel"><LoadError :message="error" @retry="load" /></section>
  <div v-else-if="!data" class="skeleton h-72 rounded-xl!" />
  <section v-else-if="data.runs.length === 0" class="panel">
    <EmptyState
      icon="tests"
      :title="$t('arc.tests.none')"
      :text="$t('arc.tests.none_text')"
      :code="'steps:\n  - name: test\n    image: node:22\n    commands:\n      - npx vitest --reporter=junit --outputFile=junit.xml\n      - arc test junit.xml'"
    />
  </section>
  <div v-else class="flex flex-col gap-5">
    <section class="panel overflow-x-auto">
      <div class="panel-head">
        <h2 class="font-semibold">{{ $t('arc.tests.failing') }}</h2>
      </div>
      <p v-if="data.failing.length === 0" class="text-ink-2 flex items-center gap-2.5 p-5 text-sm">
        <StatusIcon status="success" />{{ $t('arc.tests.failing_none') }}
      </p>
      <table v-else class="data">
        <thead>
          <tr>
            <th>{{ $t('arc.tests.test') }}</th>
            <th class="num">{{ $t('arc.status.failure') }}</th>
            <th class="num">{{ $t('arc.tests.last_failed') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="f in data.failing" :key="f.suite + f.name">
            <td>
              <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
              <span class="text-ink-3">{{ f.suite }} › </span><span class="font-medium">{{ f.name }}</span>
              <span
                v-if="f.flips > 1"
                class="bg-warn/15 text-warn ml-2 rounded px-1.5 py-0.5 text-xs"
                :title="$t('arc.tests.flaky_text', { n: f.flips })"
                >{{ $t('arc.tests.flaky') }}</span
              >
            </td>
            <td class="num whitespace-nowrap">{{ $t('arc.tests.fail_rate', { runs: f.runs, failed: f.failed }) }}</td>
            <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
            <td class="num">
              <router-link class="link" :to="{ name: 'repo-pipeline', params: { pipelineId: f.last_failed_number } }"
                >#{{ f.last_failed_number }}</router-link
              >
            </td>
          </tr>
        </tbody>
      </table>
    </section>
    <div class="grid items-start gap-5 xl:grid-cols-2">
      <section class="panel overflow-x-auto">
        <div class="panel-head">
          <h2 class="font-semibold">{{ $t('arc.tests.results') }}</h2>
        </div>
        <table class="data">
          <tbody>
            <tr v-for="r in data.runs.slice(0, 25)" :key="r.id">
              <td class="w-0 pr-0!"><StatusIcon :status="r.failed ? 'failure' : 'success'" /></td>
              <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
              <td>
                <router-link class="link" :to="{ name: 'repo-pipeline', params: { pipelineId: r.number } }"
                  >#{{ r.number }}</router-link
                >
                <span class="text-ink-3">{{ r.name }}</span>
              </td>
              <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
              <td class="num">{{ r.total - r.failed - r.skipped }} / {{ r.total }}</td>
              <td class="num text-ink-3">{{ milliseconds(r.duration_ms) }}</td>
              <td class="num text-ink-3 whitespace-nowrap max-sm:hidden"><RelTime :at="r.created" /></td>
            </tr>
          </tbody>
        </table>
      </section>
      <section class="panel overflow-x-auto">
        <div class="panel-head">
          <h2 class="font-semibold">{{ $t('arc.tests.slowest') }}</h2>
        </div>
        <table class="data">
          <tbody>
            <tr v-for="s in data.slowest" :key="s.suite + s.name">
              <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
              <td class="max-w-80 truncate" :title="s.name">
                <span class="text-ink-3">{{ s.suite }} › </span>{{ s.name }}
              </td>
              <td class="num">{{ milliseconds(s.avg_ms) }}</td>
            </tr>
          </tbody>
        </table>
      </section>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import EmptyState from '~/components/arc/EmptyState.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import RelTime from '~/components/arc/RelTime.vue';
import StatusIcon from '~/components/arc/StatusIcon.vue';
import { useArc } from '~/compositions/useArc';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import { milliseconds } from '~/lib/format';

const { t } = useI18n();
const arc = useArc();
const repo = requiredInject('repo');
const days = ref(30);
const { data, error, load } = useLoad(async () => arc.tests(repo.value.id, days.value), { repo: () => repo.value.id });
watch([days, () => repo.value.id], load, { immediate: true });
useWPTitle(computed(() => [t('arc.tests.title'), repo.value.full_name]));
</script>

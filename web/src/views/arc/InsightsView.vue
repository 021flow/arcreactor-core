<template>
  <PageHead :title="$t('arc.insights.title')">
    <select v-model="days" class="field w-auto!" :aria-label="$t('arc.insights.title')">
      <option v-for="d in [7, 30, 90]" :key="d" :value="d">{{ $t('arc.insights.days', { n: d }) }}</option>
    </select>
  </PageHead>
  <section v-if="error && !data" class="panel"><LoadError :message="error" @retry="load" /></section>
  <div v-else-if="!data" class="skeleton h-96 rounded-xl!" />
  <section v-else-if="data.runs === 0" class="panel">
    <EmptyState icon="insights" :title="$t('arc.insights.none')" />
  </section>
  <div v-else class="flex flex-col gap-5">
    <dl class="panel grid grid-cols-2 gap-x-6 gap-y-5 p-5 lg:grid-cols-4">
      <div v-for="k in tiles" :key="k.name">
        <dt class="text-ink-3 text-xs">{{ k.name }}</dt>
        <dd class="mt-1 text-2xl font-semibold">{{ k.value }}</dd>
        <dd class="text-ink-3 mt-0.5 text-xs">{{ k.note }}</dd>
      </div>
    </dl>
    <div class="grid gap-5 xl:grid-cols-2">
      <div class="panel p-5">
        <DayBars
          :title="$t('arc.insights.per_day')"
          :days="data.days"
          :series="results"
          :format="String"
          :steps="[1, 2, 5, 10, 20, 50, 100, 200, 500]"
        />
      </div>
      <div class="panel p-5">
        <DayBars
          :title="$t('arc.insights.duration_day')"
          :days="data.days"
          :series="median"
          :format="(v) => (v ? duration(v) : '0')"
          :steps="[10, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200]"
        />
      </div>
    </div>
    <section class="panel overflow-x-auto">
      <div class="panel-head">
        <h2 class="font-semibold">{{ $t('arc.insights.workflows') }}</h2>
      </div>
      <table class="data">
        <thead>
          <tr>
            <th>{{ $t('arc.dispatch.workflow') }}</th>
            <th class="num">{{ $t('arc.insights.runs') }}</th>
            <th class="num">{{ $t('arc.insights.rate') }}</th>
            <th class="num">{{ $t('arc.insights.typical') }}</th>
            <th class="num">{{ $t('arc.insights.slow') }}</th>
            <th class="num">{{ $t('arc.insights.recovery') }}</th>
            <th class="num">{{ $t('arc.insights.busy') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="w in data.workflows" :key="w.name">
            <td class="font-medium">
              <router-link class="link" :to="{ name: 'repo', query: { workflow: w.name } }">{{ w.name }}</router-link>
            </td>
            <td class="num">{{ w.runs }}</td>
            <td class="num">{{ w.success + w.failure ? percent(w.rate) : '–' }}</td>
            <td class="num">{{ w.p50 ? duration(w.p50) : '–' }}</td>
            <td class="num">{{ w.p95 ? duration(w.p95) : '–' }}</td>
            <td class="num">{{ w.recovery ? duration(w.recovery) : '–' }}</td>
            <td class="num">{{ w.total ? duration(w.total) : '–' }}</td>
          </tr>
        </tbody>
      </table>
    </section>
    <section class="panel overflow-x-auto">
      <div class="panel-head">
        <h2 class="font-semibold">{{ $t('arc.insights.steps') }}</h2>
      </div>
      <table class="data">
        <thead>
          <tr>
            <th>{{ $t('arc.insights.step') }}</th>
            <th class="w-2/5">{{ $t('arc.insights.share') }}</th>
            <th class="num">{{ $t('arc.insights.typical') }}</th>
            <th class="num">{{ $t('arc.insights.slow') }}</th>
            <th class="num">{{ $t('arc.insights.fails') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in data.steps.slice(0, all ? undefined : 10)" :key="`${s.workflow}/${s.name}`">
            <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
            <td class="max-w-64 truncate">
              <span class="text-ink-3">{{ s.workflow }} / </span>{{ s.name }}
            </td>
            <td>
              <div class="flex items-center gap-3">
                <span
                  class="block h-2.5 rounded-r-sm"
                  :style="{
                    width: `${(s.share / data.steps[0].share) * 78}%`,
                    minWidth: '2px',
                    background: 'var(--chart-1)',
                  }"
                />
                <span class="tnum text-ink-2 text-xs">{{ percent(s.share) }}</span>
              </div>
            </td>
            <td class="num">{{ duration(s.p50) }}</td>
            <td class="num">{{ duration(s.p95) }}</td>
            <td class="num">{{ $t('arc.tests.fail_rate', { runs: s.runs, failed: s.failure }) }}</td>
          </tr>
        </tbody>
      </table>
      <button
        v-if="data.steps.length > 10 && !all"
        type="button"
        class="text-ink-2 hover:text-ink border-line w-full cursor-pointer border-t py-2.5 text-sm"
        @click="all = true"
      >
        {{ $t('arc.run.show_all', { n: data.steps.length }) }}
      </button>
    </section>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import DayBars from '~/components/arc/DayBars.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import { useArc } from '~/compositions/useArc';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import { duration, percent } from '~/lib/format';

const { t } = useI18n();
const arc = useArc();
const repo = requiredInject('repo');
const days = ref(30);
const all = ref(false);
const { data, error, load } = useLoad(async () => arc.insights(repo.value.id, days.value), {
  repo: () => repo.value.id,
});
watch([days, () => repo.value.id], load, { immediate: true });

const results = computed(() => [
  { key: 'success' as const, name: t('arc.status.success'), color: 'var(--chart-ok)' },
  { key: 'failure' as const, name: t('arc.status.failure'), color: 'var(--chart-bad)' },
  { key: 'canceled' as const, name: t('arc.insights.canceled'), color: 'var(--chart-idle)' },
]);
const median = computed(() => [{ key: 'median' as const, name: t('arc.insights.median'), color: 'var(--chart-1)' }]);
const tiles = computed(() => {
  const d = data.value!;
  return [
    { name: t('arc.insights.rate'), value: percent(d.rate), note: t('arc.insights.of_runs', { n: d.runs }) },
    {
      name: t('arc.insights.median'),
      value: duration(d.median),
      note: t('arc.insights.p95', { time: duration(d.p95) }),
    },
    {
      name: t('arc.insights.queue'),
      value: duration(d.queue_median),
      note: t('arc.insights.p95', { time: duration(d.queue_p95) }),
    },
    { name: t('arc.insights.busy'), value: duration(d.busy), note: t('arc.insights.days', { n: days.value }) },
  ];
});
useWPTitle(computed(() => [t('arc.insights.title'), repo.value.full_name]));
</script>

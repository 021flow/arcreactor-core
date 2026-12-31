<template>
  <section class="panel min-w-0">
    <div class="panel-head flex-wrap">
      <ArcIcon name="tests" class="text-ink-3" />
      <h2 class="font-semibold">{{ $t('arc.run.tests') }}</h2>
      <p class="tnum text-sm">
        <span class="text-ok">{{ $t('arc.tests.passed', { n: sum.total - sum.failed - sum.skipped }) }}</span>
        <span v-if="sum.failed" class="text-bad ml-3">{{ $t('arc.tests.failed', { n: sum.failed }) }}</span>
        <span v-if="sum.skipped" class="text-ink-3 ml-3">{{ $t('arc.tests.skipped', { n: sum.skipped }) }}</span>
      </p>
      <router-link class="link ml-auto text-sm" :to="{ name: 'repo-tests' }">{{ $t('arc.tests.results') }}</router-link>
    </div>
    <div class="box-content flex h-1.5 gap-0.5 px-5 pt-4 pb-1" aria-hidden="true">
      <span
        v-for="p in parts"
        :key="p.tone"
        class="rounded-full"
        :style="{ flex: p.n, background: `var(--${p.tone})` }"
      />
    </div>
    <details
      v-for="c in failures"
      :key="c.key"
      class="border-line border-t px-5 py-2.5 text-sm"
      :open="failures.length <= 3"
    >
      <summary class="flex cursor-pointer items-center gap-2.5">
        <StatusIcon status="failure" />
        <span class="min-w-0 flex-1 truncate"
          ><span class="text-ink-3">{{ c.suite }} › </span>{{ c.name }}</span
        >
        <router-link
          class="text-ink-3 hover:text-ink shrink-0 text-xs hover:underline"
          :to="{ name: 'repo-pipeline', params: { stepId: c.step } }"
          >{{ c.run }}</router-link
        >
        <span class="tnum text-ink-3 shrink-0 text-xs">{{ milliseconds(c.duration_ms) }}</span>
      </summary>
      <pre v-if="c.message" class="code-box mt-2 max-h-72 overflow-auto font-mono text-xs">{{ c.message }}</pre>
    </details>
    <details class="border-line border-t px-5 py-2.5 text-sm">
      <summary class="text-ink-2 cursor-pointer">{{ $t('arc.tests.slow_in_run') }}</summary>
      <ul class="mt-2">
        <li v-for="c in passed.slice(0, 30)" :key="c.key" class="flex items-center gap-2.5 py-1">
          <StatusIcon status="success" :size="14" /><span class="min-w-0 flex-1 truncate"
            ><span class="text-ink-3">{{ c.suite }} › </span>{{ c.name }}</span
          >
          <span class="tnum text-ink-3 text-xs">{{ milliseconds(c.duration_ms) }}</span>
        </li>
      </ul>
    </details>
  </section>
</template>

<script lang="ts" setup>
import { computed } from 'vue';

import type { TestRun } from '~/lib/arc';
import { milliseconds } from '~/lib/format';

import ArcIcon from './ArcIcon.vue';
import StatusIcon from './StatusIcon.vue';

const props = defineProps<{ runs: TestRun[] }>();

const sum = computed(() =>
  props.runs.reduce(
    (a, r) => ({ total: a.total + r.total, failed: a.failed + r.failed, skipped: a.skipped + r.skipped }),
    { total: 0, failed: 0, skipped: 0 },
  ),
);
const parts = computed(() =>
  [
    { tone: 'ok', n: sum.value.total - sum.value.failed - sum.value.skipped },
    { tone: 'bad', n: sum.value.failed },
    { tone: 'idle', n: sum.value.skipped },
  ].filter((p) => p.n > 0),
);
const cases = computed(() =>
  props.runs.flatMap((r) =>
    (r.cases ?? []).map((c, i) => ({ ...c, key: `${r.id}/${i}`, run: r.name, step: r.step_pid })),
  ),
);
const failures = computed(() => cases.value.filter((c) => c.status === 'failed'));
const passed = computed(() =>
  cases.value.filter((c) => c.status === 'passed').sort((a, b) => b.duration_ms - a.duration_ms),
);
</script>

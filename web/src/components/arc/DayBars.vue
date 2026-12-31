<!-- 날짜별 막대. series 가 여럿이면 쌓는다. 값은 말풍선과 표로도 볼 수 있다. -->
<template>
  <figure ref="box" class="relative" @pointerleave="at = undefined">
    <figcaption class="mb-3 flex flex-wrap items-baseline gap-x-5 gap-y-1">
      <span class="font-semibold">{{ title }}</span>
      <span v-if="series.length > 1" class="text-ink-2 flex gap-4 text-xs">
        <span v-for="s in series" :key="s.key" class="flex items-center gap-1.5"
          ><i class="size-2.5 rounded-xs" :style="{ background: s.color }" />{{ s.name }}</span
        >
      </span>
      <button
        type="button"
        class="text-ink-3 hover:text-ink ml-auto cursor-pointer text-xs hover:underline"
        :aria-pressed="table"
        @click="table = !table"
      >
        {{ $t('arc.insights.table') }}
      </button>
    </figcaption>
    <div v-if="table" class="max-h-56 overflow-y-auto">
      <table class="data">
        <thead>
          <tr>
            <th>{{ $t('arc.insights.date') }}</th>
            <th v-for="s in series" :key="s.key" class="num">{{ s.name }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="d in [...days].reverse()" :key="d.date">
            <td>{{ label(d.date) }}</td>
            <td v-for="s in series" :key="s.key" class="num">{{ format(d[s.key]) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <svg v-else :viewBox="`0 0 ${W} ${H}`" :height="H" class="w-full" role="img" :aria-label="title">
      <g v-for="k in ticks" :key="k">
        <line :x1="L" :x2="W" :y1="y(k)" :y2="y(k)" stroke="var(--line)" />
        <text :x="L - 8" :y="y(k) + 4" text-anchor="end" class="ax">{{ format(k) }}</text>
      </g>
      <g v-for="(d, i) in days" :key="d.date">
        <rect
          :x="L + i * slot"
          y="0"
          :width="slot"
          :height="base + 4"
          :fill="at === i ? 'var(--hover)' : 'transparent'"
          @pointerenter="at = i"
        />
        <path v-for="p in stack(d, i)" :key="p.key" :d="p.d" :fill="p.color" pointer-events="none" />
        <text v-if="i % every === 0" :x="L + (i + 0.5) * slot" :y="H - 4" text-anchor="middle" class="ax">
          {{ short(d.date) }}
        </text>
      </g>
      <line :x1="L" :x2="W" :y1="base" :y2="base" stroke="var(--line-2)" />
    </svg>
    <div v-if="!table && at !== undefined" class="menu tip" :style="tip">
      <p class="text-ink-3 mb-1 text-xs">{{ label(days[at].date) }}</p>
      <p v-for="s in series" :key="s.key" class="flex items-center gap-2 text-sm">
        <i class="size-2.5 rounded-xs" :style="{ background: s.color }" /><span class="text-ink-2 flex-1">{{
          s.name
        }}</span
        ><strong class="tnum font-semibold">{{ format(days[at][s.key]) }}</strong>
      </p>
    </div>
  </figure>
</template>

<script lang="ts" setup>
import { useElementSize } from '@vueuse/core';
import { computed, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';

import type { Insights } from '~/lib/arc';

type Day = Insights['days'][number];
type Key = Exclude<keyof Day, 'date'>;

const props = defineProps<{
  title: string;
  days: Day[];
  series: { key: Key; name: string; color: string }[];
  format: (v: number) => string;
  steps: number[]; // 눈금 간격으로 쓸 만한 값
}>();

const { locale } = useI18n();
const box = useTemplateRef('box');
const { width } = useElementSize(box);
const table = ref(false);
const at = ref<number>();

const H = 190;
const L = 56;
const base = H - 24;
const W = computed(() => Math.max(280, Math.round(width.value)));
const slot = computed(() => (W.value - L) / props.days.length);
const total = (d: Day) => props.series.reduce((a, s) => a + d[s.key], 0);
const top = computed(() => Math.max(1, ...props.days.map(total)));
const ticks = computed(() => {
  const step = props.steps.find((s) => top.value / s <= 4) ?? Math.ceil(top.value / 4);
  return Array.from({ length: Math.ceil(top.value / step) + 1 }, (_, i) => i * step);
});
const y = (v: number) => base - (v / ticks.value.at(-1)!) * (base - 10);
const every = computed(() => Math.ceil(46 / slot.value));

// 아래부터 쌓고, 맨 위 조각만 모서리를 둥글린다. 조각 사이는 2px 띄운다.
function stack(d: Day, i: number) {
  const w = Math.min(24, slot.value * 0.66);
  const x = L + (i + 0.5) * slot.value - w / 2;
  const parts = props.series.filter((s) => d[s.key] > 0);
  let from = 0;
  return parts.map((s, n) => {
    const lo = y(from) - (n > 0 ? 2 : 0);
    from += d[s.key];
    const hi = Math.min(y(from), lo - 1.5);
    const r = n === parts.length - 1 ? Math.min(4, w / 2, lo - hi) : 0;
    return {
      key: s.key,
      color: s.color,
      d: `M${x} ${lo}V${hi + r}q0 ${-r} ${r} ${-r}h${w - 2 * r}q${r} 0 ${r} ${r}V${lo}Z`,
    };
  });
}

const parse = (d: string) => new Date(`${d}T00:00:00`);
const short = (d: string) => parse(d).toLocaleDateString(locale.value, { month: 'numeric', day: 'numeric' });
const label = (d: string) =>
  parse(d).toLocaleDateString(locale.value, { month: 'long', day: 'numeric', weekday: 'short' });
const tip = computed(() => {
  const x = L + ((at.value ?? 0) + 0.5) * slot.value;
  return x > W.value / 2 ? { right: `${W.value - x + 14}px` } : { left: `${x + 14}px` };
});
</script>

<style scoped>
.ax {
  font-size: 11px;
  fill: var(--ink-3);
  font-variant-numeric: tabular-nums;
}
.tip {
  position: absolute;
  top: 2.5rem;
  z-index: 5;
  min-width: 9rem;
  padding: 0.6rem 0.8rem;
  pointer-events: none;
}
</style>

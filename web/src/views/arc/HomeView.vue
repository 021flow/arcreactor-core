<template>
  <main class="mx-auto w-full max-w-[84rem] px-4 py-6">
    <PageHead :title="owner ?? $t('arc.home.title')">
      <label v-if="cards.length > 4" class="relative w-full sm:w-64">
        <ArcIcon name="search" :size="16" class="text-ink-3 absolute top-2.5 left-3" />
        <input
          v-model="find"
          data-search
          type="search"
          class="field pl-9!"
          :placeholder="$t('arc.home.filter')"
          :aria-label="$t('arc.home.filter')"
        />
      </label>
      <router-link class="btn" :to="{ name: 'repo-add' }"
        ><ArcIcon name="plus" :size="16" />{{ $t('arc.nav.add_repo') }}</router-link
      >
      <slot />
    </PageHead>

    <section v-if="error && !data" class="panel"><LoadError :message="error" @retry="load" /></section>
    <div v-else-if="!data" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="i in 6" :key="i" class="skeleton h-36 rounded-xl!" />
    </div>
    <section v-else-if="cards.length === 0" class="panel">
      <EmptyState icon="github" :title="$t('arc.home.empty')" :text="$t('arc.home.empty_text')"
        ><router-link class="btn btn-primary" :to="{ name: 'repo-add' }">{{ $t('arc.nav.add_repo') }}</router-link>
        <router-link class="link text-sm" :to="{ name: 'help' }">{{ $t('arc.home.help') }}</router-link></EmptyState
      >
    </section>
    <template v-else>
      <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <article v-for="c in cards" :key="c.id" class="panel card relative flex flex-col p-5" @pointermove="glow">
          <h2 class="flex items-center gap-2.5 font-semibold">
            <StatusIcon v-if="c.recent[0]" :status="c.recent[0].status" />
            <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
            <router-link class="open min-w-0 truncate" :to="{ name: 'repo', params: { repoId: c.id } }"
              ><span class="text-ink-3 font-normal">{{ c.owner }} / </span>{{ c.name }}</router-link
            >
          </h2>
          <template v-if="c.recent[0]">
            <p class="text-ink-2 mt-2.5 truncate text-sm">{{ runTitle(c.recent[0]) }}</p>
            <p class="text-ink-3 mt-0.5 flex items-center gap-1.5 text-xs">
              <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
              <span>#{{ c.recent[0].number }}</span
              ><span>·</span><RelTime :at="c.recent[0].created" />
            </p>
            <div class="relative z-1 mt-4 flex h-9 items-end gap-[3px]">
              <router-link
                v-for="r in [...c.recent].reverse()"
                :key="r.id"
                class="tick"
                :class="`tone-${TONE[r.status]}`"
                :style="{ height: `${height(c, r)}%` }"
                :to="{ name: 'repo-pipeline', params: { repoId: c.id, pipelineId: r.number } }"
                :title="`#${r.number} ${runTitle(r)} · ${$t(`arc.status.${r.status}`)}${r.finished ? ` · ${duration(r.finished - r.started)}` : ''}`"
                :aria-label="`#${r.number} ${$t(`arc.status.${r.status}`)}`"
              />
            </div>
            <p class="text-ink-3 mt-2 text-xs">{{ rate(c) }}</p>
          </template>
          <p v-else class="text-ink-3 mt-3 text-sm">{{ $t('arc.home.no_runs') }}</p>
        </article>
      </div>

      <section v-if="!owner && runs?.runs.length" class="panel mt-6 overflow-hidden">
        <div class="panel-head">
          <h2 class="font-semibold">{{ $t('arc.home.recent') }}</h2>
        </div>
        <ul>
          <RunRow
            v-for="r in runs.runs"
            :key="r.id"
            :run="r"
            :repo-name="names.get(r.repo_id)"
            can-push
            @changed="soon(200)"
          />
        </ul>
        <PagerBar v-model:page="page" :per-page="20" :total="runs.total" class="border-line border-t" />
      </section>
    </template>
  </main>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import LoadError from '~/components/arc/LoadError.vue';
import PageHead from '~/components/arc/PageHead.vue';
import PagerBar from '~/components/arc/PagerBar.vue';
import RelTime from '~/components/arc/RelTime.vue';
import RunRow from '~/components/arc/RunRow.vue';
import StatusIcon from '~/components/arc/StatusIcon.vue';
import { useArc } from '~/compositions/useArc';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import type { RepoCard, Run } from '~/lib/arc';
import { duration, percent } from '~/lib/format';
import { runTitle } from '~/lib/run';
import { isFailed, TONE } from '~/lib/status';

// owner 를 주면 그 조직의 저장소만 보여 준다
const props = defineProps<{ owner?: string }>();

const { t } = useI18n();
const arc = useArc();
const { data, error, load } = useLoad(arc.overview, {});
const page = ref(1);
// 몇 분마다 도는 감시가 목록을 덮지 않게 예약 작업은 최신 것만 보인다. 전체는 저장소 화면에 있다.
const {
  data: runs,
  load: loadRuns,
  soon,
} = useLoad(async () => arc.allRuns({ limit: 20, page: page.value, cron: 'latest' }), {});
void load();
watch(page, loadRuns, { immediate: true });

const find = ref('');
const cards = computed(() =>
  (data.value?.repos ?? []).filter(
    (c) =>
      (!props.owner || c.owner === props.owner) && c.full_name.toLowerCase().includes(find.value.trim().toLowerCase()),
  ),
);
const names = computed(() => new Map(data.value?.repos.map((c) => [c.id, c.name])));

// 막대 높이는 그 저장소에서 가장 오래 걸린 실행에 견준 시간이다
const took = (r: Run) => (r.started && r.finished ? r.finished - r.started : 0);
const height = (c: RepoCard, r: Run) => 22 + 78 * (took(r) / Math.max(1, ...c.recent.map(took)));

function rate(c: RepoCard) {
  const ok = c.recent.filter((r) => r.status === 'success').length;
  const n = ok + c.recent.filter((r) => isFailed(r.status)).length;
  return n > 0 ? t('arc.home.rate', { n, rate: percent(ok / n) }) : '';
}

// 카드 위의 빛이 커서를 따라온다
function glow(e: PointerEvent) {
  const el = e.currentTarget as HTMLElement;
  const b = el.getBoundingClientRect();
  el.style.setProperty('--mx', `${e.clientX - b.left}px`);
  el.style.setProperty('--my', `${e.clientY - b.top}px`);
}

useWPTitle(computed(() => [props.owner ?? t('arc.home.title')]));
</script>

<style scoped>
.card {
  overflow: hidden;
  transition: border-color 0.2s;
}
.card:hover {
  border-color: var(--line-2);
}
.card::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0;
  transition: opacity 0.3s;
  background: radial-gradient(
    340px circle at var(--mx, 50%) var(--my, 50%),
    color-mix(in srgb, var(--arc) 11%, transparent),
    transparent 70%
  );
}
.card:hover::before {
  opacity: 1;
}
.open::after {
  content: '';
  position: absolute;
  inset: 0;
}
.tick {
  flex: 1;
  max-width: 11px;
  border-radius: 2px 2px 0 0;
  background: var(--tone);
  opacity: 0.85;
}
.tick:hover {
  opacity: 1;
  filter: brightness(1.2);
}
.tone-ok {
  --tone: var(--chart-ok);
}
.tone-bad {
  --tone: var(--chart-bad);
}
.tone-idle {
  --tone: var(--chart-idle);
}
.tone-run {
  --tone: var(--run);
}
.tone-warn {
  --tone: var(--warn);
}
</style>

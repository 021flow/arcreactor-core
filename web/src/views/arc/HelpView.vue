<template>
  <main class="help mx-auto w-full max-w-[72rem] px-4 py-6" @click="follow">
    <PageHead :title="$t('arc.help.title')" :text="$t('arc.help.lead')">
      <label class="relative w-full sm:w-72">
        <ArcIcon name="search" :size="16" class="text-ink-3 absolute top-2.5 left-3" />
        <input
          v-model="query"
          data-search
          type="search"
          class="field pl-9!"
          :placeholder="$t('arc.help.search')"
          :aria-label="$t('arc.help.search')"
        />
      </label>
    </PageHead>

    <div v-if="help" class="flex gap-10">
      <aside class="w-56 shrink-0 max-lg:hidden">
        <nav
          class="sticky top-6 max-h-[calc(100dvh-7rem)] overflow-y-auto text-sm"
          :aria-label="$t('arc.help.contents')"
        >
          <a class="toc" :class="{ on: at === 'start' }" href="#start">{{ help.start.title }}</a>
          <template v-for="s in help.sections" :key="s.id">
            <a class="toc" :class="{ on: at === s.id }" :href="`#${s.id}`">{{ s.title }}</a>
            <a
              v-for="c in chunks(s).filter((x) => x.id)"
              :key="c.id"
              class="toc sub"
              :class="{ on: at === c.id }"
              :href="`#${c.id}`"
              >{{ c.title }}</a
            >
          </template>
        </nav>
      </aside>

      <div class="max-w-3xl min-w-0 flex-1 space-y-5">
        <section v-if="!words.length" id="start" class="panel p-6 sm:p-7">
          <h2 class="text-lg font-semibold">{{ help.start.title }}</h2>
          <p class="text-ink-2 mt-1.5">{{ allDone ? help.start.done : help.start.lead }}</p>
          <label v-if="cards.length > 1" class="text-ink-2 mt-4 flex flex-wrap items-center gap-3 text-sm">
            {{ help.start.repo }}
            <select v-model="chosen" class="field w-auto!">
              <option v-for="c in cards" :key="c.id" :value="c.id">{{ c.full_name }}</option>
            </select>
          </label>
          <ol class="mt-5">
            <li v-for="(s, i) in help.start.steps" :key="s.key" class="step" :class="{ done: done[s.key] }">
              <span class="mark">
                <StatusIcon v-if="done[s.key]" status="success" :size="26" />
                <span v-else class="dot" :class="{ next: s.key === next }">{{ i + 1 }}</span>
              </span>
              <div class="min-w-0 flex-1 pb-6">
                <h3 class="text-ink pt-0.5 font-semibold">{{ s.title }}</h3>
                <p class="mt-1"><HelpText :text="s.text" :repo="repo" /></p>
                <router-link class="btn mt-3" :class="{ 'btn-primary': s.key === next }" :to="target(s.to)"
                  >{{ s.action }}<ArcIcon name="right" :size="16"
                /></router-link>
              </div>
            </li>
          </ol>
        </section>

        <section v-for="s in shown" :id="s.id" :key="s.id" class="panel p-6 sm:p-7">
          <h2 class="text-lg font-semibold">{{ s.title }}</h2>
          <p v-if="s.lead && !words.length" class="text-ink-2 mt-1.5"><HelpText :text="s.lead" :repo="repo" /></p>
          <div v-for="(c, i) in s.chunks" :key="c.title ?? i" class="mt-5">
            <h3 v-if="c.title" :id="c.id" class="text-ink mb-2 font-semibold">{{ c.title }}</h3>
            <div class="space-y-3.5">
              <HelpBlock v-for="(b, j) in c.blocks" :key="j" :block="b" :repo="repo" :expand="words.length > 0" />
            </div>
          </div>
        </section>
        <section v-if="shown.length === 0" class="panel">
          <EmptyState icon="search" :title="$t('arc.common.none_found')" :text="$t('arc.help.none')" />
        </section>
      </div>
    </div>
  </main>
</template>

<script lang="ts" setup>
import { useIntersectionObserver, useStorage } from '@vueuse/core';
import { computed, nextTick, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import ArcIcon from '~/components/arc/ArcIcon.vue';
import EmptyState from '~/components/arc/EmptyState.vue';
import HelpBlock from '~/components/arc/HelpBlock.vue';
import HelpText from '~/components/arc/HelpText.vue';
import PageHead from '~/components/arc/PageHead.vue';
import StatusIcon from '~/components/arc/StatusIcon.vue';
import { useArc } from '~/compositions/useArc';
import { useHelp } from '~/compositions/useHelp';
import { useLoad } from '~/compositions/useLoad';
import { useWPTitle } from '~/compositions/useWPTitle';
import type { Block, HelpSection, StartStep } from '~/help/types';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const help = useHelp();

// ── 시작하기: 지금 상태를 보고 끝낸 단계에 표시한다 ──────
const { data, load } = useLoad(useArc().overview, {});
void load();
const cards = computed(() => data.value?.repos ?? []);
const picked = useStorage<number | null>('arc:help-repo', null);
const card = computed(() => cards.value.find((c) => c.id === picked.value) ?? cards.value.at(0));
const chosen = computed({ get: () => card.value?.id, set: (v) => (picked.value = v ?? null) });
const repo = computed(() => card.value?.id);

const done = computed<Record<StartStep['key'], boolean>>(() => {
  const recent = card.value?.recent ?? [];
  return {
    connect: card.value !== undefined,
    workflow: recent.length > 0,
    run: recent.some((r) => r.status === 'success'),
    pull: recent.some((r) => (r.event as string) === 'pull_request'),
  };
});
const next = computed(() => (data.value ? help.value?.start.steps.find((s) => !done.value[s.key])?.key : undefined));
const allDone = computed(() => Object.values(done.value).every(Boolean));
const target = (to: string) =>
  to.includes('{repo}') && repo.value === undefined ? '/repos/add' : to.replace('{repo}', String(repo.value));

// ── 찾기: 소제목 단위로 거른다 ───────────────────────────
interface Chunk {
  title?: string;
  id?: string;
  blocks: Block[];
}
function chunks(s: HelpSection): Chunk[] {
  const out: Chunk[] = [];
  for (const b of s.blocks) {
    if ('h' in b) {
      out.push({ title: b.h, id: b.id, blocks: [] });
    } else {
      if (out.length === 0) {
        out.push({ blocks: [] });
      }
      out[out.length - 1].blocks.push(b);
    }
  }
  return out;
}

const query = ref('');
const words = computed(() => query.value.toLowerCase().split(/\s+/).filter(Boolean));
const hit = (x: unknown) => {
  const text = JSON.stringify(x).toLowerCase();
  return words.value.every((w) => text.includes(w));
};
const shown = computed(() =>
  (help.value?.sections ?? [])
    .map((s) => {
      const all = chunks(s);
      if (words.value.length === 0 || hit(s.title)) {
        return { ...s, chunks: all };
      }
      const some = all
        .filter(hit)
        .map((c) => ({ ...c, blocks: c.blocks.map((b) => ('faq' in b ? { faq: b.faq.filter(hit) } : b)) }))
        .filter((c) => c.blocks.every((b) => !('faq' in b) || b.faq.length > 0));
      return { ...s, chunks: some };
    })
    .filter((s) => s.chunks.length > 0),
);

// ── 목차와 주소 ──────────────────────────────────────────
function follow(e: MouseEvent) {
  const a = (e.target as HTMLElement).closest('a');
  const href = a?.getAttribute('href');
  if (!href || a?.target === '_blank' || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) {
    return;
  }
  e.preventDefault();
  if (href === route.hash) {
    void show(href); // 같은 제목을 다시 눌러도 그 자리로 간다
  } else {
    void router.push(href.startsWith('#') ? { hash: href } : href);
  }
}
async function show(hash: string) {
  if (hash) {
    query.value = '';
    await nextTick();
    document.getElementById(hash.slice(1))?.scrollIntoView({ block: 'start' });
  }
}
watch([() => route.hash, help], async ([hash, ready]) => ready && show(hash), { immediate: true, flush: 'post' });

// 시작하기의 내용이 늦게 채워지면 아래쪽이 밀리므로 한 번 더 맞춘다
watch(data, async () => show(route.hash), { once: true, flush: 'post' });

const at = ref('start');
const spots = ref<HTMLElement[]>([]);
watch(
  [help, shown],
  async () => {
    await nextTick();
    spots.value = [...document.querySelectorAll<HTMLElement>('.help :is(section, h3)[id]')];
  },
  { immediate: true, flush: 'post' },
);
useIntersectionObserver(
  spots,
  (entries) => {
    const seen = entries.filter((e) => e.isIntersecting).at(-1);
    if (seen) {
      at.value = seen.target.id;
    }
  },
  { rootMargin: '0px 0px -72% 0px' },
);

useWPTitle(computed(() => [t('arc.help.title')]));
</script>

<style scoped>
.help {
  font-size: 0.9375rem;
  line-height: 1.7;
  word-break: keep-all; /* 한글 낱말이 줄 끝에서 잘리지 않게 한다 */
  overflow-wrap: anywhere;
  color: var(--ink-2);
}
/* 오래 읽는 글이라 다른 화면보다 덜 비치게 한다 */
:root[data-theme='dark'] .help {
  --glass: color-mix(in srgb, #0e1216 68%, transparent);
}
.help :is(h1, h2) {
  color: var(--ink);
}
:is(section, h3)[id] {
  scroll-margin-top: 1.25rem;
}
.toc {
  display: block;
  padding: 0.28rem 0.75rem;
  border-left: 2px solid var(--line);
  color: var(--ink-2);
  line-height: 1.5;
}
.toc.sub {
  padding-left: 1.6rem;
  color: var(--ink-3);
  font-size: 0.8125rem;
}
.toc:hover {
  color: var(--ink);
}
.toc.on {
  border-left-color: var(--arc);
  color: var(--ink);
  font-weight: 500;
}
.step {
  display: flex;
  gap: 1rem;
}
.mark {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 28px;
}
/* 단계 사이를 잇는 선 */
.step:not(:last-child) .mark::after {
  content: '';
  flex: 1;
  width: 2px;
  margin-block: 6px;
  border-radius: 1px;
  background: var(--line-2);
}
.step.done:not(:last-child) .mark::after {
  background: color-mix(in srgb, var(--ok) 55%, transparent);
}
.step:last-child > div {
  padding-bottom: 0;
}
.dot {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border: 1.5px solid var(--line-2);
  border-radius: 50%;
  color: var(--ink-2);
  font-size: 0.85rem;
  font-weight: 600;
  line-height: 1;
}
.dot.next {
  border-color: var(--arc);
  color: var(--ink);
  box-shadow: 0 0 12px var(--glow);
}
</style>

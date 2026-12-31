<template>
  <ModalBox ref="modal" width="34rem" @close="$emit('close')">
    <form class="flex flex-col" @submit.prevent="submit">
      <header class="panel-head">
        <ArcIcon name="play" class="text-arc" />
        <h2 class="flex-1 text-base font-semibold">{{ $t('arc.dispatch.title') }}</h2>
        <button
          type="button"
          class="btn btn-ghost btn-icon"
          :aria-label="$t('arc.common.close')"
          @click="modal?.close()"
        >
          <ArcIcon name="close" />
        </button>
      </header>
      <div class="flex flex-col gap-4 p-5">
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="lab">
            <span>{{ $t('arc.dispatch.branch') }}</span>
            <select v-model="branch" class="field" autofocus>
              <option v-for="b in branches" :key="b">{{ b }}</option>
            </select>
          </label>
          <label class="lab">
            <span>{{ $t('arc.dispatch.workflow') }}</span>
            <select v-model="workflow" class="field" :disabled="!flows?.length">
              <option v-for="f in flows" :key="f.name" :value="f.name">{{ f.name }}</option>
              <option v-if="(flows?.length ?? 0) > 1" value="">{{ $t('arc.dispatch.all') }}</option>
            </select>
          </label>
        </div>
        <div v-if="flows === undefined && !failed" class="flex flex-col gap-2">
          <div class="skeleton h-9" />
          <div class="skeleton h-9 w-2/3" />
        </div>
        <p v-else-if="failed" class="text-bad text-sm whitespace-pre-wrap">
          <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
          {{ $t('arc.dispatch.failed') }}: {{ failed }}
        </p>
        <p v-else-if="flows?.length === 0" class="text-ink-2 text-sm">{{ $t('arc.dispatch.none') }}</p>
        <template v-else>
          <p v-if="needs.length > 0" class="text-ink-3 -mt-1 text-xs">
            {{ $t('arc.dispatch.needs', { names: needs.join(', ') }) }}
          </p>
          <label
            v-for="i in inputs"
            :key="i.name"
            class="lab"
            :class="{ 'flex-row! items-start gap-3!': i.type === 'boolean' }"
          >
            <input
              v-if="i.type === 'boolean'"
              v-model="values[i.name]"
              type="checkbox"
              true-value="true"
              false-value="false"
              class="accent-arc mt-0.5 size-4"
            />
            <span class="flex flex-wrap items-baseline gap-x-2">
              <span>{{ i.description || i.name }}</span>
              <code v-if="i.description" class="text-ink-3 bg-transparent! p-0! text-xs">{{ i.name }}</code>
              <span v-if="i.required" class="text-warn text-xs">{{ $t('arc.dispatch.required') }}</span>
            </span>
            <select v-if="i.type === 'choice'" v-model="values[i.name]" class="field" :required="i.required">
              <option v-for="o in i.options" :key="o">{{ o }}</option>
            </select>
            <input
              v-else-if="i.type !== 'boolean'"
              v-model="values[i.name]"
              class="field"
              :type="i.type === 'number' ? 'number' : 'text'"
              step="any"
              :required="i.required"
            />
          </label>
          <label class="lab">
            <span>{{ $t('arc.dispatch.message') }}</span>
            <input v-model="message" class="field" :placeholder="$t('arc.dispatch.message_hint')" />
          </label>
          <details class="text-sm">
            <summary class="text-ink-2 cursor-pointer">{{ $t('arc.dispatch.extra') }}</summary>
            <div class="mt-2 flex flex-col gap-2">
              <div v-for="(e, i) in extra" :key="i" class="flex gap-2">
                <input
                  v-model="e.name"
                  class="field font-mono"
                  :placeholder="$t('arc.dispatch.name')"
                  :aria-label="$t('arc.dispatch.name')"
                  pattern="[A-Za-z_][A-Za-z0-9_]*"
                />
                <input
                  v-model="e.value"
                  class="field"
                  :placeholder="$t('arc.dispatch.value')"
                  :aria-label="$t('arc.dispatch.value')"
                />
                <button
                  type="button"
                  class="btn btn-ghost btn-icon"
                  :aria-label="$t('arc.dispatch.remove')"
                  @click="extra.splice(i, 1)"
                >
                  <ArcIcon name="close" />
                </button>
              </div>
              <button type="button" class="btn self-start" @click="extra.push({ name: '', value: '' })">
                <ArcIcon name="plus" :size="16" />{{ $t('arc.dispatch.add') }}
              </button>
            </div>
          </details>
        </template>
      </div>
      <footer class="border-line flex justify-end gap-2 border-t px-5 py-3">
        <button type="button" class="btn" @click="modal?.close()">{{ $t('arc.common.close') }}</button>
        <button type="submit" class="btn btn-primary" :disabled="!flows?.length || sending">
          <ArcIcon name="play" :size="16" />{{ $t('arc.dispatch.run') }}
        </button>
      </footer>
    </form>
  </ModalBox>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

import useApiClient from '~/compositions/useApiClient';
import { useArc } from '~/compositions/useArc';
import { requiredInject } from '~/compositions/useInjectProvide';
import useNotifications from '~/compositions/useNotifications';
import { usePaginate } from '~/compositions/usePaginate';
import type { Dispatchable, WorkflowInput } from '~/lib/arc';

import ArcIcon from './ArcIcon.vue';
import ModalBox from './ModalBox.vue';

const props = defineProps<{ workflow?: string }>();
defineEmits<{ (event: 'close'): void }>();

const repo = requiredInject('repo');
const api = useApiClient();
const arc = useArc();
const router = useRouter();
const { t } = useI18n();
const { notify } = useNotifications();
const modal = useTemplateRef('modal');

const branches = ref<string[]>([repo.value.default_branch]);
const branch = ref(repo.value.default_branch);
const flows = ref<Dispatchable[]>();
const failed = ref<string>();
const workflow = ref(props.workflow ?? '');
const message = ref('');
const values = reactive<Record<string, string>>({});
const extra = ref<{ name: string; value: string }[]>([]);
const sending = ref(false);

onMounted(async () => {
  const all = await usePaginate<string>(async (page) => api.getRepoBranches(repo.value.id, { page }));
  branches.value = [repo.value.default_branch, ...all.filter((b) => b !== repo.value.default_branch).sort()];
});

watch(
  branch,
  async (b) => {
    flows.value = undefined;
    failed.value = undefined;
    try {
      const list = await arc.dispatchable(repo.value.id, b);
      if (branch.value !== b) {
        return;
      }
      flows.value = list;
      if (!list.some((f) => f.name === workflow.value)) {
        // 입력을 받는 워크플로는 직접 돌리려고 만든 것이라 먼저 고른다
        workflow.value =
          (list.find((f) => f.inputs.length > 0) ?? (list.length === 1 ? list[0] : undefined))?.name ?? '';
      }
    } catch (e) {
      failed.value = e instanceof Error ? e.message : String(e);
    }
  },
  { immediate: true },
);

const needs = computed(() => {
  const out = new Set<string>();
  const visit = (name: string) =>
    flows.value
      ?.find((f) => f.name === name)
      ?.depends_on?.forEach((d) => {
        if (!out.has(d)) {
          out.add(d);
          visit(d);
        }
      });
  visit(workflow.value);
  return [...out];
});

const inputs = computed<WorkflowInput[]>(() => {
  const running = (flows.value ?? []).filter(
    (f) => !workflow.value || f.name === workflow.value || needs.value.includes(f.name),
  );
  const byName = new Map(running.flatMap((f) => f.inputs).map((i) => [i.name, i]));
  return [...byName.values()];
});

watch(inputs, (list) => list.forEach((i) => (values[i.name] ??= i.default || (i.type === 'boolean' ? 'false' : ''))));

async function submit() {
  sending.value = true;
  try {
    const variables = Object.fromEntries([
      ...inputs.value.map((i) => [i.name, String(values[i.name] ?? '')]),
      ...extra.value.filter((e) => e.name).map((e) => [e.name, e.value]),
    ]) as Record<string, string>;
    const run = await api.createPipeline(repo.value.id, {
      branch: branch.value,
      message: message.value,
      variables,
      workflow: workflow.value,
    });
    if (typeof run === 'string') {
      notify({ title: t('arc.dispatch.filtered'), type: 'warn' });
      return;
    }
    // 창을 먼저 닫으면 주소의 ?dispatch 를 지우는 이동과 겹쳐 실행 화면으로 못 간다. 화면이 바뀌면 창도 사라진다
    await router.push({ name: 'repo-pipeline', params: { pipelineId: run.number } });
  } catch (e) {
    console.error(e);
  } finally {
    sending.value = false;
  }
}
</script>

<style scoped>
.lab {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  font-size: 0.875rem;
  font-weight: 500;
}
.lab .field {
  font-weight: 400;
}
</style>

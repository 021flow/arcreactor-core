<template>
  <JobPage v-if="found" :key="`${run.number}/${found[0].pid}`" :job="found[0]" :step-pid="found[1]?.pid" />
  <RunSummary v-else />
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import JobPage from '~/components/arc/JobPage.vue';
import RunSummary from '~/components/arc/RunSummary.vue';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useWPTitle } from '~/compositions/useWPTitle';
import { findStep, jobName, runTitle } from '~/lib/run';

// 주소의 번호는 작업(워크플로)일 수도, 단계일 수도 있다. GitHub 의 체크 링크는 작업 번호를 쓴다.
const props = defineProps<{ stepId?: string }>();
const { t } = useI18n();
const run = requiredInject('pipeline');
const repo = requiredInject('repo');
const found = computed(() => (props.stepId ? findStep(run.value, Number(props.stepId)) : undefined));

useWPTitle(
  computed(() => [
    found.value ? jobName(found.value[0]) : t(`arc.status.${run.value.status}`),
    `${runTitle(run.value)} #${run.value.number}`,
    repo.value.name,
  ]),
);
</script>

<template>
  <section class="panel"><NewWorkflow /></section>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import NewWorkflow from '~/components/arc/NewWorkflow.vue';
import { requiredInject } from '~/compositions/useInjectProvide';
import { useWPTitle } from '~/compositions/useWPTitle';

const { t } = useI18n();
const repo = requiredInject('repo');
useWPTitle(computed(() => [t('arc.new.title'), repo.value.full_name]));
</script>

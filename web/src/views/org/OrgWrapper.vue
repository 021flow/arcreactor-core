<template>
  <router-view v-if="org && orgPermissions" />
</template>

<script lang="ts" setup>
import type { Ref } from 'vue';
import { computed, onMounted, ref, watch } from 'vue';

import useApiClient from '~/compositions/useApiClient';
import { provide } from '~/compositions/useInjectProvide';
import type { Org, OrgPermissions } from '~/lib/api/types';

const props = defineProps<{
  orgId: string;
}>();

const orgId = computed(() => Number.parseInt(props.orgId, 10));
const apiClient = useApiClient();

const org = ref<Org>();
const orgPermissions = ref<OrgPermissions>();
provide('org', org as Ref<Org>); // can't be undefined because of v-if in template
provide('org-permissions', orgPermissions as Ref<OrgPermissions>); // can't be undefined because of v-if in template

async function load() {
  org.value = await apiClient.getOrg(orgId.value);
  orgPermissions.value = await apiClient.getOrgPermissions(org.value.id);
}

onMounted(load);
watch(orgId, load);
</script>

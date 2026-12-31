<template>
  <HomeView :owner="org.name">
    <router-link v-if="permissions.admin" class="btn" :to="{ name: org.is_user ? 'user' : 'org-settings-secrets' }"
      ><ArcIcon name="settings" :size="16" />{{ $t('settings') }}</router-link
    >
  </HomeView>
</template>

<script lang="ts" setup>
import ArcIcon from '~/components/arc/ArcIcon.vue';
import { requiredInject } from '~/compositions/useInjectProvide';
import HomeView from '~/views/arc/HomeView.vue';

const org = requiredInject('org');
const permissions = requiredInject('org-permissions');
</script>

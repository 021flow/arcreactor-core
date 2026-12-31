<template>
  <main
    class="login flex h-full w-full flex-col justify-end px-6 pb-[10vh] max-md:items-center md:items-end md:justify-center md:pr-[9vw] md:pb-0"
  >
    <div class="w-full max-w-100">
      <!-- eslint-disable-next-line @intlify/vue-i18n/no-raw-text -->
      <h1 class="brand font-brand">arcreactor</h1>
      <p class="text-ink-2 mt-4">{{ $t('login_to_woodpecker_with') }}</p>
      <Error v-if="errorMessage" class="mt-6">
        <span class="whitespace-pre-wrap">{{ errorMessage }}</span>
        <span v-if="errorDescription" class="mt-1 whitespace-pre-wrap">{{ errorDescription }}</span>
        <a v-if="errorUri" :href="errorUri" target="_blank" rel="noopener noreferrer" class="link mt-1">{{
          errorUri
        }}</a>
      </Error>
      <button v-for="forge in forges" :key="forge.id" type="button" class="go" @click="authenticate(forge.id)">
        <Icon :name="forge.type === 'addon' ? 'repo' : forge.type" />{{ forgeDisplayName(forge) }}
      </button>
    </div>
  </main>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import Error from '~/components/atomic/Error.vue';
import Icon from '~/components/atomic/Icon.vue';
import useApiClient from '~/compositions/useApiClient';
import useAuthentication from '~/compositions/useAuthentication';
import { useWPTitle } from '~/compositions/useWPTitle';
import { forgeDisplayName } from '~/lib/forgeDisplayName';
import type { Forge } from '~/lib/api/types';
import { httpUrl } from '~/lib/utils';

const route = useRoute();
const { authenticate } = useAuthentication();
const i18n = useI18n();
const apiClient = useApiClient();

const forges = ref<Forge[]>([]);

const authErrorMessages = {
  oauth_error: i18n.t('oauth_error'),
  internal_error: i18n.t('internal_error'),
  registration_closed: i18n.t('registration_closed'),
  access_denied: i18n.t('access_denied'),
  invalid_state: i18n.t('invalid_state'),
  org_access_denied: i18n.t('org_access_denied'),
};

const errorMessage = ref<string>();
const errorDescription = ref<string>(route.query.error_description as string);
const errorUri = computed(() => httpUrl(route.query.error_uri as string | undefined));

onMounted(async () => {
  forges.value = (await apiClient.getForges()) ?? [];

  if (route.query.error) {
    const error = route.query.error as keyof typeof authErrorMessages;
    errorMessage.value = authErrorMessages[error] ?? error;
  }
});

useWPTitle(computed(() => [i18n.t('login')]));
</script>

<style scoped>
.brand {
  font-size: clamp(2rem, 3.55vw, 3.2rem);
  line-height: 1.1;
  letter-spacing: -0.045em;
}
:root[data-theme='dark'] .brand {
  background: linear-gradient(178deg, #fff 30%, #8d98a4 78%, #cfd6dd);
  background-clip: text;
  color: transparent;
}
.go {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.6rem;
  width: 100%;
  height: 52px;
  margin-top: 2rem;
  cursor: pointer;
  border-radius: 12px;
  background: linear-gradient(180deg, #fff, #cbd3da);
  box-shadow:
    inset 0 -1px 0 #7f8a9566,
    0 18px 40px -18px color-mix(in srgb, var(--arc) 60%, transparent);
  color: #0a0d10;
  font-weight: 600;
  transition: box-shadow 0.2s;
}
.go + .go {
  margin-top: 0.75rem;
}
.go:hover {
  background: #fff;
  box-shadow:
    inset 0 -1px 0 #7f8a9566,
    0 20px 54px -14px var(--arc);
}
</style>

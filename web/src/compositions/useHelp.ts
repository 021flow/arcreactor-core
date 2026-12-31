import { shallowRef, watch } from 'vue';

import { i18n } from '~/compositions/useI18n';
import type { Help } from '~/help/types';

// 도움말은 열 때만 내려받는다. 번역이 없는 언어는 영어로 보여 준다.
const LANGUAGES: Record<string, () => Promise<{ default: Help }>> = {
  ko: async () => import('~/help/ko'),
  en: async () => import('~/help/en'),
};

export function useHelp() {
  const help = shallowRef<Help>();
  watch(
    i18n.global.locale,
    async (locale) => {
      help.value = (await (LANGUAGES[locale] ?? LANGUAGES.en)()).default;
    },
    { immediate: true },
  );
  return help;
}

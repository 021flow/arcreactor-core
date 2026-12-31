import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

import useApiClient from '~/compositions/useApiClient';
import { useArc } from '~/compositions/useArc';
import { confirmAction } from '~/compositions/useConfirm';
import useNotifications from '~/compositions/useNotifications';
import type { Pipeline } from '~/lib/api/types';
import type { Run } from '~/lib/arc';

// 실행에 대해 할 수 있는 일. 오류 알림은 API 클라이언트가 띄운다.
export function useRunActions(
  repo: () => number,
  run: () => Run | Pipeline,
  done: (what: 'changed' | 'removed') => void = () => {},
) {
  const api = useApiClient();
  const arc = useArc();
  const router = useRouter();
  const { t } = useI18n();
  const { notify } = useNotifications();
  const busy = ref<string>();

  async function act(name: string, fn: () => Promise<void>) {
    if (busy.value !== undefined) {
      return;
    }
    busy.value = name;
    try {
      await fn();
    } catch (e) {
      console.error(e);
    } finally {
      busy.value = undefined;
    }
  }

  return {
    busy,
    rerun: async (what: { failed?: boolean; workflow?: number } = {}) =>
      act('rerun', async () => {
        const next = await arc.rerun(repo(), run().number, what);
        notify({ title: t('arc.run.rerun_started', { n: next.number }), type: 'success' });
        done('changed');
        await router.push({ name: 'repo-pipeline', params: { repoId: repo(), pipelineId: next.number, stepId: '' } });
      }),
    cancel: async () =>
      act('cancel', async () => {
        const ok = await confirmAction({
          title: t('arc.run.cancel_ask'),
          text: t('arc.run.cancel_text'),
          action: t('arc.run.cancel'),
          danger: true,
        });
        if (ok) {
          await api.cancelPipeline(repo(), run().number);
          notify({ title: t('arc.run.canceled'), type: 'success' });
          done('changed');
        }
      }),
    remove: async () =>
      act('remove', async () => {
        const ok = await confirmAction({
          title: t('arc.run.delete_ask', { n: run().number }),
          text: t('arc.run.delete_text'),
          action: t('arc.run.delete'),
          danger: true,
        });
        if (ok) {
          await api._delete(`/api/repos/${repo()}/pipelines/${run().number}`);
          notify({ title: t('arc.run.deleted'), type: 'success' });
          done('removed');
        }
      }),
    approve: async () =>
      act('approve', async () => {
        await api.approvePipeline(repo(), String(run().number));
        done('changed');
      }),
    decline: async () =>
      act('decline', async () => {
        await api.declinePipeline(repo(), String(run().number));
        done('changed');
      }),
  };
}

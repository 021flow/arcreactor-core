import { useStorage } from '@vueuse/core';

import { onRunEvent } from '~/compositions/useEvents';
import { i18n } from '~/compositions/useI18n';
import useNotifications from '~/compositions/useNotifications';
import type { Pipeline, Repo } from '~/lib/api/types';
import { runTitle } from '~/lib/run';
import { isActive, isFailed } from '~/lib/status';
import router from '~/router';

// "끝나면 알림"을 켠 실행: 저장소ID/번호
const watched = useStorage<string[]>('arc:watched-runs', []);
const key = (repo: number, run: number) => `${repo}/${run}`;

export function useWatchRun() {
  return {
    isWatched: (repo: number, run: number) => watched.value.includes(key(repo, run)),
    async toggle(repo: number, run: number) {
      const k = key(repo, run);
      if (watched.value.includes(k)) {
        watched.value = watched.value.filter((x) => x !== k);
        return;
      }
      // 브라우저가 알림을 막아도 화면 안의 알림은 뜬다
      if ('Notification' in window && Notification.permission === 'default') {
        await Notification.requestPermission();
      }
      watched.value = [...watched.value.slice(-49), k];
    },
  };
}

export function startRunNotices() {
  const { notify } = useNotifications();
  onRunEvent((repo: Repo, run: Pipeline) => {
    const k = key(repo.id, run.number);
    if (!watched.value.includes(k) || isActive(run.status)) {
      return;
    }
    watched.value = watched.value.filter((x) => x !== k);
    const to = { name: 'repo-pipeline', params: { repoId: repo.id, pipelineId: run.number } };
    const title = `${i18n.global.t(`arc.status.${run.status}`)} · ${repo.name} #${run.number}`;
    if (document.hidden && 'Notification' in window && Notification.permission === 'granted') {
      const n = new Notification(title, { body: runTitle(run), tag: k, icon: '/favicon.svg' });
      n.onclick = () => {
        window.focus();
        void router.push(to);
      };
    } else {
      notify({ title, text: runTitle(run), type: isFailed(run.status) ? 'error' : 'success' });
    }
  });
}

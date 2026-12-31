import { onScopeDispose, ref, shallowRef } from 'vue';

import { onRunEvent } from '~/compositions/useEvents';

// 화면이 쓰는 자료를 불러오고, 해당 저장소의 실행 상태가 바뀌면 다시 불러온다.
// 늦게 도착한 옛 응답은 버린다. 다시 불러오는 동안에는 보이던 것을 그대로 둔다.
export function useLoad<T>(fetch: () => Promise<T>, live?: { repo?: () => number | undefined; also?: () => boolean }) {
  const data = shallowRef<T>();
  const error = ref<string>();
  const loading = ref(false);
  let turn = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function load() {
    const mine = ++turn;
    loading.value = true;
    try {
      const v = await fetch();
      if (mine === turn) {
        data.value = v;
        error.value = undefined;
      }
    } catch (e) {
      if (mine === turn) {
        error.value = e instanceof Error ? e.message : String(e);
      }
    } finally {
      if (mine === turn) {
        loading.value = false;
      }
    }
  }

  function soon(ms = 400) {
    clearTimeout(timer);
    timer = setTimeout(() => void load(), ms);
  }

  if (live) {
    const stop = onRunEvent((repo) => {
      if ((live.repo?.() ?? repo.id) === repo.id && (live.also?.() ?? true)) {
        soon();
      }
    });
    const shown = () => {
      if (!document.hidden) {
        soon(0);
      }
    };
    document.addEventListener('visibilitychange', shown);
    onScopeDispose(() => {
      stop();
      document.removeEventListener('visibilitychange', shown);
    });
  }
  onScopeDispose(() => {
    turn++;
    clearTimeout(timer);
  });

  return { data, error, loading, load, soon };
}

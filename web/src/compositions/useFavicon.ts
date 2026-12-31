import { getCurrentScope, onScopeDispose } from 'vue';

import type { PipelineStatus } from '~/lib/api/types';
import type { ReactorState } from '~/lib/reactor';
import { reactorIcon, setReactorState } from '~/lib/reactor';

const link = document.getElementById('favicon') as HTMLLinkElement | null;

// 탭 아이콘과 배경의 원자로가 같은 상태를 보여 준다
function show(state: ReactorState) {
  setReactorState(state);
  if (link) {
    link.href = `data:image/svg+xml,${encodeURIComponent(reactorIcon(state))}`;
  }
}

function convertStatus(status?: PipelineStatus): ReactorState {
  switch (status) {
    case 'declined':
    case 'error':
    case 'failure':
      return 'error';
    case 'blocked':
    case 'started':
    case 'running':
    case 'pending':
      return 'pending';
    case 'success':
      return 'success';
    case 'killed':
    case 'canceled':
    case 'skipped':
    case 'created':
    case undefined:
    default:
      return 'default';
  }
}

// 상태는 하나뿐이라, 쓰는 화면이 모두 사라지면 처음으로 돌린다
let users = 0;

export function useFavicon() {
  if (getCurrentScope()) {
    users += 1;
    onScopeDispose(() => {
      users -= 1;
      if (users === 0) {
        show('default');
      }
    });
  }
  return { updateStatus: (status?: PipelineStatus) => show(convertStatus(status)) };
}

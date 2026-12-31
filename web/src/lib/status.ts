import type { PipelineStatus } from '~/lib/api/types';

export type Tone = 'ok' | 'bad' | 'warn' | 'run' | 'idle';

export const TONE: Record<PipelineStatus, Tone> = {
  success: 'ok',
  failure: 'bad',
  error: 'bad',
  running: 'run',
  started: 'run',
  pending: 'warn',
  created: 'warn',
  blocked: 'warn',
  killed: 'idle',
  canceled: 'idle',
  skipped: 'idle',
  declined: 'idle',
};

export const isActive = (s?: PipelineStatus) =>
  s === 'running' || s === 'pending' || s === 'started' || s === 'created';

export const isFailed = (s?: PipelineStatus) => s === 'failure' || s === 'error';

// 끝난 뒤 다시 돌릴 수 있는 상태. 승인을 기다리는 실행은 재실행할 수 없다.
export const canRerun = (s?: PipelineStatus) => s !== 'blocked' && !isActive(s);

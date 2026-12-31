import { describe, expect, it } from 'vitest';

import type { PipelineWorkflow } from '~/lib/api/types';

import { jobColumns } from './run';

const w = (pid: number, name: string, depends_on: string[] = []) => ({ pid, name, depends_on }) as PipelineWorkflow;
const names = (list: PipelineWorkflow[]) => jobColumns(list).map((c) => c.map((g) => `${g.name}×${g.jobs.length}`));

describe('jobColumns', () => {
  it('의존 깊이대로 줄을 세우고 매트릭스를 묶는다', () => {
    expect(
      names([
        w(1, 'build'),
        w(2, 'deploy', ['test', 'lint']),
        w(3, 'lint'),
        w(4, 'test', ['build']),
        w(5, 'test', ['build']),
      ]),
    ).toEqual([['build×1', 'lint×1'], ['test×2'], ['deploy×1']]);
  });
  it('없는 의존과 순환에도 멈추지 않는다', () => {
    expect(names([w(1, 'a', ['none'])])).toEqual([['a×1']]);
    expect(names([w(1, 'a', ['b']), w(2, 'b', ['a'])]).flat()).toHaveLength(2);
  });
  it('비어 있으면 빈 목록이다', () => {
    expect(jobColumns([])).toEqual([]);
  });
});

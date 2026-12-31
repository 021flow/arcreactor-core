import type { RouteLocationRaw } from 'vue-router';

import { i18n } from '~/compositions/useI18n';
import type { Pipeline, PipelineStep, PipelineWorkflow } from '~/lib/api/types';
import type { Run } from '~/lib/arc';

type AnyRun = Pipeline | Run;

const firstLine = (s?: string) => (s ?? '').split('\n')[0].trim();

export function pullNumber(run: AnyRun): string | undefined {
  return /^refs\/(?:pull|merge-requests|pull-requests)\/(\d+)\//.exec(run.ref ?? '')?.[1];
}

export function runTitle(run: AnyRun): string {
  const { t } = i18n.global;
  switch (run.event as string) {
    case 'manual': {
      // Woodpecker 가 만든 "MANUAL PIPELINE @ main" 대신 사람이 쓴 말이나 우리말 이름을 보여 준다
      const own = /^MANUAL: (.+) @ .+$/.exec(firstLine(run.message))?.[1];
      return own ?? t('arc.run.manual_title');
    }
    case 'cron':
      return t('arc.run.cron_title', { name: ('cron' in run ? run.cron : '') || run.sender });
    case 'tag':
      return run.ref.replace('refs/tags/', '');
    case 'deployment':
      return t('arc.run.deploy_title', { target: run.deploy_to });
    default:
      return firstLine(run.title) || firstLine(run.message) || run.commit?.slice(0, 7);
  }
}

export interface RefInfo {
  kind: 'branch' | 'pull-request' | 'tag';
  label: string;
  to?: RouteLocationRaw;
}

export function runRef(run: AnyRun, repoId: number): RefInfo {
  const pr = pullNumber(run);
  if (pr) {
    const head = run.refspec?.split(':')[0];
    return {
      kind: 'pull-request',
      label: head ? `#${pr} ${head}` : `#${pr}`,
      to: { name: 'repo', params: { repoId }, query: { pr } },
    };
  }
  if (run.ref?.startsWith('refs/tags/')) {
    return { kind: 'tag', label: run.ref.slice(10) };
  }
  return {
    kind: 'branch',
    label: run.branch,
    to: { name: 'repo', params: { repoId }, query: { branch: run.branch } },
  };
}

// 매트릭스 조합은 이름 뒤에 값만 붙인다: test (22)
export function jobName(w: PipelineWorkflow): string {
  const axis = Object.values(w.environ ?? {});
  return axis.length > 0 ? `${w.name} (${axis.join(', ')})` : w.name;
}

export function seconds(x: { started?: number; finished?: number }, nowMs: number): number | undefined {
  if (!x.started) {
    return undefined;
  }
  return (x.finished || nowMs / 1000) - x.started;
}

export function findStep(run: Pipeline | undefined, pid: number): [PipelineWorkflow, PipelineStep?] | undefined {
  for (const w of run?.workflows ?? []) {
    if (w.pid === pid) {
      return [w];
    }
    const step = w.children?.find((s) => s.pid === pid);
    if (step) {
      return [w, step];
    }
  }
  return undefined;
}

// 의존 관계의 단계(왼쪽에서 몇 번째 줄인지). 매트릭스 조합은 이름이 같아 한 묶음이 된다.
export interface JobGroup {
  name: string;
  jobs: PipelineWorkflow[];
  deps: string[];
}

export function jobColumns(workflows: PipelineWorkflow[]): JobGroup[][] {
  const groups = new Map<string, JobGroup>();
  for (const w of [...workflows].sort((a, b) => a.pid - b.pid)) {
    const g = groups.get(w.name);
    if (g) {
      g.jobs.push(w);
    } else {
      groups.set(w.name, { name: w.name, jobs: [w], deps: w.depends_on ?? [] });
    }
  }
  const level = new Map<string, number>();
  const depth = (name: string, seen: string[]): number => {
    const known = level.get(name);
    if (known !== undefined) {
      return known;
    }
    const g = groups.get(name);
    if (!g || seen.includes(name)) {
      return -1;
    }
    const d = 1 + Math.max(-1, ...g.deps.map((x) => depth(x, [...seen, name])));
    level.set(name, d);
    return d;
  };
  const columns: JobGroup[][] = [];
  for (const g of groups.values()) {
    const d = depth(g.name, []);
    (columns[d] ??= []).push(g);
  }
  return columns.filter(Boolean);
}

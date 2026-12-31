// arc-hub 가 주는 기능(/arc/api)의 타입과 호출. Woodpecker API 는 lib/api 에 있다.
import type useApiClient from '~/compositions/useApiClient';
import type { Pipeline, PipelineStatus } from '~/lib/api/types';

export interface Run extends Omit<Pipeline, 'id'> {
  id: number;
  repo_id: number;
  rerun_count: number;
  cron?: string;
}

export interface RunList {
  runs: Run[];
  total: number;
}

export interface RunQuery {
  workflow?: string;
  branch?: string;
  event?: string;
  status?: string;
  actor?: string;
  pr?: string;
  q?: string;
  page?: number;
  repo?: number;
  limit?: number;
  cron?: 'latest'; // 예약 작업마다 최신 실행만
}

export interface Facet {
  value: string;
  count: number;
}

export type Facets = Partial<Record<'branches' | 'actors' | 'events' | 'statuses', Facet[]>>;

export interface WorkflowState {
  name: string;
  runs: number;
  state: PipelineStatus;
  number: number;
  started: number;
  finished: number;
  disabled: boolean;
}

export interface WorkflowInput {
  name: string;
  type: 'string' | 'boolean' | 'number' | 'choice' | 'list';
  description?: string;
  default: string;
  required: boolean;
  options?: string[];
}

export interface Dispatchable {
  name: string;
  depends_on: string[] | null;
  inputs: WorkflowInput[];
}

export interface Artifact {
  id: number;
  number: number;
  workflow: string;
  step: string;
  name: string;
  size: number;
  files: number;
  sha256: string;
  created: number;
  expires: number;
}

export interface Annotation {
  workflow: string;
  workflow_pid: number;
  step: string;
  step_pid: number;
  level: 'error' | 'warning' | 'notice';
  path?: string;
  line?: number;
  col?: number;
  title?: string;
  message: string;
  log_line?: number;
}

export interface Summary {
  workflow: string;
  workflow_pid: number;
  step: string;
  step_pid: number;
  body: string;
}

export interface TestCase {
  suite: string;
  name: string;
  file?: string;
  status: 'passed' | 'failed' | 'skipped';
  duration_ms: number;
  message?: string;
}

export interface TestRun {
  id: number;
  number: number;
  workflow: string;
  workflow_pid: number;
  step: string;
  step_pid: number;
  name: string;
  total: number;
  failed: number;
  skipped: number;
  duration_ms: number;
  created: number;
  cases?: TestCase[];
}

export interface TestHistory {
  suite: string;
  name: string;
  runs: number;
  failed: number;
  flips: number;
  avg_ms: number;
  last_failed_number: number;
}

export interface RunExtras {
  artifacts: Artifact[];
  summaries: Summary[];
  annotations: Annotation[];
  tests: TestRun[];
  sources: Record<string, string>;
  attempts: { number: number; status: PipelineStatus; created: number }[];
  agents: Record<string, string>;
  expected: Record<string, number>;
  ingested: boolean; // 로그에서 오류 위치를 뽑는 일이 끝났는지
}

export interface CacheEntry {
  id: number;
  scope: string;
  key: string;
  size: number;
  created: number;
  last_used: number;
  hits: number;
}

export interface Insights {
  runs: number;
  rate: number;
  median: number;
  p95: number;
  queue_median: number;
  queue_p95: number;
  busy: number;
  days: { date: string; success: number; failure: number; canceled: number; median: number }[];
  workflows: {
    name: string;
    runs: number;
    success: number;
    failure: number;
    rate: number;
    p50: number;
    p95: number;
    total: number;
    recovery: number;
  }[];
  steps: { workflow: string; name: string; runs: number; failure: number; p50: number; p95: number; share: number }[];
}

export interface RunnerTask {
  workflow: string;
  repo_id: number;
  repo: string;
  number: number;
  created: number;
  started: number;
  waiting_for: string[] | null;
}

export interface Runner {
  id: number;
  name: string;
  platform: string;
  backend: string;
  version: string;
  capacity: number;
  last_contact: number;
  no_schedule: boolean;
  labels: Record<string, string> | null;
  running: RunnerTask[];
}

export interface RepoCard {
  id: number;
  full_name: string;
  owner: string;
  name: string;
  default_branch: string;
  recent: Run[];
  running: number;
}

type Client = ReturnType<typeof useApiClient>;

function query(params: object): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params) as [string, unknown][]) {
    if (v !== undefined && v !== '' && v !== null) {
      q.set(k, String(v));
    }
  }
  const s = q.toString();
  return s ? `?${s}` : '';
}

export function arcApi(client: Client) {
  const repo = (id: number) => `/arc/api/repos/${id}`;
  const get = async <T>(path: string) => client._get(path) as Promise<T>;
  return {
    overview: async () => get<{ repos: RepoCard[]; version: string }>('/arc/api/overview'),
    allRuns: async (q: RunQuery = {}) => get<RunList>(`/arc/api/runs${query(q)}`),
    runners: async () => get<{ agents: Runner[]; pending: RunnerTask[]; now: number }>('/arc/api/runners'),
    runs: async (id: number, q: RunQuery = {}) => get<RunList>(`${repo(id)}/runs${query(q)}`),
    facets: async (id: number) => get<Facets>(`${repo(id)}/facets`),
    workflows: async (id: number) => get<WorkflowState[]>(`${repo(id)}/workflows`),
    setWorkflowDisabled: async (id: number, name: string, disabled: boolean) =>
      client._put(`${repo(id)}/workflows/${encodeURIComponent(name)}`, { disabled }),
    dispatchable: async (id: number, branch: string) => get<Dispatchable[]>(`${repo(id)}/dispatch${query({ branch })}`),
    extras: async (id: number, number: number) => get<RunExtras>(`${repo(id)}/runs/${number}`),
    rerun: async (id: number, number: number, what: { failed?: boolean; workflow?: number } = {}) =>
      client._post(`${repo(id)}/runs/${number}/rerun`, what) as Promise<Pipeline>,
    logsUrl: (id: number, number: number) => `${repo(id)}/runs/${number}/logs.zip`,
    insights: async (id: number, days: number) =>
      get<Insights>(`${repo(id)}/insights${query({ days, tz: new Intl.DateTimeFormat().resolvedOptions().timeZone })}`),
    deployments: async (id: number) => get<Run[]>(`${repo(id)}/deployments`),
    tests: async (id: number, days: number) =>
      get<{ runs: TestRun[]; failing: TestHistory[]; slowest: TestHistory[] }>(`${repo(id)}/tests${query({ days })}`),
    caches: async (id: number) => get<{ caches: CacheEntry[]; used: number }>(`${repo(id)}/caches`),
    deleteCache: async (id: number, cache: number) => client._delete(`${repo(id)}/caches/${cache}`),
    artifacts: async (id: number, page: number) =>
      get<{ artifacts: Artifact[]; total: number; used: number }>(`${repo(id)}/artifacts${query({ page })}`),
    deleteArtifact: async (id: number, artifact: number) => client._delete(`${repo(id)}/artifacts/${artifact}`),
    artifactUrl: (id: number, artifact: number) => `${repo(id)}/artifacts/${artifact}/download`,
    artifactFiles: async (id: number, artifact: number) =>
      get<{ artifact: Artifact; files: { name: string; size: number }[]; base: string }>(
        `${repo(id)}/artifacts/${artifact}/files`,
      ),
  };
}

// 도움말의 모양. 글은 언어마다 ko.ts·en.ts 에 있고, 같은 타입을 써서 빠진 부분이 없게 한다.
// 글자 안에서는 마크다운(`코드`, **굵게**, [링크](/주소))을 쓴다. 주소의 {repo} 는 화면에서 고른 저장소로 바뀐다.
import type { PipelineStatus } from '~/lib/api/types';

export type Block =
  | { p: string }
  | { h: string; id?: string }
  | { list: string[] }
  | { steps: string[] }
  | { code: string; name?: string }
  | { table: { head: string[]; rows: string[][] } }
  | { tip: string }
  | { status: [PipelineStatus, string][] }
  | { keys: [string[], string][] }
  | { faq: { q: string; a: string; code?: string }[] };

export interface StartStep {
  key: 'connect' | 'workflow' | 'run' | 'pull';
  title: string;
  text: string;
  action: string;
  to: string;
}

export interface HelpSection {
  id: string;
  title: string;
  lead?: string;
  blocks: Block[];
}

export interface Help {
  start: {
    title: string;
    lead: string;
    done: string;
    repo: string;
    steps: StartStep[];
  };
  sections: HelpSection[];
}

import { AnsiUp } from 'ansi_up';

export type LineLevel = 'error' | 'warning' | 'notice' | 'debug';

export interface LogLine {
  n: number; // 1부터. 주소의 #L 과 같다
  time: number; // 단계가 시작한 뒤 흐른 초
  text: string; // 색 코드를 뺀 글자(검색용)
  html: string;
  level?: LineLevel;
  command?: boolean; // Woodpecker 가 명령을 돌리기 전에 찍는 줄
  group?: LogLine; // 이 줄이 들어 있는 묶음의 제목 줄
  isGroup?: boolean;
  size: number; // 묶음 안의 줄 수
}

const COMMAND = '▶  ';
// eslint-disable-next-line no-control-regex, regexp/no-obscure-range
const ANSI = /\u001B\[[0-9;?]*[ -/]*[@-~]|\u001B\][^\u0007]*(?:\u0007|\u001B\\)/g;
const URL_RE = /https?:\/\/[^\s<"')\]]+/g;
const WORKFLOW_COMMAND = /^\s*::(error|warning|notice|debug)(?:\s[^:]*(?::[^:]+)*?)?::(.*)$/;

const unescape = (s: string) =>
  s.replaceAll('%0D', '').replaceAll('%0A', '\n').replaceAll('%3A', ':').replaceAll('%2C', ',').replaceAll('%25', '%');

// 로그를 줄마다 받아 색을 입히고 묶는다. 색 상태가 다음 줄로 이어지므로 순서대로 넣어야 한다.
export class LogParser {
  readonly lines: LogLine[] = [];
  private readonly ansi = new AnsiUp();
  private command?: LogLine;
  private open?: LogLine;

  constructor() {
    this.ansi.use_classes = true;
  }

  push(n: number, time: number, raw: string) {
    // 진행 막대처럼 같은 줄을 덮어쓰는 출력은 마지막 모습만 남긴다
    const visible = raw.replace(/\r+$/, '');
    const last = visible.slice(visible.lastIndexOf('\r') + 1);
    let text = last.replace(ANSI, '');

    if (text.startsWith('::endgroup::')) {
      this.open = undefined;
      return;
    }
    const line: LogLine = { n, time, text, html: '', size: 0 };
    if (text.startsWith(COMMAND) && text.trim().length > COMMAND.trim().length) {
      text = text.slice(COMMAND.length);
      line.command = true;
      line.isGroup = true;
      this.command = line;
      this.open = undefined;
    } else if (text.startsWith('::group::')) {
      text = text.slice(9);
      line.isGroup = true;
      line.group = this.command;
      this.open = line;
    } else {
      line.group = this.open ?? this.command;
    }

    const command = WORKFLOW_COMMAND.exec(text);
    if (command) {
      line.level = command[1] as LineLevel;
      text = unescape(command[2]);
    }
    line.text = text;
    line.html = this.link(line.isGroup || command ? this.escape(text) : this.ansi.ansi_to_html(last));
    for (let g = line.group; g; g = g.group) {
      g.size++;
    }
    this.lines.push(line);
  }

  private escape(s: string) {
    return s.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
  }

  private link(html: string) {
    return html.replace(
      URL_RE,
      (u) => `<a href="${u}" target="_blank" rel="noopener noreferrer" class="underline underline-offset-2">${u}</a>`,
    );
  }
}

export const isHidden = (l: LogLine, closed: ReadonlySet<number>): boolean => {
  for (let g = l.group; g; g = g.group) {
    if (closed.has(g.n)) {
      return true;
    }
  }
  return false;
};

// 끝난 단계를 열 때 접어 둘 묶음. 실패했으면 실패한(마지막) 명령은 펴 둔다.
export function closedByDefault(lines: LogLine[], failed: boolean, outline: boolean): Set<number> {
  const closed = new Set<number>();
  const commands = lines.filter((l) => l.command);
  const keep = failed ? commands.at(-1) : undefined;
  if (outline && commands.length > 1) {
    commands.forEach((c) => c !== keep && closed.add(c.n));
  }
  const loud = new Set(lines.filter((l) => l.level === 'error').map((l) => l.group));
  lines.forEach((l) => {
    if (l.isGroup && !l.command && !loud.has(l)) {
      closed.add(l.n);
    }
  });
  return closed;
}

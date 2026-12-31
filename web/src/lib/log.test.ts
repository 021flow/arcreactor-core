import { describe, expect, it } from 'vitest';

import { closedByDefault, isHidden, LogParser } from './log';

function parse(...raw: string[]) {
  const p = new LogParser();
  raw.forEach((r, i) => p.push(i + 1, i, r));
  return p.lines;
}

describe('logParser', () => {
  it('명령과 묶음을 나눈다', () => {
    const l = parse('▶  npm ci', 'a', '::group::환경', 'b', '::endgroup::', 'c', '▶  npm test', 'd');
    expect(l.map((x) => x.n)).toEqual([1, 2, 3, 4, 6, 7, 8]);
    expect(l[0]).toMatchObject({ command: true, text: 'npm ci', size: 4 });
    expect(l[2]).toMatchObject({ isGroup: true, text: '환경', size: 1, group: l[0] });
    expect(l[3].group).toBe(l[2]);
    expect(l[4].group).toBe(l[0]);
    expect(l[6].group).toBe(l[5]);
    expect(isHidden(l[3], new Set([1]))).toBe(true);
    expect(isHidden(l[0], new Set([1]))).toBe(false);
  });

  it('색을 다음 줄까지 잇고, 검색용 글자에서는 뺀다', () => {
    const l = parse('\u001B[31m빨강', '아직 빨강\u001B[0m 끝');
    expect(l[0].text).toBe('빨강');
    expect(l[1].html).toContain('ansi-red-fg');
    expect(l[1].text).toBe('아직 빨강 끝');
  });

  it('hTML 을 실행하지 않는다', () => {
    const l = parse('<img src=x onerror=alert(1)>', '::error::<b>x</b>', '▶  echo "<i>"', 'https://a.b/"><script>');
    l.forEach((x) => expect(x.html.replace(/<a href="[^"<>]*"[^<>]*>|<\/a>/g, '')).not.toMatch(/<(?!\/?span)/));
  });

  it('gitHub 형식의 오류 줄을 알아본다', () => {
    const [e, w, plain] = parse('::error file=a.ts,line=3::첫 줄%0A둘째 줄', '::warning::조심', 'a::error::b');
    expect(e).toMatchObject({ level: 'error', text: '첫 줄\n둘째 줄' });
    expect(w).toMatchObject({ level: 'warning', text: '조심' });
    expect(plain.level).toBeUndefined();
  });

  it('덮어쓴 진행 막대는 마지막 모습만 남긴다', () => {
    expect(parse('10%\r50%\r100%\r')[0].text).toBe('100%');
  });
});

describe('closedByDefault', () => {
  const log = ['▶  a', '1', '▶  b', '::group::g', '2', '::endgroup::', '3'];
  it('실패한 마지막 명령은 펴 둔다', () => {
    expect([...closedByDefault(parse(...log), true, true)]).toEqual([1, 4]);
    expect([...closedByDefault(parse(...log), false, true)]).toEqual([1, 3, 4]);
    expect([...closedByDefault(parse(...log), false, false)]).toEqual([4]);
  });
  it('명령이 하나면 접지 않는다', () => {
    expect(closedByDefault(parse('▶  a', '1'), false, true).size).toBe(0);
  });
  it('오류가 든 묶음은 펴 둔다', () => {
    expect(closedByDefault(parse('::group::g', '::error::x', '::endgroup::'), true, true).size).toBe(0);
  });
});

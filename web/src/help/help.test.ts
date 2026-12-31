import { describe, expect, it } from 'vitest';

import en from './en';
import ko from './ko';
import type { Help } from './types';

const ids = (h: Help) =>
  h.sections.flatMap((s) => [s.id, ...s.blocks.flatMap((b) => ('h' in b && b.id ? [b.id] : []))]);
const links = (h: Help) => Array.from(JSON.stringify(h).matchAll(/\]\(([^)]+)\)/g), (m) => m[1]);
// 글은 다르지만 구성은 같아야 한다. 한쪽만 고치면 여기서 걸린다
const shape = (h: Help) =>
  h.sections.map((s) => [
    s.id,
    s.blocks.map((b) => {
      const [k, v] = Object.entries(b)[0] as [string, unknown];
      return Array.isArray(v) ? `${k}${v.length}` : k;
    }),
  ]);

describe('도움말', () => {
  it('두 언어의 구성과 링크가 같다', () => {
    expect(shape(en)).toEqual(shape(ko));
    expect(links(en).sort()).toEqual(links(ko).sort());
    expect(en.start.steps.map((s) => [s.key, s.to])).toEqual(ko.start.steps.map((s) => [s.key, s.to]));
  });

  it('안쪽 링크가 모두 있는 자리를 가리킨다', async () => {
    const { default: router } = await import('~/router');
    const known = new Set(['start', ...ids(ko)]);
    expect(known.size).toBe(ids(ko).length + 1); // 같은 이름의 자리가 둘이면 안 된다
    for (const to of [...links(ko), ...ko.start.steps.map((s) => s.to)].filter((l) => !l.startsWith('http'))) {
      if (to.startsWith('#')) {
        expect(known.has(to.slice(1)), to).toBe(true);
      } else {
        expect(router.resolve(to.replace('{repo}', '1')).name, to).toMatch(/^(?!not-found)./);
      }
    }
  });

  it('예제에 탭이나 줄 이음(\\)이 없다', () => {
    const code = ko.sections.flatMap((s) => s.blocks.flatMap((b) => ('code' in b ? [b.code] : [])));
    expect(code.length).toBeGreaterThan(5);
    code.forEach((c) => expect(c).not.toMatch(/\t|\\\n/));
  });
});

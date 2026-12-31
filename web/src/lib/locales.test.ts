import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

interface Tree {
  [k: string]: string | Tree;
}
const flat = (t: Tree, at = ''): string[] =>
  Object.entries(t).flatMap(([k, v]) => (typeof v === 'string' ? [at + k] : flat(v, `${at}${k}.`)));

// 빌드 플러그인이 JSON 을 바꾸므로 파일에서 바로 읽는다
const read = (l: string) => JSON.parse(readFileSync(`src/assets/locales/${l}.json`, 'utf8')) as Tree;
const en = read('en');
const ko = read('ko');
const EN = new Set(flat(en));
const KO = new Set(flat(ko));

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((f) => {
    const p = path.join(dir, f.name);
    return f.isDirectory() ? sources(p) : /\.(?:vue|ts)$/.test(f.name) && !f.name.includes('.test.') ? [p] : [];
  });
}
const code = sources('src').map((f) => readFileSync(f, 'utf8'));

describe('번역', () => {
  it('새 화면의 문구는 두 언어에 모두 있다', () => {
    const arc = (s: Set<string>) => [...s].filter((k) => k.startsWith('arc.')).sort();
    expect(arc(KO)).toEqual(arc(EN));
  });

  it('화면이 쓰는 문구가 실제로 있다', () => {
    // t('a.b') 와, 조건에 따라 고르는 'arc.…' 문구를 모두 본다. `arc.status.${x}` 처럼 이어 붙이는 것은 앞부분만 본다
    const used = code.flatMap((s) => [
      ...Array.from(s.matchAll(/\bt\(\s*'([\w.]+)'/g), (m) => m[1]),
      ...Array.from(s.matchAll(/'(arc\.[\w.]+)'/g), (m) => m[1]),
    ]);
    expect([...new Set(used)].filter((k) => !EN.has(k))).toEqual([]);
    const prefixes = code.flatMap((s) => Array.from(s.matchAll(/`(arc\.[\w.]+)\$\{/g), (m) => m[1]));
    expect([...new Set(prefixes)].filter((p) => ![...EN].some((k) => k.startsWith(p)))).toEqual([]);
  });

  it('쓰지 않는 새 문구를 남기지 않는다', () => {
    const all = code.join('\n');
    const dynamic = [...new Set(Array.from(all.matchAll(/`(arc\.[\w.]+)\$\{/g), (m) => m[1]))];
    const idle = [...EN].filter(
      (k) => k.startsWith('arc.') && !all.includes(`'${k}'`) && !dynamic.some((p) => k.startsWith(p)),
    );
    expect(idle).toEqual([]);
  });

  it('끼워 넣는 값의 이름이 두 언어에서 같다', () => {
    const get = (t: Tree, k: string) => k.split('.').reduce<string | Tree>((a, p) => (a as Tree)[p], t) as string;
    const holes = (s: string) => Array.from(s.matchAll(/\{(\w+)\}/g), (m) => m[1]).sort();
    const bad = [...EN].filter((k) => k.startsWith('arc.') && holes(get(en, k)).join() !== holes(get(ko, k)).join());
    expect(bad).toEqual([]);
  });
});

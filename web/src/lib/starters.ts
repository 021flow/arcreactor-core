// 새 워크플로를 시작하는 틀. arc/ 로 시작하는 재사용 워크플로는 저장소의 workflows/ 에 있다.
export interface Starter {
  key: 'node' | 'python' | 'inputs' | 'blank';
  file: string;
  body: string;
}

export const STARTERS: Starter[] = [
  {
    key: 'node',
    file: 'check',
    body: `uses: arc/node-check
with:
  node: 22
  test: npm test --if-present
  # artifacts: dist
`,
  },
  {
    key: 'python',
    file: 'check',
    body: `uses: arc/python-check
with:
  python: "3.12"
  requirements: requirements.txt
`,
  },
  {
    key: 'inputs',
    file: 'ops',
    body: `labels:
  pool: linux

when:
  - event: manual

# 실행할 때 화면에서 묻는다. 값은 같은 이름의 환경변수로 들어온다.
inputs:
  TARGET:
    description: 어디에 적용할까요
    options: [staging, production]
  DRY_RUN:
    description: 실제로 바꾸지 않고 보기만 합니다
    type: boolean
    default: true

steps:
  - name: run
    image: alpine:3
    commands:
      - echo "대상 $TARGET, 연습 $DRY_RUN"
`,
  },
  {
    key: 'blank',
    file: 'hello',
    body: `labels:
  pool: linux

when:
  - event: [push, pull_request, manual]

steps:
  - name: hello
    image: alpine:3
    commands:
      - echo "안녕하세요"
`,
  },
];

// GitHub 의 "새 파일" 화면을 내용이 채워진 채로 연다
export function createUrl(repo: { forge_url: string; default_branch: string }, s: Starter): string {
  const q = new URLSearchParams({ filename: `.woodpecker/${s.file}.yaml`, value: s.body });
  return `${repo.forge_url}/new/${encodeURIComponent(repo.default_branch)}?${q}`;
}

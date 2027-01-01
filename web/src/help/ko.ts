import type { Help } from './types';

const help: Help = {
  start: {
    title: '처음 시작하기',
    lead: '저장소를 연결하고 첫 실행을 보기까지 5분이면 됩니다. 이미 끝낸 단계에는 체크가 표시됩니다.',
    done: '준비가 끝났습니다. 이제 push 와 풀 리퀘스트마다 자동으로 검사합니다. 아래에서 필요한 것만 골라 읽으세요.',
    repo: '어느 저장소로 해 볼까요?',
    steps: [
      {
        key: 'connect',
        title: '저장소 연결하기',
        text: '**저장소 추가**에서 저장소를 찾아 **활성화**를 누르세요. push 와 풀 리퀘스트를 알려 주는 웹훅이 GitHub 에 저절로 등록됩니다.',
        action: '저장소 추가',
        to: '/repos/add',
      },
      {
        key: 'workflow',
        title: '워크플로 만들기',
        text: '워크플로는 "무엇을 언제 돌릴지" 적은 파일입니다. 프로젝트에 맞는 틀을 고르고 **GitHub 에서 만들기**를 누르면 내용이 채워진 편집 화면이 열립니다. 그대로 커밋하세요.',
        action: '틀 고르기',
        to: '/repos/{repo}/new',
      },
      {
        key: 'run',
        title: '첫 실행 성공시키기',
        text: '커밋하면 실행 목록에 새 줄이 생깁니다. 누르면 진행 상황과 로그가 실시간으로 보입니다. 빨간색으로 끝나도 괜찮습니다. [실패했을 때](#failed)를 보고 고쳐 다시 올리면 됩니다.',
        action: '실행 목록 보기',
        to: '/repos/{repo}',
      },
      {
        key: 'pull',
        title: '풀 리퀘스트에서 확인하기',
        text: '브랜치를 만들어 풀 리퀘스트를 올려 보세요. GitHub 의 풀 리퀘스트 화면에 체크가 붙고, 그 체크를 누르면 여기로 옵니다.',
        action: '풀 리퀘스트 보기',
        to: '/repos/{repo}/pull-requests',
      },
    ],
  },
  sections: [
    {
      id: 'tour',
      title: '화면 둘러보기',
      lead: '큰 것에서 작은 것으로 들어가는 구조입니다. 저장소 → 실행 → 작업 → 로그 순서입니다.',
      blocks: [
        {
          table: {
            head: ['화면', '여기서 하는 일'],
            rows: [
              [
                '[홈](/repos)',
                '모든 저장소의 최근 상태를 봅니다. 막대 하나가 실행 하나이고, 색은 결과, 높이는 걸린 시간입니다.',
              ],
              [
                '[실행 목록](/repos/{repo})',
                '저장소의 실행을 이벤트·상태·브랜치·작성자로 거릅니다. 왼쪽에서 워크플로를 고르면 그 결과만 보입니다.',
              ],
              [
                '실행',
                '작업 그래프, 오류와 경고, 테스트, 요약, 아티팩트를 한눈에 봅니다. **타임라인**에서는 무엇이 오래 걸렸는지 보입니다.',
              ],
              ['작업', '단계별 로그를 봅니다. 실패한 단계는 펼쳐진 채로 열립니다.'],
              ['[인사이트](/repos/{repo}/insights)', '성공률, 걸린 시간, 시간을 많이 쓰는 단계를 봅니다.'],
              [
                '[테스트](/repos/{repo}/tests)',
                '자주 실패하는 테스트, 느린 테스트, 결과가 오락가락하는 테스트를 봅니다.',
              ],
              ['[에이전트](/runners)', '지금 무엇이 돌고 무엇이 기다리는지 봅니다.'],
            ],
          },
        },
        { h: '상태 표시' },
        {
          status: [
            ['running', '지금 돌고 있습니다'],
            ['success', '모두 통과했습니다'],
            ['failure', '어딘가에서 실패했습니다'],
            ['pending', '차례나 앞 작업을 기다립니다'],
            ['blocked', '사람의 승인을 기다립니다'],
            ['skipped', '조건에 맞지 않거나 앞 작업이 실패해 건너뛰었습니다'],
            ['killed', '도중에 취소됐습니다'],
          ],
        },
      ],
    },
    {
      id: 'daily',
      title: '자주 하는 일',
      blocks: [
        { h: '실패했을 때', id: 'failed' },
        {
          steps: [
            '실행을 열면 **오류와 경고**에 문제가 난 파일과 줄 번호가 모여 있습니다. 파일 이름을 누르면 GitHub 의 그 줄로 갑니다.',
            '앞뒤 사정이 궁금하면 **로그 N번째 줄**을 누르세요. 로그의 그 자리가 바로 열립니다.',
            '코드 문제라면 고쳐서 push 하세요. 새 실행이 저절로 시작됩니다.',
            '네트워크 끊김처럼 일시적인 문제라면 **다시 실행** → **실패한 작업만 다시 실행**을 누르세요. 성공한 작업은 건너뜁니다.',
          ],
        },
        { h: '직접 실행하기', id: 'manual' },
        {
          p: '실행 목록의 **워크플로 실행**을 누르고 브랜치와 워크플로를 고릅니다. 값을 물어보는 워크플로라면 그 자리에서 입력합니다. 목록에 나오게 하려면 워크플로의 `when` 에 `event: manual` 이 있어야 합니다.',
        },
        { h: '로그에서 찾기', id: 'logs' },
        {
          p: '작업 화면에서 `/` 를 누르고 찾을 말을 입력하세요. 접혀 있는 단계까지 모두 뒤집니다. 줄 번호를 누르면 그 줄의 주소가 되므로, 주소창을 복사해 동료에게 보낼 수 있습니다.',
        },
        { h: '풀 리퀘스트 승인하기', id: 'approve' },
        {
          p: '허용된 사용자가 아닌 사람의 풀 리퀘스트는 승인하기 전에는 실행되지 않습니다. 남이 쓴 코드가 우리 기기에서 돌기 때문입니다. 바뀐 내용을 확인한 뒤 **승인하고 실행**을 누르세요. 매번 승인하지 않아도 될 사람은 [저장소 설정](/repos/{repo}/settings)의 **허용된 사용자**에 넣습니다.',
        },
        { h: '끝나면 알림 받기', id: 'notify' },
        {
          p: '도는 중인 실행에서 **끝나면 알림**을 누르세요. 다른 탭을 보고 있어도 브라우저 알림이 옵니다. arcreactor 탭은 열어 두어야 합니다.',
        },
        { h: '정해진 시각에 실행하기', id: 'cron' },
        {
          p: '왼쪽의 **예약 실행**에서 **크론 추가**를 누르고 이름, 일정, 시간대를 정합니다. 워크플로에는 그 이름을 적습니다. 일정 `0 3 * * *` 은 매일 새벽 3시입니다.',
        },
        {
          code: 'when:\n  - event: cron\n    cron: nightly   # 크론 이름과 같아야 합니다',
          name: '.woodpecker/nightly.yaml',
        },
        { h: '비밀값 쓰기', id: 'secrets' },
        {
          p: '비밀번호나 API 키는 코드에 적지 말고 [시크릿](/repos/{repo}/settings/secrets)에 넣으세요. 단계에서는 이름으로 불러 쓰고, 로그에 찍히면 가려집니다. 풀 리퀘스트에 쓰게 하는 선택은 꼭 필요할 때만 켜세요.',
        },
        {
          code: 'steps:\n  - name: publish\n    image: alpine:3\n    environment:\n      API_KEY:\n        from_secret: api_key\n    commands:\n      - ./publish.sh   # 스크립트가 $API_KEY 를 읽습니다',
        },
        { h: '잠시 쉬게 하기', id: 'pause' },
        {
          list: [
            '커밋 하나만 건너뛰기: 커밋 메시지에 `[SKIP CI]` 를 넣습니다.',
            '워크플로 끄기: 왼쪽에서 워크플로를 고르고 오른쪽 위 **⋯** 메뉴에서 **워크플로 끄기**를 누릅니다. 다시 켤 때까지 실행되지 않고, 지난 기록은 남습니다.',
          ],
        },
      ],
    },
    {
      id: 'write',
      title: '워크플로 쓰기',
      lead: '저장소의 `.woodpecker/` 폴더에 있는 YAML 파일 하나가 작업 하나입니다. 파일 이름이 작업 이름이 됩니다.',
      blocks: [
        { h: '가장 쉬운 방법: 만들어 둔 것 불러 쓰기' },
        {
          p: '설치, 타입 검사, lint, 테스트, 빌드가 다 들어 있고 캐시도 알아서 합니다. 대부분은 이것으로 충분합니다. 잠금 파일(`package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`)이 있어야 합니다.',
        },
        { code: 'uses: arc/node-check\nwith:\n  node: 22', name: '.woodpecker/check.yaml' },
        { h: '직접 쓰기' },
        {
          code: `# 언제 돌릴까
when:
  - event: pull_request
  - event: push
    branch: main
  - event: manual

# 어디서 돌릴까
labels:
  pool: linux

# 무엇을 할까: 위에서부터 차례로 실행합니다
steps:
  - name: test
    image: node:22          # 단계마다 이 이미지로 새 컨테이너를 띄웁니다
    commands:
      - npm ci
      - npm test

  - name: build
    image: node:22          # 앞 단계가 만든 파일은 그대로 이어집니다
    commands:
      - npm run build`,
          name: '.woodpecker/check.yaml',
        },
        {
          table: {
            head: ['하고 싶은 것', '쓰는 것'],
            rows: [
              ['다른 작업이 끝난 뒤에 돌리기', '`depends_on: [test]` (맨 위에 적습니다)'],
              // eslint-disable-next-line no-template-curly-in-string -- 워크플로 문법이다
              ['여러 버전으로 나눠 돌리기', '`matrix` 에 `NODE: [20, 22]`, 이미지는 `node:${NODE}`'],
              [
                '테스트용 DB 띄우기',
                '`services` 에 `name: mongo`, `image: mongo:7`. 단계에서 `mongo:27017` 로 붙습니다',
              ],
              ['실패해도 꼭 돌리기', '단계에 `when: [{ status: [success, failure] }]`'],
              ['한 번에 하나만 돌리기', '`concurrency: 1` (배포처럼 겹치면 안 되는 작업)'],
            ],
          },
        },
        { h: '실행할 때 값 물어보기', id: 'inputs' },
        { p: '`inputs` 를 적어 두면 **워크플로 실행** 창이 값을 묻고, 같은 이름의 환경변수로 넘겨 줍니다.' },
        {
          code: `when:
  - event: manual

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
      - echo "대상 $TARGET, 연습 $DRY_RUN"`,
          name: '.woodpecker/ops.yaml',
        },
      ],
    },
    {
      id: 'arc',
      title: 'arc 명령: 더 빠르게, 더 보기 좋게',
      lead: '모든 단계에 들어 있는 명령입니다. 설치할 것도, 비밀값도 필요 없습니다. `commands` 에 한 줄 더하면 됩니다.',
      blocks: [
        { h: '캐시: 되풀이되는 설치 줄이기', id: 'cache' },
        {
          p: '지난번에 받은 패키지를 되살리고, 명령을 돌리고, 성공하면 저장합니다. 첫 실행은 저장하느라 조금 더 걸리고, 다음 실행부터 빨라집니다.',
        },
        {
          code: 'commands:\n  - arc cache run --key "npm-$(arc hash package-lock.json)" --restore-key npm- --path ~/.npm -- npm ci',
        },
        {
          tip: '캐시할 만한 것인지 먼저 재 보세요. [인사이트](/repos/{repo}/insights)의 "시간을 많이 쓰는 단계"에서 설치가 차지하는 시간이 작다면, 캐시보다 테스트를 나누는 편이 낫습니다.',
        },
        { h: '아티팩트: 결과물 남기기', id: 'artifacts' },
        {
          p: '빌드 결과나 보고서를 실행 화면에서 내려받을 수 있습니다. HTML 보고서는 바로 열립니다. 다른 작업에서 받아 쓸 수도 있습니다.',
        },
        {
          code: 'commands:\n  - arc artifact upload dist ./dist      # 올리기\n  - arc artifact download dist ./dist    # 다른 작업에서 받기',
        },
        { h: '테스트 결과와 요약', id: 'reports' },
        {
          p: 'JUnit 형식의 결과를 올리면 실패한 테스트가 실행 화면에 바로 보이고, 저장소의 **테스트** 화면에 추이가 쌓입니다. 요약은 마크다운으로 자유롭게 씁니다.',
        },
        { code: 'commands:\n  - arc test junit.xml\n  - echo "번들 크기 $(du -sh dist | cut -f1)" | arc summary' },
        { h: '작업 사이에 값 넘기기', id: 'outputs' },
        {
          code: 'commands:\n  - arc output set version=1.4.2      # build 작업에서\n  - arc output get build/version      # build 를 기다린 작업에서',
        },
        { tip: '비밀값은 요약, 출력값, 아티팩트에 넣지 마세요. 로그와 달리 가려 주지 않습니다.' },
      ],
    },
    {
      id: 'keys',
      title: '단축키',
      blocks: [
        {
          keys: [
            [['Ctrl', 'K'], '저장소, 실행, 화면을 이름이나 번호로 찾아 바로 갑니다 (Mac 은 ⌘ K)'],
            [['/'], '지금 화면의 찾기 칸으로 갑니다'],
            [['Enter'], '로그 찾기에서 다음 결과로 갑니다. Shift 를 같이 누르면 이전 결과입니다'],
            [['?'], '이 도움말을 엽니다'],
            [['Esc'], '창이나 전체 화면을 닫습니다'],
          ],
        },
      ],
    },
    {
      id: 'trouble',
      title: '잘 안 될 때',
      blocks: [
        {
          faq: [
            {
              q: 'push 했는데 실행이 생기지 않아요',
              a: '차례로 확인해 보세요. ① 올린 브랜치에 `.woodpecker/` 의 YAML 파일이 있나요? ② `when` 의 이벤트와 브랜치에 맞나요? 틀로 만든 워크플로는 기본 브랜치의 push 와 풀 리퀘스트에만 돕니다. ③ 커밋 메시지에 `[SKIP CI]` 가 있나요? ④ 워크플로를 꺼 두지 않았나요? 왼쪽 목록에 흐리게 보입니다.',
            },
            {
              q: '"대기 중"에서 넘어가지 않아요',
              a: '한 번에 작업 하나씩 돌기 때문에, 다른 실행이 끝나야 차례가 옵니다. 무엇을 기다리는지는 [에이전트](/runners)의 대기열에 나옵니다. 대기열이 비었는데도 그대로라면 `labels` 를 보세요. 보통은 `pool: linux` 로 적습니다. `pool: monitor` 는 몇 초면 끝나는 감시만 돌리는 자리입니다.',
            },
            {
              q: '"워크플로 설정에 문제가 있어 실행하지 못했습니다"라고 나와요',
              a: '실행 화면 왼쪽의 **설정 오류**에 어느 파일의 무엇이 잘못됐는지 나옵니다. 들여쓰기나 `uses` 이름, 빠진 필수 입력인 경우가 많습니다.',
            },
            {
              q: '내 컴퓨터에서는 되는데 여기서만 실패해요',
              a: '단계는 인터넷의 웹(80·443)에만 나갈 수 있고 사내망에는 닿지 못합니다. DB 가 필요하면 `services` 로 띄우세요. 메모리는 단계마다 5GB, CPU 는 4개까지입니다. 종료 코드 137 은 대개 메모리가 모자랐다는 뜻입니다.',
            },
            {
              q: '캐시를 걸었는데 "캐시 없음"이라고 나와요',
              a: '처음 한 번은 정상입니다. 풀 리퀘스트가 저장한 캐시는 그 풀 리퀘스트에서만 보이므로, 병합한 뒤 `main` 의 첫 실행도 새로 저장합니다. 그다음부터는 모두가 `main` 의 캐시를 이어받습니다. 저장된 것은 [캐시](/repos/{repo}/caches) 화면에서 봅니다.',
            },
            {
              q: '저장소가 "저장소 추가" 목록에 없어요',
              a: '우리 조직의 저장소이고, 내가 GitHub 에서 관리자 권한을 가진 것만 나옵니다. 방금 만든 저장소라면 GitHub 의 조직 설정에서 이 앱의 접근이 허용돼 있는지도 확인하세요.',
            },
            {
              q: 'GitHub Actions 파일을 그대로 쓸 수 있나요?',
              a: '문법이 달라서 옮겨 적어야 합니다. `jobs` 는 파일 하나씩으로, `run` 은 `commands` 로 바꿉니다. `actions/checkout` 은 필요 없고(코드는 저절로 받습니다), `actions/cache` 와 `actions/upload-artifact` 는 `arc cache` 와 `arc artifact` 로 바꿉니다.',
            },
            {
              q: '너무 오래 걸리다가 저절로 멈췄어요',
              a: '실행마다 시간 제한이 있습니다. 기본은 60분이고 [저장소 설정](/repos/{repo}/settings)의 **시간 제한**에서 120분까지 늘릴 수 있습니다.',
            },
          ],
        },
      ],
    },
    {
      id: 'more',
      title: '더 알아보기',
      blocks: [
        {
          list: [
            '[워크플로 작성 안내](https://github.com/021flow/arcreactor-core/blob/main/docs/workflows.md): `arc` 명령의 모든 옵션, 재사용 워크플로, 보관 기간과 크기 제한',
            '[워크플로 문법 전체](https://woodpecker-ci.org/docs/usage/workflow-syntax): 바탕이 되는 Woodpecker CI 의 공식 문서(영어)',
            '[서버 구조와 운영](https://github.com/021flow/arcreactor-core/blob/main/docs/hub.md): 관리하는 사람을 위한 문서',
          ],
        },
      ],
    },
  ],
};

export default help;

# 워크플로 작성 안내

기본 문법은 Woodpecker 의 `.woodpecker/*.yaml` 이다. 여기에는 arcreactor 가 더한 것만 적는다.

## 재사용 워크플로 — `uses`

파일을 복사하지 않고 이 저장소의 `workflows/` 를 불러 쓴다. 여기를 고치면 쓰는 프로젝트 모두에 반영된다.

```yaml
# .woodpecker/check.yaml
uses: arc/node-check
with:
  node: 22
  test: npx vitest run --reporter=junit --outputFile=junit.xml
  artifacts: dist
```

| 이름 | 하는 일 | 입력 |
|---|---|---|
| `arc/node-check` | 설치(캐시) → 타입 → lint → 테스트 → 빌드. 없는 스크립트는 건너뛴다. npm·pnpm·yarn 을 잠금 파일로 알아본다 | `node` `setup` `test` `artifacts` |
| `arc/python-check` | 설치(캐시) → lint → pytest, 결과 수집 | `python` `requirements` `lint` `test` |

- `when`·`labels`·`depends_on` 등을 같이 적으면 불러온 값 대신 쓴다.
- 새로 만들 때는 `workflows/<이름>.yaml` 에 `inputs:` 와 `workflow:` 를 쓰고 `{{ inputs.이름 }}` 으로 넣는다. 목록 입력은 목록 자리에 이어 붙는다.
- 화면의 "워크플로 파일"에는 사람이 쓴 원본이 보인다. 없는 이름이나 빠진 필수 입력은 실행 화면에 오류로 나온다.

## 수동 실행 입력 — `inputs`

```yaml
when:
  - event: manual
inputs:
  TARGET:
    description: 어디에 적용할까요
    options: [staging, production]
  DRY_RUN: { type: boolean, default: true }
  NOTE: { description: 남길 말, required: true }
steps:
  - name: run
    image: alpine:3
    commands:
      - echo "$TARGET $DRY_RUN $NOTE"
```

"워크플로 실행" 창이 이 값들을 묻고, 같은 이름의 환경변수로 넘긴다. `type` 은 `string`·`number`·`boolean`·`choice`.
push 처럼 묻지 않는 실행에는 값이 없으므로 `${TARGET:-staging}` 처럼 기본값을 쓴다.

## 정해진 시각의 가벼운 감시 — `pool: monitor`

몇 분마다 도는 확인은 `labels: { pool: monitor }` 로 적는다. 긴 작업을 기다리지 않는 따로 둔 자리다(한 번에 하나, 메모리 512MiB·CPU 1개).
빌드나 테스트는 `pool: linux` 로 둔다. 기록이 많이 쌓이는 저장소는 `arc-hub 환경 변수` 의 `ARC_PRUNE_REPOS` 에 더한다.

## 단계 안에서 쓰는 명령 — `arc`

모든 단계에 들어 있다. 이미지에 설치할 것도, 비밀값도 없다.

| 명령 | 하는 일 |
|---|---|
| `arc cache run --key <키> [--restore-key <앞부분>] --path <경로> -- <명령>` | 되살리고 → 명령 → 성공하면 저장 |
| `arc hash <글롭>...` | 캐시 키에 넣을 해시 |
| `arc artifact upload <이름> <경로>...` / `download <이름> [폴더]` | 빌드 결과·보고서를 실행에 남기고 다른 작업에서 받는다 |
| `arc summary [파일]` | 실행 화면에 마크다운을 남긴다(표준 입력도 된다) |
| `arc test <junit.xml>...` | 테스트 결과. 실패·느림·불안정 테스트를 모아 보여 준다 |
| `arc annotate --level error --file src/a.ts --line 3 <내용>` | 오류 위치를 남긴다 |
| `arc output set 키=값` / `arc output get <워크플로>/<키>` | 작업 사이에 값을 넘긴다 |
| `arc group <제목>` … `arc endgroup` | 로그를 접을 수 있게 묶는다 |

```yaml
commands:
  - arc cache run --key "npm-$(arc hash package-lock.json)" --restore-key npm- --path ~/.npm -- npm ci
  - npm run build && arc artifact upload dist dist
  - echo "### 번들 $(du -sh dist | cut -f1)" | arc summary
```

알아 둘 것
- **캐시**는 같은 키로 한 번만 저장된다. 자기 브랜치 → 대상 브랜치 → 기본 브랜치 순서로 찾고, PR 은 자기 범위에만 쓴다.
  저장소마다 10GB, 14일 동안 안 쓰면 지운다. 하나는 최대 4GB.
- **아티팩트**는 30일(최대 90일) 보관하고 하나는 최대 2GB다. HTML 보고서는 화면에서 바로 열린다.
- 재실행한 실행에서는 원본 실행의 아티팩트와 출력값도 보인다.
- 캐시·요약·주석·테스트 결과를 올리지 못해도 단계는 실패하지 않는다. 아티팩트는 실패한다.
- 비밀값을 요약·출력값·아티팩트에 넣지 않는다. 로그와 달리 가려 주지 않는다.

## 로그에서 저절로 뽑는 오류

실행이 끝나면 로그에서 파일 위치가 있는 오류를 찾아 "오류와 경고"에 모은다: TypeScript, ESLint, Go·GCC 형식, pytest, vitest·jest,
그리고 GitHub 형식의 `::error file=a.ts,line=3::내용`(`warning`·`notice`, `::group::` 도 된다). 단계마다 50개까지다.

## GitHub Actions 와 다른 점

- `actions/*` 같은 JavaScript 액션은 돌지 않는다. 캐시·아티팩트는 `arc` 로, 나머지는 컨테이너 이미지로 바꾼다.
- 재실행은 새 번호로 돌고, 원본과 "시도 1·2…"로 묶여 보인다.
- `concurrency`·`matrix`·`depends_on`·`services` 는 Woodpecker 문법 그대로다.

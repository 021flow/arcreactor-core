# Arcreactor Core

Woodpecker CI에 재사용 워크플로와 수동 입력을 추가하는 Go 라이브러리입니다.
내장 Node.js·Python 워크플로를 YAML로 변환할 때 서버나 데이터베이스가 필요하지 않습니다.

## 설치

Go 1.27 이상과 비공개 저장소 읽기 권한이 필요합니다. GitHub 인증을 설정한 뒤 소비 프로젝트에서 실행합니다.

```sh
GOPRIVATE=github.com/021flow/arcreactor_core go get github.com/021flow/arcreactor_core@main
```

```go
package main

import (
    "fmt"
    "log"

    arc "github.com/021flow/arcreactor_core"
)

func main() {
    yaml, _, err := arc.Expand("check.yaml", "uses: arc/node-check\nwith:\n  node: 24\n")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Print(yaml)
}
```

두 번째 반환값은 수동 실행 입력 목록입니다. 일반 YAML과 파싱에 실패한 파일은 원문 그대로 전달되므로 실행 전 별도로 검증하세요.
변환은 명령을 실행하지 않습니다. 내장 워크플로 실행에는 Linux 에이전트와 arc CLI 및 허브 소켓이 필요합니다.

| 패키지 | 사용처 |
| --- | --- |
| 루트 | Expand, Builtin으로 내장 워크플로 처리 |
| ext | 직접 만든 Library 함수로 확장하거나 Extension을 HTTP 핸들러로 사용 |
| junit | Parse(reader, limit)로 JUnit XML을 테스트별 결과로 변환 |
| store | Open(dir)로 SQLite 및 파일 저장소 열기. 사용 후 Close 호출 |

[워크플로 작성 안내](docs/workflows.md) · [서버와 화면 구성](docs/hub.md)

## 개발

```sh
go test ./...
go vet ./...
go build ./...
docker build -t arc-hub .
```

웹 개발에는 Node.js 24와 package.json에 지정한 pnpm을 사용합니다. web 폴더에서
`pnpm install --frozen-lockfile` 후 [웹 검증 절차](web/README.md)를 따르세요.

현재 비공개 개발판입니다. 자체 코드의 공개 라이선스는 미정입니다.
Woodpecker에서 파생한 웹 코드에는 [Apache-2.0](web/LICENSE)과 [기존 고지](web/NOTICE)가 적용됩니다.

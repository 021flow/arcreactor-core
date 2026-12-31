# arc-hub 구성

서버와 CLI는 선택적으로 빌드할 수 있습니다. Dockerfile은 웹 정적 파일과 두 실행 파일을 한 이미지에 넣습니다.
Woodpecker 서버 및 에이전트는 별도로 준비합니다. 웹은 Woodpecker 3.21.0 기반이며 허브는 Woodpecker SQLite 스키마에 의존합니다.

| 환경 변수 | 기본값 | 용도 |
| --- | --- | --- |
| ARC_ADDR | :8000 | 웹, 프록시, /healthz |
| ARC_EXT_ADDR | :8001 | Woodpecker 설정 확장 전용 내부 주소 |
| ARC_WOODPECKER | http://woodpecker-server:8000 | Woodpecker API |
| ARC_WOODPECKER_DB | /woodpecker/woodpecker.sqlite | 일반 실행에서는 읽기 전용으로 연결 |
| ARC_DATA | /data | 허브 영구 저장소 |
| ARC_WORKFLOWS | /workflows | 재사용 YAML 디렉터리 |
| ARC_WEB | /web | 빌드한 웹 파일 |
| ARC_CLI / ARC_TOOLS | /arc / /tools | 단계에 공유할 CLI 원본과 설치 위치 |
| ARC_SOCKET | /run/arc/hub.sock | 작업 단계와 통신하는 유닉스 소켓 |
| ARC_DOCKER | /run/ci/docker.sock | 단계 컨테이너 확인용 Docker API |

이미지의 UID 1000에 데이터·도구·소켓 폴더 쓰기 권한을 부여합니다.
에이전트는 작업 단계에 도구 폴더를 읽기 전용으로 연결하고 PATH에 추가합니다. 허브 소켓도 같은 경로로 연결합니다.
설정 확장 포트는 Woodpecker 서버만 접근하도록 제한합니다. 작업 단계에 Docker 소켓이나 DB를 전달하지 마세요.
외부 PR은 배포 권한과 서명 키가 없는 격리된 에이전트에서 실행합니다.

기록 정리 모드(-prune)는 Woodpecker DB에 쓰기 권한이 필요합니다.
ARC_PRUNE_REPOS와 ARC_PRUNE_DAYS를 검토하고 백업한 후 별도로 실행하세요.

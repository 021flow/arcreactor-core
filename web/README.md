# arcreactor 화면

Woodpecker CI 3.21.0 의 `web/`(Apache License 2.0, `LICENSE`·`NOTICE`)에서 갈라져 나왔다. 홈·실행 목록·실행·작업·로그·인사이트·테스트·아티팩트·캐시·배포·
에이전트 화면과 공용 모양을 새로 짰고, 설정·관리자 화면은 원본을 고쳐 쓴다. 구조와 반영 방법은 `../docs/hub.md`.

- `src/views/arc`, `src/components/arc`: 새 화면
- `src/lib/arc.ts`: arc-hub API, `src/lib/api`: Woodpecker API(원본)
- 문구: `src/assets/locales/{ko,en}.json`. 빠지거나 남는 문구는 `src/lib/locales.test.ts` 가 잡는다
- 확인: `pnpm run typecheck && pnpm run lint && pnpm run test run && pnpm run build`

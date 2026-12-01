# SAR-WEB-ASTRYX-UI-001-DEV 리뷰 보고

- base: 144a0dec3d7bf7d619b2c9cfe09449a33fec4019
- head: d0c7db9801e5da72736986a810e7d0b9c6e38da6
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-4b5307e6
- reviewer session: a2958368-8734-494d-816f-68ae0440706f (구현 세션과 다름)

## 요약

수정 1 재리뷰다. 앞 리뷰(51b8de8d, reject) 뒤 범위 안 코드 변경은 `f5c9045e` 하나다: `web/src/app.jsx`, 새 `web/src/view.js`, 새 `web/test/view.test.js`, `.fullops/guide/roles/web.md`, QA 보고 이동. 나머지 파일은 51b8de8d와 같아 앞 리뷰 판단을 이어받았다. 51b8de8d..d0c7db98의 `mcp/`·compose 등은 main 병합분이라 이 과제 범위(targets.json) 밖이다.

직접 실행(레포 밖 scratchpad 사본, `git archive d0c7db98 web`):

| 항목 | 결과 |
|---|---|
| `npm ci && npm test` | 11개 통과(새 view.test.js 3개 포함) |
| `npm run build` | 통과 |
| `go test ./internal/relay/ -run TestWebDictionary` | 통과 |

## 발견 사항

1. **high, 해결됨**: 화면 상태가 다음 응답으로 넘어가던 문제(앞 1번). `<Page key={view.n}>`이고 n은 `run`의 요청 번호다. 성공 POST 뒤 redirect GET, popstate, 거절 응답 모두 새 key를 받는다. 페이지 상태는 모두 서버 data에서 시작해 거절 재표시도 템플릿과 같다. 주기적 갱신이 없어 입력 중 재마운트되는 경로는 없다. QA 보고 '수정 1'에 본문·동의·친구 코드가 비워지는 브라우저 확인이 있다.
2. **low, 해결됨**: 잘못된 hash 예외(앞 2번). `hashID`가 빈 값을 돌려 `main`에 포커스한다.
3. **low, 해결됨**: 역할 교훈 줄 깨짐(앞 3번).
4. **low, 새 건**: `web/src/pages/connect.jsx:34-38` `useField`의 `[data]` 재설정 effect는 key 재마운트로 필요 없어졌다. 동작 문제는 없다. 다음에 손댈 때 `useState`로 줄이기를 권한다.

## 못 한 것

- 브라우저 왕복은 직접 하지 않았다(읽기 전용, lite). 구현자 QA 기록과 코드 경로로 판단했다.
- 도착 알림 폼은 fixture 한계로 구현자도 열지 못했다. 같은 `ConsentForm`이고 key가 앱 최상위라 같은 규칙을 따른다.

## 결론

accept. high 0. 남은 low 1건은 병합을 막지 않는다.

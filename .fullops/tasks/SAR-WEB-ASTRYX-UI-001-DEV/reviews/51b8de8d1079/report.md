# SAR-WEB-ASTRYX-UI-001-DEV 리뷰 보고

- base: ac7bee931c04e80c9e8d5308c0ef0f17e8db0e65
- head: 51b8de8d10798c7974025720da4295ee05e836ef
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-e990cbc3
- reviewer session: 617272a5-85d0-49de-ad7d-760c27832f4e (구현 세션과 다름)

## 요약

`web/` Vite+React 앱 22개 화면, `/web/api` 호출 계층, 사전 동기화 시험(`TestWebDictionary`), 언어 fixture 변경, 문서 2곳을 읽었다. 폼 action·hidden 필드(csrf·consent·attempt·generation 등)를 Go 템플릿과 대조했고, 승인/거절 버튼의 name·value가 Astryx Button을 거쳐 FormData submitter로 전달되는 것을 라이브러리 소스로 확인했다. redirect 처리(다른 origin·앱 밖 경로는 전체 이동)와 서버 redirect_uri 제한(https·loopback)을 확인했다.

직접 실행(레포 밖 scratchpad 사본, `git archive 51b8de8d web`):

| 항목 | 결과 |
|---|---|
| `npm ci && npm run build` | 통과. `dist/index.html` 인라인 스크립트 0(module src 1), 산출물 `eval(`·`new Function` 0 |
| `npm test` | 8개 통과 |
| `go test ./internal/relay/ -run TestWebDictionary` | 통과 |
| lock 출처 | resolved 전부 registry.npmjs.org, integrity 220개 |
| `web/dist`·`node_modules` | `.gitignore`(`**/dist/`, `**/node_modules/`)로 제외 |

## 발견 사항

1. **high — 화면 상태가 다음 응답으로 넘어감** (`web/src/app.jsx:128-133`). `Page`를 key 없이 그려 같은 템플릿의 새 응답에서 입력 상태가 남는다. 보내기 성공 뒤 메시지 본문이 남아 새 attempt로 재전송될 수 있고, 대화 A의 본문이 대화 B로 옮겨 간다. 사전 승인·도착 알림·연결 방식·친구 요청의 동의 체크가 성공 뒤에도 켜져 있어 다음 동작이 새 체크 없이 `consent=yes`를 보낸다. `agents.jsx:46` 주석의 "remounts per view"도 틀렸다. 응답마다 번호를 매겨 `<Page key=…>`로 그리면 한 줄로 고쳐진다.
2. **low — 잘못된 hash로 빈 화면** (`web/src/app.jsx:122`). `decodeURIComponent`가 URIError를 던지면 오류 경계가 없어 앱이 빈 화면이 된다.
3. **low — 역할 교훈 줄 깨짐** (`.fullops/guide/roles/web.md:18-19`). `newline='\n'`이 실제 줄바꿈으로 들어갔다.

확인했지만 문제 아님: 원격 동의 이름 칸은 `isRequired`가 `aria-required`만 붙여 취소 버튼이 막히지 않는다(템플릿 `formnovalidate`와 같은 효과). 승인 화면 `location.pathname` action은 서버 경로 `/home/gates/{id}`와 맞는다.

## 못 한 것

- 브라우저 실행·POST 왕복은 하지 않았다(읽기 전용 리뷰, lite). 1번은 React 재조정 규칙과 서버 303 대상(`conversationURL`, `/home/agents` 등)으로 판단했다.
- 빌드된 테마 5개 파일은 생성물이라 열지 않았다. 원본 `knowslink.mjs`를 봤다.
- 접근성 수치·시각 검수는 WIRE 뒤 designer 몫이다.

## 결론

reject. high 1건(1번)을 고친 뒤 같은 화면 POST 뒤 입력이 비워지는지 확인 하나를 더해 다시 리뷰받는다. low 2건은 같은 재작업에서 함께 고치기를 권한다.

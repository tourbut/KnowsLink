---
title: SAR-WEB-ASTRYX-WIRE-001-DEV 검증 보고
status: draft
updated: 2026-12-02
owner: web
summary: React 앱 embed 서빙·Dockerfile Node 단계·앱 CSP·/web/api 오류 코드 확정·boundedHTTP 이동·코드 분할 검증
---

# SAR-WEB-ASTRYX-WIRE-001-DEV 검증 보고

## 변경

- Dockerfile: `node:24.23.0-alpine@sha256:da569d43…` 단계에서 `npm ci && npm run build`. Go 단계가 `web/dist`를 받아 relay를 `-tags webui`로 빌드한다. `.dockerignore`에 `web/` 빌드 입력만 더했다.
- Go embed: 새 패키지 `web/`(`embed.go`는 `webui` 태그, `noembed.go`는 태그 없음). 로컬 `go build`·`go test`는 `web/dist` 없이 된다. 이유: 산출물을 커밋하지 않고, Go만 고치는 역할이 Node 빌드에 묶이지 않게 하려는 것이다. 태그 없는 바이너리에서 앱을 켜면 기동이 실패한다(조용히 템플릿으로 떨어지지 않는다).
- 서빙(`internal/relay/web_ui.go`): `KNOWSLINK_WEB_UI=1`일 때 GET·HEAD 화면 경로(`webAPIPath`)는 `index.html`(no-cache), `/assets/*`는 1년 immutable, 없는 파일은 404 no-store. 정적 파일은 admission 밖이다(상태를 읽지 않음, 청크 여러 개가 요청 예산을 쓰지 않게).
- `/web/api`: 본문 수신·JSON→폼 변환(`webBody`)과 열린 경로 밖 404를 `boundedHTTP` 안으로 옮겼다(API 리뷰 low). 변환이 admission 전 본문 수신 단계에서 일어나므로 cleanup 분류(로그아웃·거절 등)도 폼과 같다.
- 오류 코드 확정: 키는 내부 API와 같은 `{error:{code,message,data}}`. `code`는 서버 사유 문자열(내부 API의 `data.reason` 값)이다. `writeJSON`의 JSON 거절은 이제 그 `error` 값을 코드로 넘긴다. 예: 본문 수신 실패가 `invalid_input`이 아니라 `invalid_json`.
- web: 화면 묶음(start·connect·agents·talk)별 코드 분할. 새 화면 청크를 받는 동안 이전 화면을 유지한다. 이름 80, routine URL 200, key 512, 영수증 ID 128 `maxLength` 전달(Astryx `TextInput`은 원래 넘긴다. UI 보고의 '못 넘긴다'는 틀렸다). Astryx Layer의 인라인 `<style>`을 constructed stylesheet로 바꿨다(`layer-rules.js`). 세션 만료는 `/?n=expired`로 간다.

## 설정 키·롤백

- `KNOWSLINK_WEB_UI`: 비움·`0` = 템플릿(기본), `1` = 새 앱, 그 밖의 값은 기동 실패. 기동 로그 `web app=true|false`.
- 롤백: 값을 비우거나 `0`으로 바꾸고 relay를 다시 만든다. 템플릿 경로는 지우지 않았다.
- `compose.yaml`은 이 키를 아직 넘기지 않는다(compose 변경은 범위 밖). 켜는 배포에서 ops가 한 줄 더한다(D12).

## CSP 원문(로컬 Docker, `curl -sI /home/agents`)

- 새 앱(`KNOWSLINK_WEB_UI=1`): `default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'`
- 템플릿(`KNOWSLINK_WEB_UI=0`, 변경 없음): `default-src 'none'; style-src 'unsafe-inline'; form-action 'self' https://accounts.google.com; frame-ancestors 'none'; base-uri 'none'`

## 검사

| 항목 | 결과 |
|---|---|
| `npm ci && npm run build && npm test` (cwd `web/`) | 통과. 14개 통과(새 `pages.test.js`: 이름표가 각 묶음의 `pages` 키와 같음) |
| 첫 화면 JS | 1,096.77 kB(gzip 346.04) → 824.40 kB(gzip 260.64). 묶음 청크 start 13.9·connect 12.7·agents 23.5·talk 39.0 kB |
| `go test ./internal/relay/ ./cmd/relay/` | ok. 새 `TestWebUI`(셸·자산·404·다른 경로 위임), `TestWebUISetting`(`-tags webui`로도 통과) |
| `go test -tags integration ./internal/relay/ ./cmd/relay/` (Postgres 17·Redis 8 컨테이너) | ok(113s). `TestWebAPIPostgres`에 실제 스택의 404·본문 오류가 admission을 지나 공용 헤더를 다는지 더함 |
| `docker build` | 통과. 런타임 이미지 87.4MB(base `855702d6`) → 89.6MB |
| `go vet`(기본·`webui` 태그), gofmt | 통과 |

## 로컬 Docker 기동 확인(ego-browser)

- 같은 이미지로 relay 두 개(켬 18080, 끔 18081), Postgres·Redis·메일 싱크 컨테이너.
- 켬: 랜딩(ko→English 전환, `lang=en`), `/remote/consent/none`, `/connect/none`, `/auth/verify` 열림. 언어 선택 팝오버 열기 포함 CSP 위반 0(`securitypolicyviolation` 수집).
- 처음 확인에서 `style-src-elem inline` 위반 1건(Astryx `astryx-layer-slide-rules`)을 찾아 고쳤고, 다시 확인해 0건.
- POST 왕복: 이메일 로그인 폼 제출 → `/web/api/auth/start` → 서버 거절 문구('확인 메일을 보내지 못했습니다…')가 같은 화면에 표시. 메일 싱크가 TLS가 없어 relay가 발송을 거절한 것이고, 그래서 로그인 뒤 화면(내 에이전트 등)의 POST는 이번에 확인하지 못했다. 로그인 뒤 경로는 integration 시험이 덮는다.
- 세션 없이 `/home/friends` → `/?n=expired` 랜딩(템플릿과 같음). 확인 중 찾은 차이를 고친 것이다(전에는 앱 오류 화면).
- 끔: `/home/agents` 303, 랜딩에 `<script>` 0개, 템플릿 CSP.
- 이번에 만든 컨테이너·망·이미지(`kl-wire-*`, `python:3.13-alpine`, `node:24-alpine`)는 확인 뒤 지웠다.

## 못 한 것

- 로그인한 회원 화면의 키보드 순회·스크린리더·청크 로딩 체감. designer 시각 검수와 보안 리뷰는 lead가 배정한다.
- Vite 500kB 경고는 남는다. 남은 첫 청크는 react-dom과 모든 화면이 쓰는 Astryx 셸(테마, 화면 모드 Selector의 팝오버)이다. 셸을 바꾸지 않고는 더 줄이기 어렵다.
- 재배포 직후 열려 있던 탭이 사라진 청크를 요청하면 연결 실패 화면이 나오고, 새로고침하면 된다.

## 스스로 정한 선택(되돌리기)

- 설정 키 이름 `KNOWSLINK_WEB_UI`, 값 `1`/`0`/비움. `cmd/relay/main.go`의 `webUI`.
- 빌드 태그 방식 embed. 되돌리려면 `web/noembed.go`를 지우고 `embed.go`의 태그를 빼면 된다(그때는 로컬 빌드에도 `web/dist`가 필요).
- 정적 파일은 admission 밖. 되돌리려면 `Handler()`에서 `s.webUI(bounded)` 대신 bounded 안쪽으로 옮긴다.
- 오류 `code`는 문자열 유지(내부 API의 숫자 JSON-RPC 코드는 쓰지 않음).
- Astryx Layer 규칙은 constructed stylesheet(`web/src/layer-rules.js`, 패키지 exports 밖 파일을 import하므로 Astryx 올릴 때 다시 확인).

## 크기(SIZE-001·002)

- 추가 415줄로 상한 400을 넘었다. 이 보고(약 80줄)와 D05·D12·intent(약 30줄), 시험(약 80줄)을 빼면 코드는 Go 약 150줄·web 약 70줄이고 예상(Go 200~400줄) 안이다. Dockerfile·Go·web이 한 설정 키로 같이 켜져야 해서 나누지 않았다.
- `capacity.go`가 297→304줄로 상한 300을 넘었다. API 본문 분기 7줄이다. 파일 분할은 dev 소유 파일이라 하지 않았다.

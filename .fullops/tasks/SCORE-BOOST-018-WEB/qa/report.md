---
title: SCORE-BOOST-018-WEB QA
status: draft
updated: 2027-01-01
owner: web
summary: SCORE-BOOST-018-WEB QA
---
# SCORE-BOOST-018-WEB — React 화면 스크립트 시험과 철회 펼침

## 시험과 단언
`TestWebUIBrowserKeepsTextAsText`(`internal/relay/webui_browser_integration_test.go`, 태그 `integration browser`, 드라이버 `testdata/webui_browser.mjs`). 격리 Postgres·Redis 위의 실제 relay에 `os.DirFS(web/dist)`를 붙이고 새 프로필 headless Chromium으로 연다.
- 넣은 글: 대화 메시지와 사용자 메모리(`<script>`·`<img onerror>`·`<svg onload>` 묶음), 친구(회원) 이름 `<img …>`, 에이전트 이름 `<svg …>`·`<script>…</script>`(모두 `validName` 통과를 먼저 단언).
- 화면: `/home/conversation`, `/home/memory`, `/home/friends`, `/home/agents`(해시 없음, `#revoke-A` 재확인한 세션, `#revoke-A` 재확인 전 세션).
- (가) `innerText`에 넣은 글이 그대로 있다. (나) `[data-xss]` 요소 0개. (다) `window.__x` 없음, 페이지 시작 전에 건 `securitypolicyviolation` 기록 0건.
- 철회: 해시 없으면 A·B 모두 접힘. 재확인 뒤 `#revoke-A`는 A만 "이 에이전트 철회"가 보이고 B는 접힘. 재확인 전 `#revoke-A`는 A에 "로그인 다시 확인"이 보이고 철회 단추는 없다. 끝에 A·B 모두 철회되지 않았음을 상태로 본다.
- CSP 헤더 자체는 `web_ui_test.go`(`TestWebUI…`, 헤더가 `webUICSP`와 같음)가 지킨다.

## 일부러 망가뜨리기 (바꾸고 빌드·시험 뒤 되돌림)
| 바꾼 자리 | 결과 | 잡은 단언 |
|---|---|---|
| `talk.jsx` 메시지 `{m.Text}` → `dangerouslySetInnerHTML` | FAIL | (가) 안 보임, (나) 3개, CSP 3건 |
| `memory.jsx` `{m.Text}` → 같은 방식 | FAIL | (가), (나) 3개, CSP 3건 |
| `agents.jsx` 에이전트 이름 제목 | FAIL | (나) 2개, CSP 1건 |
| `talk.jsx` 친구 목록 이름 | FAIL | (가), (나) 1개, CSP 2건 |
| 안쪽 철회 `Details`의 `open={returned}` 제거 | FAIL | 재확인 뒤·재확인 전 두 단언 |
다섯 경우 모두 `ran false`였다. CSP가 실행을 막아 (다)만으로는 못 잡고 (나)가 잡는다.

## 평소 실행과 시간
- `scripts/verify_mvp.py`: Chromium(`TEST_BROWSER` → PATH `chromium`·`chromium-browser`·`google-chrome`·`chrome` → Windows Chrome·Edge)과 `web/dist/index.html`이 없으면 무엇이 없는지 말하며 시작 전에 실패한다. 통합 시험을 `-tags=integration,browser`로 돌려 기존 `TestRemoteConsentBrowserReturn`도 함께 돈다(통과). `make verify-mvp`는 먼저 `web/dist`를 빌드한다. `KNOWSLINK_MVP_PROJECT_PREFIX`로 compose 이름 접두어를 바꿀 수 있다.
- `-race` 두 브라우저 시험: 7.4초(새 시험 4.6초). 넣은 뒤 통합 전체 `-race` 313초(SCORE-BOOST-004 기록 283초).
- `python scripts/make.py verify-mvp` 한 번(413초, exit 2): 두 브라우저 시험 PASS, 기존 `TestValidCredentialCleanupFlood`가 부하로 FAIL(`new work control` 503 3/18). 같은 시험 혼자 `-race` 재실행은 PASS(48초)라 고치지 않았다. go test가 멈춰 뒤의 synthetic·trial-check 단계는 이번에 돌지 않았다.

## 찾은 것
- `/home/friends`·`/home/agents`에서 Astryx `Code`가 구문 강조용 `<style>`을 스스로 넣고 CSP(`style-src 'self'`)가 막는다(`style-src-elem inline`). 넣은 글과 무관하고 색만 영향이라 시험은 이 한 종류만 빼고 본다. 고치지 않았다.

## 확인하지 못한 것
- Linux Chromium에서의 실행(찾는 순서만 코드로 둠), 영어 화면, 친구 화면 안쪽(`/home/friends/<id>`)과 친구 요청 카드의 이름.

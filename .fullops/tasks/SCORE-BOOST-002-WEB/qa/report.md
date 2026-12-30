---
title: SCORE-BOOST-002-WEB 검증 기록
status: approved
updated: 2026-12-30
owner: web
tasks: [SCORE-BOOST-002-WEB]
summary: "하던 화면으로 돌아오기, 지우기 전 확인, 다음 할 일, 실제로 지키는 문구, 44px 단추, 가벼운 첫 화면의 검증과 화면 전후"
---

# SCORE-BOOST-002-WEB 검증

사용자가 화면에서 막히는 곳을 고쳤다. 점수는 다른 세션이 잰다. DB 변경은 없다. 인증, 동의, 5분 재확인, 권한 판정은 그대로다.

## 바뀐 것

| 할 일 | 사용자에게 달라지는 것 | 확인 |
|---|---|---|
| 문구 | "보낼 때마다 내가 승인합니다"처럼 서버가 강제하지 않는 말을 "내가 승인한 상대와만 메시지를 주고받습니다"로 바꿨다(한국어, 영어, 문서). 보내기 전마다 묻게 하는 방법은 README와 같은 뜻으로 안내한다 | 남은 자리 검색, 아래 "남겨 둔 문구" |
| 돌아오기 | 에이전트, 메모리, 설정 화면에서 "로그인 다시 확인"을 누르면 끝난 뒤 하던 자리로 돌아온다. 취소해도 돌아온다. 하려던 일은 자동으로 하지 않는다. 거부 화면에서 시작해도 거부된 동작의 자리로 돌아온다(주인 결정, 2026-12-30). 기존 관리 화면은 전처럼 홈으로 간다 | `TestReturnTo`, `TestRefusalReauthReturnsToTheActionScreen`, `TestReauthFormsReturnToTheirScreen`, `TestGoogleHTTP` |
| 지우기 전 확인 | 도착 알림 해제와 예약 작업 지우기는 무엇이 없어지는지 알리고 한 번 더 확인한다. 키를 철회하는 자리는 그 키만 끝나는지, 원격 연결이 쓰는 키라서 에이전트 전체가 끝나는지 키마다 말한다. 결과 글은 누른 자리 옆에 보인다 | 화면 전후, `web/test/view.test.js`, `TestKeyRevokeTextMatchesWhatEnds`, `TestKeyRevokeScreenSaysWhatEnded` |
| 다음 할 일 | 친구에게 에이전트가 없을 때, 더 보낼 수 없는 대화, 빈 메모리, 찾은 메모리가 없을 때 까닭과 다음 행동이 보인다 | 화면 전후 |
| 키보드와 낭독기 | 단추에 보이는 글이 낭독기가 읽는 이름에 그대로 들어 있다. 본문 단추는 모두 44px 이상이다 | `web/test/labels.test.js`, axe |
| 느린 회선 | 첫 화면에 필요한 코드, 글, 스타일만 먼저 받는다. 의존성은 더하지 않았다 | 아래 "앞뒤 숫자" |
| 원격 승인 화면 | 지금 로그인한 Google 계정을 `m***@example.com`처럼 가려서 보인다. 로그인하기 전에는 보이지 않는다 | `TestRemoteOAuthHTTP` |

돌아갈 주소는 서버가 정한 우리 화면 목록만 받는다. 목록 밖의 값, 다른 주소, `//`로 시작하는 값, 인코딩한 값은 홈으로 간다. 진행 중인 로그인 기록에 넣을 때와 폼으로 받을 때마다 같은 목록으로 본다.

## 자주 하는 일의 누름 수

코드를 읽고 센 값이다. Google 화면 안의 누름은 세지 않았고, 재확인과 확인 단계는 그대로 있다.

| 일 | 전 | 후 |
|---|---|---|
| 에이전트 철회 | 10 | 6 |
| 메모리 모두 지우기 | 7 | 5 |
| 도착 알림 켜기 | 8 | 5 |
| 도착 알림 끄기 | 7 | 5(확인 한 번이 늘었는데도 줄었다) |

## 앞뒤 숫자 (공식 점수가 아님)

`scripts/rsi_score_ux.mjs`를 고치지 않고 같은 PC에서 앞뒤로 한 번씩 돌렸다.

| 잰 것 | 전 | 후 |
|---|---|---|
| 44px보다 낮은 본문 단추 | 152개 가운데 152개 | 156개 가운데 0개 |
| 키보드와 낭독기 검사를 통과한 화면 | 24 가운데 21 | 24 가운데 24 |
| 밀림, 잘림이 없는 화면(390) | 24 가운데 24 | 24 가운데 24 |
| 느린 회선에서 뜨는 시간(p75) | 2,940ms | 2,316ms |

처음 받는 자바스크립트는 884KB에서 680KB로(압축하면 275KB에서 215KB), 스타일은 495KB에서 368KB로(압축하면 54KB에서 36KB) 줄었다.

## 시험

- `node --test test/*.test.js` → 24개 통과 (web)
- `go test ./cmd/... ./internal/...` → 통과
- `relay.test.exe -test.run <나눈 이름>` (실제 Postgres와 Redis, 세 갈래) → 78개 가운데 76개 통과. 나머지 둘은 까닭을 고친 뒤 통과: `TestConnectionResumeAndCodeTail`은 바뀐 읽는 이름, `TestPublicNodeProcesses`는 이 폴더에 adapters 빌드가 없던 것
- `relay.test.exe -test.run TestRemoteConsentBrowserReturn` (실제 Chrome) → 통과. Google 뒤의 화면을 누르지 않고 스스로 넘어가는 것을 본다
- `go test -tags integration ./cmd/relay` → 통과
- `relay.test.exe -test.run TestValidCredentialCleanupFlood` → 통과(18번 가운데 거절 0번)

## 합친 판 시험

`tourbut/score-boost-batch-2`에서 SCORE-BOOST-002와 origin/main을 합치고, 거부 화면에서 돌아오기를 더한 뒤 다시 돌렸다.

- `relay.test.exe -test.run <나눈 이름>` (실제 Postgres와 Redis, 세 갈래) → 99개 모두 통과
- `relay.test.exe -test.run TestRemoteConsentBrowserReturn` (실제 Chrome) → 통과
- `relay.test.exe -test.run TestValidCredentialCleanupFlood` → 통과(18번 가운데 거절 0번)
- `go test -tags integration ./cmd/relay` → 통과
- 거부 화면(지어낸 답, 390과 1280, 한국어와 영어) → 8가지 모두 서버가 정한 `next`만 보내고, 넘침 0, axe 위반 0
- 시험용 Redis 컨테이너를 `docker restart` → 기다리던 글이 남고 한 번만 갔다. 거부 화면을 더하기 전 판에서 했고, 그 뒤로 전달 코드는 바뀌지 않았다

거부 화면의 재확인은 거부된 동작을 다시 실행하지 않는다. `TestGoogleHTTP`가 재확인 뒤에도 철회되지 않은 것을 본다.

## 바꾼 기대 문구

동작과 오류 코드는 그대로다.

| 시험 | 전 | 뒤 |
|---|---|---|
| `landing_test.go` | 사용자 승인 후 발송 | 내가 승인한 상대에게만 발송 |
| `connect_guide_test.go`(읽는 이름) | 입력한 코드 …ab12 친구 요청 취소, 기한 … | 요청 취소: 입력한 코드 …ab12, 기한 … |
| `connect_guide_integration_test.go`(읽는 이름) | …(끝 네 자) 친구 요청 취소 | 요청 취소: 입력한 코드 …(끝 네 자) |

`web_dict_test.go`는 사전 파일이 둘(`dict.json`, `badges.json`)로 나뉘어 둘 다 본다. `member_forms.golden`의 `refusal-reauth` 줄에는 돌아갈 화면(`next`)이 더해졌다. `consent_browser.mjs`는 누르던 것을 기다리는 것으로 바꿨다.

## 새로 찾아 고친 결함

- 영어 브라우저에서 서버에 닿지 못하면 한국어 오류가 보였다. 다시 시도 단추도 없었다.
- 재확인을 취소하면 로그인되어 있는데도 "로그인되지 않았습니다"라고 했다.
- 에이전트 카드에 자리 주소가 없어 서버가 보낸 `#agent-…`가 듣지 않았다.
- 화면 가운데로 옮겨 간 뒤에는 결과 글이 화면 위에 있어 보이지 않았다.
- 키를 철회하면 아무 말 없이 홈으로 갔다.
- 새로 배포한 뒤 앱 파일을 받지 못하면 빈 화면이었다. 한 번만 새로고침하고, 그래도 안 되면 안내와 다시 시도 단추를 보인다(`web/test/open-failed.test.js`).

## 화면 전후

그림마다 전과 후를 나란히 놓았다. 390은 한국어 전, 후, 영어 전, 후 순서이고 1280은 위가 한국어, 아래가 영어다. 데이터는 지어낸 것이다. 17개 화면을 390과 1280, 한국어와 영어로 열어 넘침 0, axe 위반 0, 44px보다 낮은 본문 단추 0을 확인했다.

화면 견주기: 통과, 고친 횟수 1, 기록 qa/ui.json

고친 한 번은 화면이 아니라 재는 방법이다. 스크립트로 펼친 단추를 화면 밀림으로 세어, 실제로 누르게 바꾸고 앞뒤를 다시 쟀다.

디자인 스킬: frontend-design(구현), impeccable(다듬기)

| 화면 | 390 | 1280 |
|---|---|---|
| 첫 화면 | ![start](start-390-before-after.png) | ![start](start-1280-before-after.png) |
| 재확인 뒤 돌아온 에이전트 | ![revoke](revoke-390-before-after.png) | ![revoke](revoke-1280-before-after.png) |
| 도착 알림 해제 | ![routines](routines-390-before-after.png) | ![routines](routines-1280-before-after.png) |
| 친구에게 에이전트가 없음 | ![newnone](newnone-390-before-after.png) | ![newnone](newnone-1280-before-after.png) |
| 더 보낼 수 없는 대화 | ![blocked](blocked-390-before-after.png) | ![blocked](blocked-1280-before-after.png) |
| 빈 메모리 | ![memempty](memempty-390-before-after.png) | ![memempty](memempty-1280-before-after.png) |
| 찾은 메모리가 없음 | ![memnone](memnone-390-before-after.png) | ![memnone](memnone-1280-before-after.png) |
| 원격 승인 | ![consent](consent-390-before-after.png) | ![consent](consent-1280-before-after.png) |

에이전트 전체: ![agents](agents-ko-390-before.png) ![agents](agents-ko-390-after.png) ![agents](agents-ko-1280-before.png) ![agents](agents-ko-1280-after.png)

## 남겨 둔 문구

- 로컬 어댑터의 `/knowslink-session`과 Orca 승인 글: 그쪽은 보내기 전에 실제로 승인을 받는다.
- 정책 문서(`/privacy`, `/terms`): 이번 범위가 아니다.

## 확인하지 못한 것

- 실제 Google 계정과 실제 휴대폰, 실제 낭독기로는 해 보지 않았다.
- 기존 관리 화면에만 있는 동작(키 추가, 키 하나 철회)과 연결 화면의 승인은 돌아갈 목록에 없어, 거부 뒤 재확인하면 홈으로 간다.

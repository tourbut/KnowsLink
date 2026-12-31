---
title: SCORE-BOOST-004-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [SCORE-BOOST-004-DEV]
summary: 옛 합성 확인의 문구를 지금 화면에 맞추고 셋째 묶음 리뷰의 low와 nit을 고친다
---

# SCORE-BOOST-004-DEV 검증 보고

기준 `29b2cdbe`. 구현 커밋 `9a7a9182`. 통합 시험은 이 PC의 격리 컨테이너 `kl-score4-pg`(postgres:17-alpine, migration 적용)와 `kl-score4-redis`(redis:8.10.2-alpine)로, 합성 확인은 compose 프로젝트 `kl-score4-mvp`로 돌렸다. 끝난 뒤 이름을 지정해 치웠다. 로그는 `D:/workspace/KnowsLink/.devtools/score-boost-004/`에 있다.

## 1. 합성 확인의 화면 단언 (synthetic.ts)

- 원인: 옛 단언이 본 셋 가운데 `granularity_min`과 `disclosure policy absent`는 '기술 상세'에 아직 있었다. `pending`만 화면에서 빠졌다. 상태 배지가 이제 사람 말 "대기"로 그리기 때문이다. `--seed` 없는 실행의 `knowslink_pull_once` isError는 따로 있는 실패가 아니었다. main이 단언에서 멈춘 뒤 기다리던 promise가 낸 뒤따른 실패다. 단언을 고치자 함께 사라졌다.
- 바꾼 것: 단언 하나를 셋으로 나눴다. 셋 모두 지금 화면의 말로 본다.
  - 요청 유형과 시간 단위: `<dt>요청 유형</dt><dd>일정 가능 시간 확인</dd>`, `<dt>시간 단위</dt><dd>30분</dd>`
  - 대기 중: `상태` 칸의 배지가 `대기`
  - 공개 정책 없음: "가능 시간 공개 정책이 없어 승인해도 상대에게 가능 시간이 공개되지 않습니다."
- 결과: 고치기 전에는 그냥 실행이 실패했다. 고친 뒤 그냥 실행(`PASS: … owner approve and denied result; no effects`)과 `--seed` 실행 모두 종료 코드 0이다. 승인한 뒤 거절 결과(`denied`)까지 끝까지 간다.
- 화면에서 빼면 실패하는지: `gateScopes["schedule.query"]`를 비우고 relay를 다시 빌드해 돌렸다. "gate page lacks the absent disclosure policy"로 실패했고, 되돌렸다. 나머지 둘은 저장한 실제 화면 HTML에서 한 가지씩 바꿔 봤다(`check.mjs`). 시간 단위를 빼거나 요청 유형을 바꾸면 첫 단언만, 상태를 `만료`로 바꾸면 둘째 단언만 실패한다.
- 기대 값 변경: 위 단언 셋. 할 일 1이 허락한 범위다.

## 2. 키 교체도 옛 내려받기 주소를 끝낸다 (connections.go)

- `f.Link`를 비우는 반복을 `rekey`에서 `rotateLocal` 끝으로 옮겼다. `rekey`는 `rotateLocal`을 부르므로 이어 쓰기 동작은 그대로다. 주소에는 키가 적혀 있지 않아서, 남은 원격 설치가 받아 둔 주소도 함께 끝난다. 그 설치는 다시 받으면 새 주소를 받는다.
- 시험: `TestRotateEndsOldDownloadAddress`를 새로 만들었다. `TestReattachEndsOldDownloadAddress`와 본문(`endsOldDownloadAddress`)을 함께 쓴다. 둘 다 통과한다. 고치기 전 코드에서는 새 시험이 "the old connection's address still works"로 실패한다.

## 3. connectNext는 연결 길에만 (device.go)

- `errorBody`에서 설명을 뺐다. 설명은 이제 `connectionResponse`가 붙인다. 이 함수를 쓰는 곳은 `/v1/connect/*`와 회원 연결 API뿐이다. `/v1/send`와 `/v1/agents`는 `respond`로 나가므로 코드만 남는다.
- 시험: `TestNonConnectRefusalHasNoConnectAdvice`(새로 만듦)는 `/v1/send`의 서명 실패와 owner API의 agent ID 중복이 `{"error": 코드}` 한 항목뿐인지 본다. 연결 길에 설명이 붙는지는 기존 `TestConnectJSONRefusalSaysCauseAndNextStep`과 통합 `TestConnectRefusalRecoveryHTTP`가 그대로 본다. 셋 모두 통과한다. 옛 동작으로 되돌리면 새 시험이 실패한다.

## 4. held 문구를 까닭에 맞춘다 (remote_auth.go, human.go, connect.jsx, 사전)

- `friendsFull`은 이제 까닭을 돌려준다: `"mine"`(내 대기 요청이 10건 이상), `"service"`(서비스 전체 active 400건 이상 또는 pending 200건 이상), 없으면 `""`. 둘 다 해당하면 `mine`을 먼저 돌려준다. 내가 풀 수 있는 쪽이기 때문이다. 동의 화면은 `held`와 `held-service`로 나눈다. 두 경우 모두 meta refresh가 없다. 웹 앱도 같다.
- 까닭은 둘 다 상대와 상관없다. 그래서 코드마다 다른 답이 생기지 않는다.
- 문장(ko / en):
  - 내 요청 상한: "친구 요청은 보내지 않았습니다. 수락을 기다리는 내 요청이 상한에 닿았습니다. 친구 화면에서 보낸 요청을 정리한 뒤 다시 보내세요." / "The friend request was not sent: your own requests waiting for acceptance have reached the limit. Tidy up your sent requests on the Friends screen, then send it again."
  - 서비스 전체 상한: "친구 요청은 보내지 않았습니다. 지금은 서비스 전체의 친구 수나 수락을 기다리는 요청이 상한에 닿아 새 요청을 보낼 수 없습니다. 나중에 친구 화면에서 다시 보내세요." / "The friend request was not sent: friends or requests waiting for acceptance across the service have reached the limit, so no new request can be sent right now. Send it again later from the Friends screen."
  - 지운 문장: "…수락을 기다리는 요청이 많거나 친구 수가 상한에 닿았습니다. 친구 화면에서 보낸 요청을 정리한 뒤 다시 보내세요."
- 기대 값 변경: 없다. 기존 시험은 앞 문장 "친구 요청은 보내지 않았습니다."만 보고, 그 문장은 그대로다. 시험은 더하기만 했다.
- 시험: `TestRemoteConsentFriendAskHTTP/full_requests_still_connect_and_say_so`는 이제 내 요청 문장이 있고 서비스 문장과 refresh는 없는지까지 본다. `…/a_full_service_still_connects_and_says_to_try_later`(새로 만듦)는 다른 사람들의 대기 요청 200건을 넣은 경우다. 서비스 문장만 나오는지, 요청 0건인지, 연결이 되는지 본다. 둘 다 통과한다.

## 5. 한 줄 명령 안내 (mcp-guide.jsx, README 두 곳)

- 실제 확인: Orca 실제 git-bash 터미널, 빈 `CLAUDE_CONFIG_DIR`(`.devtools/score-boost-004/cfg-bash`), Claude Code 2.1.358, 닿지 않는 로컬 주소 `http://127.0.0.1:9/mcp`로 돌렸다.
  - 처음 add는 종료 코드 0이다.
  - 같은 한 줄을 다시 돌리면 add가 `✘ MCP server knowslink already exists in user config`(종료 코드 1)를 낸다. 그래도 `claude mcp login knowslink`이 `Starting authentication…`으로 이어지고, 줄 끝까지 간다.
  - login이 실패하면(ECONNREFUSED, 종료 코드 1) `claude mcp login knowslink`를 다시 돌릴 수 있고, 다시 인증을 시작한다.
- 안내 단계: 옛 "로그인이 열리지 않았을 때만 /mcp…"를 두 단계로 바꿨다.
  - (a) 이미 등록했으면 add가 already exists 오류를 내도 로그인으로 넘어간다.
  - (b) 로그인 창을 닫았거나 실패했으면 터미널에서 `claude mcp login knowslink`를 다시 실행한다. 아직 기다리고 있으면 먼저 Ctrl+C를 누른다. 이미 열린 Claude Code에서는 `/mcp`로 로그인해도 된다.
  - Go 영어 표(`i18n_en_member.go`)도 바꿨고, `dict.json`은 `KL_WEB_DICT=write`로 다시 만들었다. README.md와 README.en.md에는 명령 아래에 같은 뜻의 한 문장을 더했다.
- 확인하지 못한 것: 로그인 창을 닫았을 때 `claude mcp login`이 기다리는지, 아니면 스스로 끝나는지. 로컬에서 OAuth를 끝까지 하는 relay가 필요해서 보지 못했다. 그래서 안내는 "아직 기다리고 있으면 Ctrl+C"로 조건을 걸어 썼다. zsh와 PowerShell에서 이번 두 경우도 돌리지 않았다. 앞 과제에서 세 셸 모두 `;` 줄이 끝까지 가는 것은 확인했다.

## 6. 보이지 않는 서식 문자 (core.ts)

- 설명을 받는 조건이 `[^\p{Cc}]`에서 `[^\p{Cc}\p{Cf}]`로 바뀌었다.
- failure-reasons.test.ts에 U+202E(방향 바꾸기)와 U+200B(폭 없는 공백) 경우를 더했다. 둘 다 설명이 붙지 않아야 한다. `\p{Cf}`를 빼면 `a\u202eb` 경우가 실패하는 것을 확인했고, 되돌렸다.

## 7. 동의 화면의 답 비교 (remote_friend_ask_integration_test.go)

- 비교하는 코드가 둘에서 넷이 됐다: 있는 코드, 없는 코드, 내 코드(`fixture-code-ask-mine`), 나를 막은 사람의 코드. 나를 막은 사람은 그 사람 쪽에 `BlockA`가 켜진 행으로 만들었다. `human.go`의 block과 같은 모양이다. 네 답의 HTML은 일회용 code만 빼고 같고, 시험은 통과한다.

## 8. CSRF와 다른 audience의 대조 (authz_http_integration_test.go)

- `TestAuthzHTTPCSRFApproval`: 세 번 거절한 뒤, 같은 세션·같은 csrf·`Sec-Fetch-Site: same-origin`으로 보내면 200 "앱으로 돌아가는 중"이 나오는지 본다. 요청이 쓰이고 code가 하나 생기는지도 본다.
- `TestAuthzHTTPTokenForAnotherAudience`: 다른 origin 서버(`https://foreign.example`)가 자기 audience로 만든 토큰은 200으로 받는지 본다.
- 둘 다 통과한다.

## 확인 명령

| 명령 | 결과 |
|---|---|
| `python3 scripts/make.py lint` | 0. 처음에는 eslint `no-control-regex`로 실패했다. 시험의 정규식을 `includes`로 바꿨다 |
| `go test ./internal/relay/ -count=1` | ok |
| `npm test --prefix adapters` | 0. 변이 실행 때 `connect-simple.test.js`가 한 번 실패했다(37초, 상태 `failed`, 이번 변경과 관련 없는 시간 의존 시험). 원래 코드로 두 번 돌려 두 번 모두 통과했다 |
| `node --test web/test/*.test.js` | 26/26 통과 |
| 통합 `TestAuthzHTTP(CSRFApproval\|TokenForAnotherAudience)`, `TestRemoteConsentFriendAskHTTP`, `TestConnectRefusalRecoveryHTTP` | 통과 |
| `node adapters/dist/synthetic.js <relay>`, `… --seed` | 둘 다 0 |
| `python3 scripts/make.py verify-mvp` (9a7a9182) | 0. 통합 전체 -race `ok` 283초, FAIL 0. synthetic 그냥·`--seed`와 trial-check 모두 exit 0. 남은 `knowslink-mvp-8b3244b494-*` 이미지는 이름으로 지웠다 |

## 낮추지 않은 조건

- 할 일 1 말고 기존 시험의 기대 값은 바꾸지 않았다. 할 일 4와 5의 문구는 기대 값이 아닌 문장만 바꿨다.
- 친구 요청의 보안 조건은 그대로다: 네 코드의 답이 같다. 새로 나눈 까닭(내 것, 서비스 전체)은 상대와 상관없다.

## 남은 일

- 독립 리뷰: lead가 맡긴다.
- 기록과 어긋나게 된 문장(고치지 않음): `.fullops/docs/evaluations/RSI-SCORE-2026-12-31/evidence.md:400, 438`. 변경 전을 잰 평가 기록이라 그대로 둔다.
- 범위 밖으로 둔 것: `requestFriend` 안의 `len(st.Friends) >= 20000` 상한은 동의 화면이 미리 보지 않는다. 그래서 이 상한에 걸려도 화면에는 "보냈습니다"가 뜬다. 전부터 그랬고, 친구 화면도 같은 수준으로 답한다.

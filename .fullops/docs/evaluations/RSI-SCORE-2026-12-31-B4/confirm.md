---
title: RSI 넷째 묶음 배포 뒤 점수의 확정 근거 2026-12-31
status: review
updated: 2026-12-31
owner: rsi
summary: 초안과 앞 점수의 근거를 보지 않은 세션이 22개 지표를 따로 채점한 근거와 견준 결과. 공식 점수 78.0(흔들림 56.25~89.0)
---

# RSI 넷째 묶음 배포 뒤 점수의 확정 근거 2026-12-31

- 공식 점수: **78.0 / 100**, 흔들림 56.25~89.0. 앞 공식 점수 79.5에서 −1.5이고, 모두 세는 방법의 차이다(1b). **제품이 나빠진 것은 없다.**
- 초안은 81.0, 이 채점만으로는 79.75다. 갈린 지표는 1b, 1c, 2b이고 낮은 쪽이 확정 값이다.
- 잰 판: 제품 코드 `d00c0fc4`를 `git archive`로 꺼내 읽고 돌렸다. 운영 기록도 이 SHA다(ops-guide.md, D202). 기준표 sha256 `393cb1db14d8d0ae…`.

## 지표마다의 채점

| 지표 | 앞 공식 | 초안 | 이 채점 | 확정 | 점수 | 센 결과와 근거 |
|---|---|---|---|---|---|---|
| 1a | 25% | 25% | 25% | 25% | 2.5 / 10 | 안내 호스트 5곳 중 2곳(Claude Code, Grok). kl-realaccount-evidence.md, SAR-HUMAN-PEER-002-LIVE, ops-history의 원격 Grok. Codex의 옛 로컬 왕복은 원격 MCP가 아니라 뺐다 |
| 1b | 25% | 25% | 0% | **0%** | 0 / 6 | 행동 15개. 폴더 신뢰 창을 넣으면 16개이고 이 창은 안내에 없다. 아래 목록 |
| 1c | 75% | 100% | 75% | **75%** | 4.5 / 6 | 20개 중 19개. `invalid_request`는 JSON으로만 답하는데, authorize가 HTML을 안 받는 앱에 주는 답(remote_auth.go `authorizeRefused`)에 `error_description`이 없다 |
| 2a | 100% | 100% | 100% | 100% | 11 / 11 | 20개 중 20개, 실제 Postgres·Redis 6개 이상 |
| 2b | 25% | 25% | 50% | **25%** | 1.75 / 7 | 글 자체의 유실·중복 커밋 4건: bcb1dd66, d8bd9c98, 7086cf4c, 92551f21. 경계 459fb7ca를 넣어도 5건 |
| 3a | 100% | 100% | 100% | 100% | 6 / 6 | 23개 중 23개. remote_refusal.go, remote_tools.go, files.go |
| 3b | 100% | 100% | 100% | 100% | 4 / 4 | 24개 중 24개 |
| 3c | 50% | 50% | 50% | 50% | 1 / 2 | 14402바이트, 도구 13개 |
| 4a | 100% | 100% | 100% | 100% | 6 / 6 | 20칸 중 20칸 |
| 4b | 100% | 100% | 100% | 100% | 6 / 6 | 20개 중 20개, 실제 소켓 HTTP 11~12개 |
| 4c | 100% | 100% | 100% | 100% | 4 / 4 | npm audit web 0, adapters 0. govulncheck 0(Go 1.27.5를 PATH 앞에 둠) |
| 5a | 100% | 100% | 100% | 100% | 3 / 3 | 20개 중 20개, 실제 Postgres |
| 5b | 100% | 100% | 100% | 100% | 3 / 3 | 20개 중 20개, 실제 HTTP |
| 6a | 100% | 100% | 100% | 100% | 2 / 2 | 26개 중 26개 |
| 6b | 100% | 100% | 100% | 100% | 3 / 3 | README.en.md 14~44행의 20문장 중 틀린 것 0개 |
| 7a | 100% | 100% | 100% | 100% | 3 / 3 | 운영 뒤 제품 커밋 0줄(main d667eccd) |
| 8a | 100% | 100% | 100% | 100% | 5 / 5 | 20가지 중 20가지. 누름 수는 아래 |
| 8b | 100% | 100% | 100% | 100% | 2 / 2 | 24화면 중 24, low44 0(단추 154개) |
| 8c | 100% | 100% | 100% | 100% | 3 / 3 | 24화면 중 24 |
| 8d | 100% | 100% | 100% | 100% | 3 / 3 | 20가지 중 20가지 |
| 8e | 100% | 100% | 100% | 100% | 2 / 2 | 20칸 중 20칸 |
| 8f | 75% | 75% | 75% | 75% | 2.25 / 3 | p75 2176ms. 문턱의 5% 안이 아니라 한 번만 잼 |

### 1b 행동 목록

1 명령 복사, 2 터미널로 옮김, 3 붙여넣기, 4 Enter, 5 Google 계정 고르기, 6 Google 계속, 7 내 이름 넣기, 8 친구 코드 넣기, 9 동의란, 10 "이 설치 연결 승인", 11 터미널로 옮김, (폴더 신뢰 창 답하기), 12 `knowslink_status` 허락, 13 "보내" 넣기, 14 Enter, 15 `knowslink_send` 허락.

### 8a 누름 수

1:2, 2:3, 3:2, 4:2, 5:2, 6:3, 7:4, 8:2, 9:0, 10:3, 11:2, 12:3, 13:3, 14:2 / 15:4, 16:6, 17:4, 18:5, 19:5, 20:5

### 시험으로 센 지표의 이름

- 2a: 1·14 TestPublicMessageHTTPBoundaries, 2 TestAuthzHTTPAckOfAnotherInbox, 3·18 TestPostgresSafety, 4 TestConcurrentPullsTakeEachMessageOnce, 5 TestPublicTextTTLAndLeaseFailures, 6 TestReplyAtTheDeadline, 7 TestEndedRelationDropsWaitingText, 8 TestOwnerQueueLimit, 9 TestRedisRestartLosesNoTruth, 10 TestMessagesLiveOnlyInRedis, 11 TestFailedSaveIsNeverSent, 12 TestTwoRelaysKeepEachOthersTexts, 13 TestTakeoverKeepsUnacknowledgedTexts, 15 TestRotateInstallsEndsOldKeyOnly, 16 TestRemoteReceiveTakesAllWaiting, 17 TestUnverifiableTextBlocksNoOther, 19 TestRemoteSenderNamesAndSendByName, 20 TestPublicTextRoundtripAndCurrentAuth.
- 4b: 1·6 TestFileAccess, 2 TestHumanPostgres, 3 TestAuthzHTTPAckOfAnotherInbox, 4·5·7 TestMemoryToolsAndScopes, 8 TestAuthzHTTPTokenForAnotherAudience, 9 TestGrantAdmitsOnlyLiveOwnerForm, 10 TestAuthzHTTPReplayedRefreshToken, 11 TestPublicMessageHTTPBoundaries, 12 TestReattachRefusals, 13 TestDeviceGoogleConnection, 14 TestAuthzHTTPSpentCodeAndWrongPKCE, 15 TestAuthzHTTPCSRFApproval, 16 TestHumanPagesRenderAndEscape·TestMemoryWeb·TestWebUI, 17 TestApprovalSummaryBoundaries, 18 TestAuthzHTTPAcceptForeignFriendRequest, 19 TestOnlyTheOwnerRevokesAnAgent, 20 TestRemoteWebhookSignatureAndSSRF.
- 5a: 1~8·19 TestMemoryLimitsAndUsage, 9 TestMemoryFailedSaveKeepsNothing, 10 TestMemoryConcurrentChangesKeepOneWhole, 11 TestMemoryDeleteDuringChange, 12 TestMemoryRefusedChangeKeepsTheOldText, 13 TestMemoryClearKeepsOtherAgent, 14·16 TestMemorySealing, 15·20 TestMemoryBytesSurviveARestart, 17 TestMemoryPages, 18 TestMemoryToolsAndScopes.
- 5b: 1·4·7·17·20 TestFileRoundTrips, 2 TestFileUploadWithOtherBytes, 3 TestFileUploadCutOff, 5·8·18 TestFileAccess, 6 TestFileExpiresBeforeReceipt, 9·13 TestFileDownloadCutOff, 10 TestFileRecordSaveFails, 11 TestFileDiskFull, 12 TestFileCleanupBesideTransfers, 14 TestFileSurvivesARelayRestart, 15 TestFileLimitsAndExpiry, 16 TestFileAddressUsedTwiceAtOnce, 19 TestFileWaitingLimitKeepsEarlierFiles.

## 갈린 지표

- **1b(초안 25%, 이 채점 0%):** Claude Code는 홈 폴더의 신뢰를 저장하지 않아(code.claude.com/docs/en/errors) 새 터미널에서 열면 매번 신뢰 창이 뜬다. 이 채점은 그 답하기를 "안내에 빠진 행동"으로 셌다. 초안은 기준표의 "Google 화면 안의 누르기와 Enter는 빠진 것으로 보지 않는다"를 이 창에도 걸었다. 이 채점은 그 문장을 이 창과 견주어 보지 못했고, 견준 뒤에 값을 고치지 않는다는 규칙대로 두었다. 초안의 읽기가 맞으면 25%이고 공식 점수는 79.5가 된다. 어느 쪽인지는 정해야 한다. 창을 직접 띄워 보지는 않았다. 앞 판에도 있던 창이라 제품 변화가 아니다.
- **1c(초안 100%, 이 채점 75%):** 초안과 앞 채점은 이 JSON 답을 따로 말하지 않았다. 앞 채점이 깎은 두 코드(`invalid_auth`, `unavailable`)는 이번에 제품이 고쳤다(d2e394e6, bfcdeb58, b16aad0b). 대신 이 채점은 앞 판에도 있던 다른 자리 하나를 찾았다. 그래서 단계가 같다.
- **2b(초안 25%, 이 채점 50%):** 초안은 도착 알림의 놓침과 되풀이까지 합친 9건, 이 채점은 글 자체만이다. 고친 커밋은 앞 채점 때와 같다.

나머지 19개는 세 채점의 단계가 같다.

## 공개 주소

새 프로필의 실제 Chrome으로 `/`, `/home`, `/privacy`를 열었다. 셋 다 화면이 그려졌다. `/home`은 로그인 전이라 "세션이 끝났습니다. 다시 로그인하세요."와 함께 첫 화면으로 간다. 이 PC에서만 되는 것은 찾지 못해 낮춘 지표가 없다. 로그인한 홈은 보지 않았다.

## 근거로 든 시험을 실제로 돌린 결과

점수와 따로 돌렸고 점수는 바꾸지 않았다. `d00c0fc4`의 `internal/relay` 전체를 통합 태그로, 세 묶음에 Postgres와 Redis를 따로 두고 돌렸다.

- 맨 위 시험 311개 중 309개 통과, 2개 실패, 건너뜀 0.
- `TestPostgresSafety/auth_first_atomic_replay_and_rollback`: 시험의 시간 경계 때문에 가끔 실패한다. 기한 301초인 글이 422로 거절되는지 보는데, 기한은 초 단위로 잘려 만들어지고 받은 시각이 다음 초로 넘어가면 300초 안이 된다. 혼자 8번 다시 돌려 7번 통과, 1번 같은 자리에서 실패했다. 고치지 않았다. 2a의 3번과 18번이 기대는 하위 시험은 통과했다.
- `TestPublicNodeProcesses`: 꺼낸 폴더에 `adapters/dist`가 없어서 실패했다. 빌드한 뒤 다시 돌려 통과했다. 채점의 근거로 든 시험은 아니다.

## 모름

- `mcp/`(Rust)의 취약점(4c): `cargo audit`이 없고 설치하지 않았다. 기준표대로 더하지 않았다.
- Claude 웹·데스크톱, ChatGPT, Codex의 실계정 왕복(1a): 사람의 로그인이 필요하다.

## 점수를 올릴 후보

| 후보 | 얻을 점수 | 근거 | 주인의 도움 |
|---|---|---|---|
| 1a 실계정 확인 | 한 곳 +2.5, 두 곳 +5.0 | 3/5면 50%, 4/5면 75% | 필요(ChatGPT, Codex, Claude 웹·데스크톱 로그인) |
| 1b 안내에 신뢰 창 한 문장 | +1.5, 행동을 하나 더 줄이면 +3.0 | 적으면 16개(25%), 15개면 50% | 필요 없음 |
| 2b 세는 범위 정하기 | +1.75 | 글 자체만 세면 50%. 제품이 나아지는 것은 아니다 | 필요(기준표 해석) |
| 1c authorize의 JSON 답에 까닭 넣기 | +1.5 | 19개를 20개로 | 필요 없음 |
| 8f 첫 화면 가볍게 | +0.75 | 2176ms를 1800ms 이하로 | 필요 없음 |

## 기준표에서 애매한 곳

- 1b: 폴더 신뢰 창과, 메신저에서 친구 코드를 옮겨 오는 일을 셀지.
- 1c: 화면이 있는 코드가 `/v1/connect/*`에서 JSON으로도 답하는 자리를 셀지. 세면 12~13개(25%)다. 이 채점은 "화면 없이 JSON으로만"이라는 글대로 뺐다.
- 2b: 도착 알림을 칠지, 단위가 커밋인지 결함인지. 결함으로 세면 글 자체만도 6~7건이다.
- 4b: 16번에서 React 화면의 시험이 없어도 되는지. 안 되면 19개(75%)다.
- 8d: 11번처럼 까닭을 규칙 문장으로만 말해도 되는지. 안 되면 19개(75%)다.

## 눈가림

- 채점을 16시 46분 23초에 다 적은 뒤 앞 공식 점수와 초안을 열었다. 그 뒤 고친 값은 없고 까닭 표시(`cause`, `why`)만 더했다.
- 그 전에 본 것: 세션을 열 때 저절로 보인 커밋 제목에서 **초안 총점 81.0**. 지표별 값은 보지 못했다. 코드 주석과 운영 기록의 과제 이름(SCORE-BOOST-003~008)으로 겨눈 지표를 일부 짐작할 수 있었다.

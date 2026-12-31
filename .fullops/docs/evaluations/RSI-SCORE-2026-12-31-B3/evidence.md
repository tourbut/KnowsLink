---
title: RSI 셋째 묶음 배포 뒤 점수의 근거 2026-12-31
status: review
updated: 2026-12-31
owner: rsi
summary: "운영 배포본 e807679f의 22개 지표를 앞 점수를 보지 않고 다시 잰 초안. 79.5점(흔들림 74.25~87.25), 앞 공식 점수는 71.0"
---

# RSI 셋째 묶음 배포 뒤 점수의 근거 2026-12-31

> **확정할 세션은 자기 채점을 끝내기 전에 이 문서와 `.fullops/rsi/cycles/2026-12-31-03.md`를 열지 않는다.**

- 초안: **79.5 / 100**, 흔들림 74.25~87.25. 앞 공식 점수는 71.0(57.5~86.0)이다. 확정 전이라 공식 점수는 그대로다.
- 잰 판: `e807679f20244e3a48a118d7b324e1bc5e650c2d`를 `git archive`로 꺼내 읽고 돌렸다. 기준표 sha256 `393cb1db14d8d0ae…`.
- 운영 판: ops-guide.md:18의 기록이 `e807679f`다. 운영 첫 화면이 부르는 자산 이름 6개(`index-DJgaFi6s.js`, `mount-CXDh72hV.js` 등)도 이 판을 빌드한 것과 같다. 웹만 직접 견준 것이고 relay 실행본의 SHA는 기록으로만 확인했다.
- 2a, 4b, 5a, 5b는 시험을 읽어서 셌다. 시험을 돌리지는 않았다.

## 지표마다의 채점

| 지표 | 앞 공식 | 이번 | 점수 | 센 결과 | 앞 값과 다른 까닭 |
|---|---|---|---|---|---|
| 1a | 25% | 25% | 2.5/10 | 안내 호스트 5곳 중 2곳(Claude Code, Grok) | 같음 |
| 1b | 0% | 25% | 1.5/6 | 행동 15개. 친구 코드를 메신저에서 복사해 오는 3개를 더하면 18개 | 제품: 한 줄 명령, 동의 화면의 친구 요청(9bfbafc8) |
| 1c | 50% | 75% | 4.5/6 | 20개 중 18개 | 제품: invalid_signature, key_exists, remote_account의 글(9bfbafc8) |
| 2a | 100% | 100% | 11/11 | 20개 중 20개, 실제 저장소 6개 이상 | 같음 |
| 2b | 50% | 25% | 1.75/7 | 글 자체의 결함 3건, 도착 알림까지 세면 10건 | **세는 방법**: 고친 커밋은 같고, 두 가지로 읽혀 낮은 쪽으로 채점 |
| 3a | 75% | 100% | 6/6 | 23개 중 23개 | 제품: 없는 id의 ack 둘이 `nothing_removed`와 다음 행동을 답함(92551f21) |
| 3b | 100% | 100% | 4/4 | 24개 중 24개 | 같음 |
| 3c | 50% | 50% | 1/2 | 14402바이트, 도구 13개 | 같음(앞은 14181바이트) |
| 4a | 75% | 100% | 6/6 | 20칸 중 20칸 | 제품: receive 설명이 보낸 이 이름을 untrusted data라고 함(92551f21) |
| 4b | 75% | 100% | 6/6 | 20개 중 20개, 실제 HTTP 12개 | 제품: 실제 HTTP 시험 6개를 더함(92551f21) |
| 4c | 100% | 100% | 4/4 | adapters 0건, web 0건, Go 0건 | 같음 |
| 5a | 75% | 100% | 3/3 | 20개 중 20개 | 제품: 메모리를 비운 뒤 다른 에이전트의 글을 단언함(92551f21) |
| 5b | 100% | 100% | 3/3 | 20개 중 20개 | 같음 |
| 6a | 100% | 100% | 2/2 | 26개 중 26개 | 같음 |
| 6b | 100% | 100% | 3/3 | 20문장 중 틀린 것 0개 | 같음 |
| 7a | 100% | 100% | 3/3 | 운영 뒤 제품 커밋 0줄 | 같음 |
| 8a | 100% | 100% | 5/5 | 20가지 중 20가지 | 같음 |
| 8b | 100% | 100% | 2/2 | 24화면 중 24, 44px보다 낮은 단추 0 | 같음 |
| 8c | 100% | 100% | 3/3 | 24화면 중 24 | 같음 |
| 8d | 50% | 100% | 3/3 | 20곳 중 20곳 | 제품: 홈, 에이전트, 새 대화의 빈 화면이 상태를 말함(9bfbafc8) |
| 8e | 75% | 100% | 2/2 | 20칸 중 20칸 | 제품: 기기 동의 화면이 기존 에이전트를 미리 고르지 않음(3331a5c7, D192) |
| 8f | 75% | 75% | 2.25/3 | p75 2316ms(앞은 2296ms) | 같음 |

앞 공식 점수보다 8.5점 높다. 제품 변경이 +10.25점, 2b의 세는 방법이 −1.75점이다. 2b를 앞 채점처럼 글 자체만 세면 81.25점이다.

## 1a 호스트

- 분모: Claude Code, Claude 웹·데스크톱, ChatGPT, Grok, Codex(`web/src/mcp-guide.jsx`). "그 밖의 클라이언트"까지 치면 2/6이고 단계는 같다.
- Claude Code: `kl-realaccount-evidence.md`. 이미 해 둔 OAuth 연결로 1건을 받아 ack했다. 새 로그인의 증거는 아니다.
- Grok: `SAR-ORCA-BOT-001-OPS/qa/report.md:152-164`.

## 1b 행동 목록

새 회원이 Claude Code를 처음 연결하고 친구에게 첫 글을 보내는 길이다.

1. 명령 복사 단추 2. 터미널로 옮기기 3. 붙여넣기 4. Enter 5. "Google 계정 확인" 6. Google 계정 고르기 7. Google 계속 8. 내 이름 넣기 9. 친구 코드 넣기 10. 동의란 11. "이 설치 연결 승인" 12. 터미널로 옮기기 13. 부탁 글 넣기 14. Enter 15. `knowslink_send` 허락

- 저절로 되는 것: 브라우저 열림, Google 확인 뒤 돌아옴(`member_pages.go:32`의 meta refresh), 앱 복귀, Claude Code 열림. 에이전트 이름은 채워져 있고, 새 회원이라 이어 쓰기 고르기는 나오지 않는다.
- 더 넓게 읽으면 9번 앞에 메신저로 옮기기, 코드 복사, 돌아오기가 붙어 18개다.
- Claude Code의 폴더 신뢰 창은 처음 여는 폴더에서만 나와 뺐다. 이것을 "안내에 빠진 행동"으로 보면 0%다.

## 1c 빠진 두 곳

`unavailable`과 `invalid_auth`. "Google 계정 확인"을 눌렀을 때의 실패 글(`google.go`의 `googleStart`)이 "로그인을 시작할 수 없습니다. 현재 로그인과 요청 한도를 확인한 뒤 다시 시도하세요."이고 까닭이 없다. `how`가 적은 세 파일만 보면 20개 모두다.

## 2a 전달 시험

1 TestPublicMessageHTTPBoundaries; 2 TestRemoteGoogleBindingAndSignedInbox; 3 TestPostgresSafety/last_lease_ack; 4 TestConcurrentPullsTakeEachMessageOnce; 5 TestPostgresSafety/unpair_generation_expiry; 6 TestReplyAtTheDeadline; 7 TestEndedRelationDropsWaitingText; 8 TestSharedMessageCapacityHTTP, TestFullQueueRefusalNamesUnreadMessages; 9 TestRedisRestartLosesNoTruth; 10 TestRedisRestartNeverRevivesAnOlderState; 11 TestFailedSaveIsNeverSent; 12 TestTwoRelaysKeepEachOthersTexts; 13 TestTakeoverKeepsUnacknowledgedTexts, TestTakeoverNobodyFinishes; 14 TestPublicMessageHTTPBoundaries, TestPostgresSafety; 15 TestInstallKeysReplacedInStore; 16 TestRemoteReceiveTakesAllWaiting, TestConcurrentReceivesLoseNothing; 17 TestUnverifiableTextBlocksNoOther; 18 TestPostgresSafety; 19 TestRemoteSenderNamesAndSendByName; 20 TestPostgresSafety/auth_first

## 2b 커밋

90일 안에 다섯 파일을 바꾼 커밋 70개를 읽었다.

- 글 자체: d8bd9c98, 7086cf4c, bcb1dd66 (3건, 50%)
- 도착 알림과 받기까지 넓히면 더해지는 것: 097a37df, 39357373, 0ffa67af, 8aa6ed80, 05554d04, df1a811b, 459fb7ca (모두 10건, 25%)
- 제목은 "메시지"라고 하지만 `how`가 알림만 다루는 `routine_wake.go`와 `text_events.go`를 넣어 둘 다로 읽힌다.

## 3a 틀린 부름

인자가 없는 status, receive, file_list는 하나씩, 나머지 10개는 둘씩이다. send(짧은 키, 없는 상대), ack(틀린 id, 없는 id), memory_save(빈 글, 상한 초과), memory_search와 memory_list(틀린 scope, 틀린 cursor), memory_update와 memory_delete(틀린 id, 없는 id), file_send(크기 0, 상한 초과), file_receive와 file_ack(틀린 id, 없는 id). 근거는 `remote_refusal.go:28-66`, `remote_tools.go:81-100`, `files.go:225-235`, `memory.go`다.

## 4a 자리

새 자리는 없다. 설명은 `remote_tools.go:115-126`, 답은 `remote_tools.go:88, 92, 287, 378`, `files.go:274, 291`, `memory.go:146`이다.

## 4b 권한 시험

1 TestPublicMessageHTTPBoundaries, TestFileAccess; 2 TestHumanPostgres, TestPublicMessageHTTPBoundaries; 3 TestAuthzHTTPAckOfAnotherInbox; 4·5 TestMemoryToolsAndScopes, TestMemoryWeb; 6 TestFileAccess; 7 TestPublicMessageHTTPBoundaries, TestOnlyTheOwnerRevokesAnAgent; 8 TestAuthzHTTPTokenForAnotherAudience; 9 TestGrantAdmitsOnlyLiveOwnerForm; 10 TestAuthzHTTPReplayedRefreshToken; 11 TestPublicTextRoundtripAndCurrentAuth, TestPublicMessageHTTPBoundaries, TestHumanPostgres; 12 TestReattachRefusals; 13 TestRemoteGoogleBindingAndSignedInbox; 14 TestAuthzHTTPSpentCodeAndWrongPKCE; 15 TestAuthzHTTPCSRFApproval; 16 TestHumanPagesRenderAndEscape, TestMemoryWeb; 17 gate_summary의 other_owner_stale_form_and_double_click; 18 TestAuthzHTTPAcceptForeignFriendRequest; 19 TestOnlyTheOwnerRevokesAnAgent; 20 TestRemoteWebhookSignatureAndSSRF

- 소켓을 거친 실제 HTTP: 1, 3, 4, 5, 6, 7, 8, 10, 14, 15, 18, 19 (12개)
- 16은 서버가 그린 화면과 웹 앱의 CSP만 단언한다. 회원이 보는 React 화면에 스크립트를 넣어 보는 시험은 없다. 이것을 0으로 보면 75%다.

## 4c 취약점

`npm audit --omit=dev`는 adapters와 web 모두 0건이다. `govulncheck` v1.11.0은 PATH의 Go 1.26.0에서 실패해 1.27.5를 앞에 두고 돌렸고 "No vulnerabilities found"다. `cargo audit`은 이 PC에 없어 mcp는 모름이고, 기준표대로 더하지 않았다.

## 5a 메모리 시험

1~8, 19 TestMemoryLimitsAndUsage; 9 TestMemoryFailedSaveKeepsNothing; 10 TestMemoryConcurrentChangesKeepOneWhole; 11 TestMemoryDeleteDuringChange; 12 TestMemoryRefusedChangeKeepsTheOldText; 13 TestMemoryClearKeepsOtherAgent; 14 TestMemorySealing; 15, 20 TestMemoryBytesSurviveARestart; 16 TestMemoryWebUnreadable; 17 TestMemoryPages; 18 TestMemoryToolsAndScopes

## 5b 파일 시험

1, 7, 17, 20 TestFileRoundTrips; 2 TestFileUploadWithOtherBytes; 3 TestFileUploadCutOff; 4, 16 TestFileAddressUsedTwiceAtOnce; 5, 8 TestFileAccess; 6 TestFileExpiresBeforeReceipt; 9 TestFileDownloadCutOff; 10 TestFileRecordSaveFails; 11 TestFileDiskFull; 12 TestFileCleanupBesideTransfers; 13 TestFileRoundTrips, TestFileDownloadCutOff; 14 TestFileSurvivesARelayRestart; 15 TestFileLimitsAndExpiry(기록을 비워 같은 상태를 만듦), TestFileCleanupBesideTransfers; 18 TestFileAccess, TestFileAddressRefusalsAreFree; 19 TestFileWaitingLimitKeepsEarlierFiles

## 6b README.en.md

14~44줄에서 20문장을 뽑아 모두 맞았다. 20개 밖에서 화면 이름이 다른 두 곳을 봤다(점수에 넣지 않음): 56줄 "Orca bot pre-approval"과 68줄 "Grok Bot arrival alerts"는 화면에서 "Auto-approval (Orca)", "Arrival alerts (Grok)"이고 "Show advanced settings" 안에 있다.

## 8a 누름 수

1:2, 2:3, 3:2, 4:2, 5:2, 6:3, 7:4, 8:2, 9:1, 10:3, 11:2, 12:3, 13:3, 14:2, 15:4, 16:6, 17:4, 18:5, 19:5, 20:5. 한도에 꼭 찬 것은 7번(4/4)과 16번(6/6)이다. 16번은 에이전트, 이름·연결 관리, 에이전트 철회, 로그인 다시 확인, (저절로 돌아옴) 에이전트 철회 펼치기, 이 에이전트 철회다.

## 8d 애매한 곳

11번 "이름은 1–40자로 입력하세요"는 규칙만 말하고 까닭을 따로 적지 않는다. 이것을 0으로 보면 19곳으로 75%다.

## 눈가림

22개를 파일로 적은 뒤에 앞 공식 점수를 열었고, 그 뒤에 고친 값은 없다. 그 전에 섞여 보인 것은 다음뿐이고 점수 값은 없었다.

- ops-guide.md의 "점수를 재는 세션에" 줄과 SCORE-BOOST 보고 링크
- 시험 주석의 "SCORE-BOOST-003 1b: …"(`remote_friend_ask_integration_test.go`)
- 열린 결정을 확인하다 본 SCORE-BOOST-003 결정 문장(친구 요청 자리, 한 줄 명령, 8f는 고치지 않음). 1b와 1c를 센 뒤, 8f를 재는 도중이었다.

## 기준표에서 애매한 곳

- 1b: 친구 코드를 다른 앱에서 복사해 오는 일과 Claude Code의 폴더 신뢰 창을 셀지.
- 1c: `how`가 적은 세 파일 밖(`google.go`)의 연결 화면도 볼지.
- 2b: 도착 알림의 유실과 중복을 메시지 결함으로 칠지.
- 4b 16번: 서버가 그린 화면만으로 되는지, React 화면까지 단언해야 하는지.
- 4c: `cargo audit`이 없어도 100%를 줄지.
- 8d 11번: 규칙만 말하는 글을 까닭으로 칠지.

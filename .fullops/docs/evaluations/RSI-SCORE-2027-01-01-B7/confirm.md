---
title: RSI 일곱째 묶음 배포 뒤 점수의 확정 근거 2027-01-01
status: review
updated: 2027-01-01
owner: rsi
summary: 초안과 앞 점수를 보지 않은 세션이 22개 지표를 따로 채점한 근거와 견준 결과. 공식 점수 78.25(흔들림 59.0~89.0)
---

# RSI 일곱째 묶음 배포 뒤 점수의 확정 근거 2027-01-01

- 공식 점수: **78.25 / 100**, 흔들림 59.0~89.0. 앞 공식 점수 72.75에서 +5.5다.
- 이 채점만으로도 78.25, 초안은 81.25다. 갈린 지표는 2b, 5b, 8e이고 셋 다 이 채점이 낮아 이 채점의 값이 확정 값이다.
- 도구의 셈으로는 제품과 시험이 나아져 +5.0, 세는 방법이 달라져 +0.5다. 다만 8e의 −0.5는 이번 묶음의 제품 변경에서 나왔다. 초안이 같은 단계를 내지 않아 도구가 "방법"으로 적었을 뿐이다. 이것을 제품으로 옮기면 제품 +4.5, 방법 +1.0이다.
- 잰 판: `195b9583345460ecb5c5c27114da6880d6dfa4a2`를 `git archive`로 꺼내 읽고 돌렸다. 운영 기록도 이 SHA다(ops-guide.md:20). 공개 주소의 첫 HTML과 웹 파일 47개가 이 판으로 만든 것과 바이트까지 같다. relay 실행본의 SHA는 기록으로만 확인했다.
- 기준표 sha256 `393cb1db14d8d0ae…`. 눈가림 채점의 원본은 `confirm-blind.json`이다(2027-01-01 10:59 KST에 굳힘, 굳힌 파일의 sha256은 `fdd57167ffddf526…`이고, 줄바꿈만 LF로 바뀐 레포의 파일은 `2d204f5d01d5634a…`). 굳힌 뒤 값은 고치지 않았고, 레저에 낸 사본에는 까닭(`cause`, `why`)과 2b의 `wait`만 더했다.

## 지표마다의 채점

| 지표 | 앞 공식 | 초안 | 이 채점 | 확정 | 점수 | 이 채점이 센 결과 |
|---|---|---|---|---|---|---|
| 1a | 25% | 25% | 25% | 25% | 2.5 / 10 | 안내 호스트 6곳 중 2곳(Claude Code, Grok) |
| 1b | 25% | 25% | 25% | 25% | 1.5 / 6 | 16개. 좁게 14개, 넓게 19개. 안내에 빠진 행동 없음 |
| 1c | 75% | 75% | 75% | 75% | 4.5 / 6 | 20개 중 17개. `capacity`, `invalid_auth`, `sender_not_allowed`가 깎였다 |
| 2a | 100% | 100% | 100% | 100% | 11 / 11 | 20개 중 20개 |
| 2b | 0% | 50% | 25% | **25%** | 1.75 / 7 | 도착 신호까지 10건, 글 자체만 4건 |
| 3a | 100% | 100% | 100% | 100% | 6 / 6 | 23개 중 23개 |
| 3b | 100% | 100% | 100% | 100% | 4 / 4 | 24개 중 24개 |
| 3c | 50% | 50% | 50% | 50% | 1 / 2 | 14416바이트, 도구 13개 |
| 4a | 75% | 100% | 100% | **100%** | 6 / 6 | 20칸 중 20칸 |
| 4b | 75% | 100% | 100% | **100%** | 6 / 6 | 20개 중 20개, 실제 소켓 HTTP 10개 |
| 4c | 100% | 100% | 100% | 100% | 4 / 4 | npm audit 0(web, adapters), govulncheck 0 |
| 5a | 100% | 100% | 100% | 100% | 3 / 3 | 20개 중 20개 |
| 5b | 100% | 100% | 75% | **75%** | 2.25 / 3 | 20개 중 19개. 17번의 "못 감" 시험이 없다 |
| 6a | 100% | 100% | 100% | 100% | 2 / 2 | 26개 중 26개 |
| 6b | 100% | 100% | 100% | 100% | 3 / 3 | 20문장(README.en.md 14~45줄) 중 틀린 것 0개 |
| 7a | 100% | 100% | 100% | 100% | 3 / 3 | 운영 뒤 제품 커밋 0건 |
| 8a | 75% | 100% | 100% | **100%** | 5 / 5 | 20가지 중 20가지 |
| 8b | 100% | 100% | 100% | 100% | 2 / 2 | 24화면 중 24, 44px보다 낮은 단추 0 |
| 8c | 100% | 100% | 100% | 100% | 3 / 3 | 24화면 중 24 |
| 8d | 75% | 100% | 100% | **100%** | 3 / 3 | 20가지 중 20가지 |
| 8e | 100% | 100% | 75% | **75%** | 1.5 / 2 | 20칸 중 19칸. 1번 나(에이전트 철회) |
| 8f | 75% | 75% | 75% | 75% | 2.25 / 3 | p75 2212ms. 문턱의 5% 밖이라 한 번만 잼 |

### 초안과 갈린 셋

- **2b**: 세는 방법. 이 채점은 글이 온 신호를 놓치거나 되풀이한 커밋도 셌다. 초안은 글 자체만 셌다. 초안은 92551f21도 세지 않았다.
- **5b**: 세는 방법. 17번의 괄호는 도착을 알리는 글이 "없어지거나 못 감"일 때 파일이 목록에 남는 것이다. 없어진 쪽은 TestFileRoundTrips가 단언한다. 못 간 쪽(files.go:587-588의 `notice: not_sent`)을 단언하는 시험은 없다. 코드와 시험은 앞 판과 같다.
- **8e**: 제품. f72c0e49가 재확인하고 돌아온 화면에서 "에이전트 철회" 칸을 펼친 채로 연다(agents.jsx:348). 그 화면에서는 철회 단추가 한 번에 눌린다. 그냥 연 화면만 보면 20칸이다. 같은 변경이 8a의 누름은 하나 줄였다.

### 1b 행동 목록

1 명령 복사, 2 터미널로 옮김, 3 붙여넣기, 4 Enter, 5 Google 계정 고르기, 6 Google 계속, 7 내 이름 넣기, 8 친구 코드 넣기, 9 동의란 누르기, 10 "이 설치 연결 승인", 11 터미널로 옮김, 12 신뢰 창에서 아래 화살표, 13 Enter, 14 `knowslink_status` 허락, 15 선택지 2, 16 `knowslink_send` 허락.

승인 화면(7~10)에서 에이전트 이름은 미리 채워져 있어 사람이 넣지 않는다. auto 모드면 14와 16이 없어 14개다. 친구 코드를 메신저에서 가져오는 셋(옮기기, 복사, 돌아오기)을 더하면 19개다. 신뢰 창은 안내 글로 셌고 직접 띄우지 않았다.

### 2b에서 센 커밋

- 글 자체 4건: d8bd9c98, 7086cf4c, 92551f21, bcb1dd66.
- 도착 신호 6건: 097a37df, 8aa6ed80, 0ffa67af, 39357373, 05554d04, df1a811b.

### 8a 누름 수

1:2, 2:3, 3:2, 4:2, 5:2, 6:3, 7:4, 8:2, 9:0~1, 10:3, 11:2, 12:3, 13:3, 14:2 / 15:4, 16:6, 17:5, 18:6, 19:6, 20:6. 15번부터는 재확인 뒤 돌아오는 것도 누름으로 센 값이다.

### 시험 이름

모두 `internal/relay`에 있다. 번호는 기준표의 상황 번호다.

- **2a**: 1 TestRedisRestartLosesNoTruth, TestPostgresSafety/auth_first_atomic_replay_and_rollback. 2 TestRemoteGoogleBindingAndSignedInbox. 3 TestPostgresSafety/last_lease_ack_and_shared_claim_restart. 4 TestConcurrentPullsTakeEachMessageOnce. 5 TestPublicTextTTLAndLeaseFailures, TestPostgresSafety/unpair_generation_expiry_max_attempts_and_clock. 6 TestReplyAtTheDeadline. 7 TestEndedRelationDropsWaitingText. 8 TestFullQueueRefusalNamesUnreadMessages, TestOwnerQueueLimit. 9 TestRedisRestartLosesNoTruth. 10 TestMessagesLiveOnlyInRedis. 11 TestFailedSaveIsNeverSent. 12 TestTwoRelaysKeepEachOthersTexts. 13 TestTakeoverKeepsUnacknowledgedTexts, TestTakeoverNobodyFinishes. 14 TestPublicMessageHTTPBoundaries. 15 TestInstallKeysReplacedInStore, TestRotateInstallsEndsOldKeyOnly. 16 TestConcurrentReceivesLoseNothing, TestRemoteReceiveTakesAllWaiting. 17 TestUnverifiableTextBlocksNoOther. 18 TestPublicTextTTLAndLeaseFailures. 19 TestRemoteSenderNamesAndSendByName, TestRemoteFriendName. 20 TestPublicTextRoundtripAndCurrentAuth.
- **4b**: 1 TestFileAccess. 2 TestHumanPostgres. 3 TestAuthzHTTPAckOfAnotherInbox. 4, 5 TestMemoryToolsAndScopes, TestMemoryWeb. 6 TestFileAccess. 7 TestPublicMessageHTTPBoundaries. 8 TestAuthzHTTPTokenForAnotherAudience. 9 TestGrantAdmitsOnlyLiveOwnerForm. 10 TestAuthzHTTPReplayedRefreshToken. 11 TestPublicMessageHTTPBoundaries, TestPublicTextRoundtripAndCurrentAuth, TestFrozenParsingAndSigning. 12 TestReattachRefusals. 13 TestRemoteGoogleBindingAndSignedInbox, TestDeviceGoogleConnection, TestGoogleDeviceHTTP. 14 TestAuthzHTTPSpentCodeAndWrongPKCE. 15 TestAuthzHTTPCSRFApproval. 16 TestWebUIBrowserKeepsTextAsText. 17 TestApprovalSummaryBoundaries/other_owner_stale_form_and_double_click. 18 TestAuthzHTTPAcceptForeignFriendRequest. 19 TestOnlyTheOwnerRevokesAnAgent. 20 TestRemoteWebhookSignatureAndSSRF. 실제 소켓 HTTP로 센 것은 3, 4, 5, 6, 8, 10, 14, 15, 18, 19번이다.
- **5a**: 1~8, 19 TestMemoryLimitsAndUsage. 9 TestMemoryFailedSaveKeepsNothing. 10 TestMemoryConcurrentChangesKeepOneWhole. 11 TestMemoryDeleteDuringChange. 12 TestMemoryRefusedChangeKeepsTheOldText. 13 TestMemoryClearKeepsOtherAgent. 14 TestMemorySealing. 15, 20 TestMemoryBytesSurviveARestart. 16 TestMemorySealing, TestMemoryWebUnreadable. 17 TestMemoryPages. 18 TestMemoryToolsAndScopes, TestMemoryWeb.
- **5b**: 1 TestFileLimitsAndExpiry, TestFileRoundTrips. 2 TestFileUploadWithOtherBytes. 3 TestFileUploadCutOff. 4 TestFileRoundTrips, TestFileUploadCutOff. 5 TestFileAccess. 6 TestFileExpiresBeforeReceipt. 7 TestFileRoundTrips. 8 TestFileAccess. 9 TestFileDownloadCutOff. 10 TestFileRecordSaveFails. 11 TestFileDiskFull. 12 TestFileCleanupBesideTransfers. 13 TestFileRoundTrips, TestFileDownloadCutOff. 14 TestFileSurvivesARelayRestart. 15 TestFileLimitsAndExpiry, TestFileCleanupBesideTransfers. 16 TestFileAddressUsedTwiceAtOnce. 17 없음(없어진 쪽만 TestFileRoundTrips). 18 TestFileAddressRefusalsAreFree, TestFileAccess. 19 TestFileWaitingLimitKeepsEarlierFiles. 20 TestFileRoundTrips.

## 앞 공식 점수와 달라진 까닭

| 지표 | 단계 | 점수 | 까닭 | 설명 |
|---|---|---|---|---|
| 4a | 75% → 100% | +1.5 | 제품 | 파일 받기의 resource와 resource_link 블록 안에도 믿지 않는 데이터 표시(fec44d57) |
| 4b | 75% → 100% | +1.5 | 시험 | React 화면에서 글 속 스크립트가 실행되지 않는다는 시험(f72c0e49) |
| 8a | 75% → 100% | +1.25 | 제품 | 재확인 뒤 철회 칸이 펼쳐진 채 열려 16번이 낮게 읽어도 6번(f72c0e49) |
| 8d | 75% → 100% | +0.75 | 제품 | 입력 오류 글이 까닭과 할 일을 나눠 말한다(fec44d57) |
| 2b | 0% → 25% | +1.75 | 방법 | 앞은 11건, 이 채점은 10건. 앞 초안이 센 fe795124를 이 채점은 세지 않았다. 새 결함 수정은 없다 |
| 5b | 100% → 75% | −0.75 | 방법 | 17번에서 "못 감"의 단언까지 요구했다 |
| 8e | 100% → 75% | −0.5 | 제품 | 재확인 뒤 돌아온 화면의 철회 칸이 펼쳐진 채 열린다(f72c0e49). 도구에는 "방법"으로 적혔다 |

2b의 +1.75는 한 건 차이다. 다음 채점이 fe795124를 세면 도로 0%가 된다.

## 공개 주소

새 프로필의 실제 Chrome으로 `/`, `/home`, `/privacy`를 열었다. 셋 다 그려졌고 웹 파일 47개가 모두 200이다. `/home`은 로그인 전이라 세션 안내와 함께 첫 화면으로 간다. 로그인한 홈은 보지 않았다. 이 PC의 빌드에서는 되는데 공개 주소에서만 안 되는 것은 찾지 못했고, 그래서 낮춘 지표도 없다. 앞 확정이 적은 결함(`/privacy`의 문의 이메일이 Cloudflare 때문에 가려짐)은 고쳐졌다. 공개 응답에 이메일 링크가 그대로 있다.

## 근거로 든 시험을 실제로 돌린 결과

점수와 따로 돌렸고 점수는 바꾸지 않았다. `195b9583`의 `internal/relay` 전체를 `integration,browser` 태그로, 세 묶음에 Postgres와 Redis를 따로 두고 한 번 돌렸다. 경합 검사(`-race`)는 켜지 않았다.

- 맨 위 시험 314개 중 313개 통과, 1개 실패, 건너뜀 0.
- 전달(2a), 권한(4b), 메모리(5a), 파일(5b)의 근거로 든 시험은 모두 통과했다. 4b 16번의 실제 Chrome 시험도 통과했다.
- 실패: `TestPublicNodeProcesses`. 꺼낸 폴더에 `adapters/dist/connect.js`가 없어 Node가 시작하지 못했다. 근거로 든 시험이 아니다. 만들려면 adapters의 패키지를 설치해야 하는데 허락된 설치는 web뿐이라 다시 돌리지 않았다.

## 모름

- `mcp/`(Rust)의 취약점(4c): `cargo audit`이 없고 설치하지 않았다. 기준표는 설치돼 있을 때만 더하라고 정한다.
- Claude 웹·데스크톱, ChatGPT, Codex의 실계정 왕복(1a): 사람의 로그인이 필요하다.

## 점수를 올릴 후보

주인의 도움이 필요 없는 다섯:

| 후보 | 얻을 점수 | 근거 |
|---|---|---|
| 1c 세 코드의 답에 까닭과 할 일을 한국어와 영어로 넣기 | +1.5 | 두 채점이 같은 셋을 깎았다. 가장 쉽다 |
| 1b 넓게 세어도 15개 이하로 | +1.5 | 19개에서 4개. 친구 코드가 담긴 초대 링크면 옮기기, 복사, 돌아오기, 넣기가 없어진다 |
| 5b 알림 글이 못 갔을 때도 파일이 목록에 남는다는 시험 | +0.75 | 17번. 시험 하나 |
| 8f 첫 화면과 홈을 1800ms 아래로 | +0.75 | 지금 2212ms(초안 2064ms) |
| 8e 돌아온 화면에서도 철회를 한 번 더 확인 | +0.5 | 1번 나. 8a와 맞물리니 아래 표의 방법으로 |

그다음은 3c(도구 목록 8000바이트 이하, +0.5)다. 설명을 줄이면 3a, 3b, 4a가 깎일 수 있다.

- **주인의 도움이 필요한 것:** 1a의 실계정 연결. 한 곳이면 +2.5(3/6), 세 곳 모두면 +5(5/6)다.
- **시간이 지나야 하는 것:** 2b. 새 결함 수정이 없으면 2027-03-10 무렵 5건이 되어 +1.75다.

90점까지 11.75점이 남는다. 위의 다섯을 모두 하면 83.25, 1a의 세 곳까지 하면 88.25, 3월에 2b가 오르면 90.0이다. **주인의 실계정 로그인 없이는 90점에 닿지 못한다.**

## 기준표에서 애매한 곳

| 지표 | 두 읽기의 값 | 어느 쪽으로 읽어도 만점이 되려면 |
|---|---|---|
| 1a | 분모 6이면 0.33, "그 밖의 클라이언트"를 빼면 0.40. 단계는 같다 | 안내한 호스트를 모두 실계정으로 확인한다. 표본이 20보다 작아 100%는 나오지 않는다 |
| 1b | 좁게 14개(50%), 기본 모드 16개(25%), 코드를 옮겨 오면 19개(25%) | 만점은 6개 이하라 지금 길로는 어렵다. 초대 링크로 4개를 줄이면 넓게 세어도 15개(50%)다 |
| 1c | 웹 화면 글만 보면 20개(100%), 로컬 앱의 글까지 보면 17개(75%) | 세 코드의 JSON 답에 `error_description`을 넣고, adapters/src/connect.ts:171-176과 reasons.ts가 그 까닭과 할 일을 두 언어로 보이게 한다 |
| 2b | 글만 4건(50%), 도착 신호까지 10건(25%) | 제품을 고쳐 바꿀 수 없다. 오래된 커밋이 90일 창을 벗어나야 한다 |
| 5b | "없어짐"만으로 충분하면 20개(100%), "못 감"까지면 19개(75%) | `notice: not_sent`일 때 받는 쪽 목록에 파일이 남는다는 시험을 실제 HTTP로 더한다 |
| 8e | 그냥 연 화면만 보면 20칸(100%), 재확인 뒤 돌아온 화면도 보면 19칸(75%) | 철회 칸을 "이름·연결 관리" 밖으로 꺼내고, 돌아왔을 때는 닫아 둔다. 누름이 그대로 6번이라 8a도 지킨다. 닫기만 하면 7번이 되어 8a가 1.25점 깎인다 |

## 눈가림

채점을 굳히기 전에 점수 값과 기대 점수는 보지 못했다. 본 것은 커밋 제목과 운영 기록의 과제 이름(SCORE-BOOST-…), SCORE-BOOST-001과 002의 커밋 본문(점수 없음), 신뢰 창과 auto 모드를 잰 사실을 적은 메모다. 그 메모는 SCORE-BOOST-009에서 나온 것이라 1b의 auto 모드 읽기에 영향을 줄 수 있었지만, 낮은 쪽(기본 모드)으로 채점했다.

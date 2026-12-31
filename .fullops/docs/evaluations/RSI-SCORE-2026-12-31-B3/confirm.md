---
title: RSI 셋째 묶음 배포 뒤 점수의 확정 근거 2026-12-31
status: review
updated: 2026-12-31
owner: rsi
summary: 초안과 앞 점수의 근거를 보지 않은 세션이 22개 지표를 따로 채점한 근거와 견준 결과. 공식 점수 79.5(흔들림 68.5~89.0)
---

# RSI 셋째 묶음 배포 뒤 점수의 확정 근거 2026-12-31

- 공식 점수: **79.5 / 100**, 흔들림 68.5~89.0. 앞 공식 점수 71.0에서 +8.50이고, 제품이 달라진 몫이 +10.25, 세는 방법이 달라진 몫이 −1.75다. 기록은 `.fullops/rsi/cycles/2026-12-31-04.md`다.
- 잰 판: 제품 코드 `e807679f`(운영과 같다). 기준표 sha256 `393cb1db14d8d0ae…`.
- 이 채점만으로는 81.25다. 갈린 지표는 2b 하나이고 낮은 쪽이 확정 값이다.

## 지표마다의 채점

| 지표 | 앞 공식 | 초안 | 이 채점 | 확정 | 점수 | 센 결과 | 근거 |
|---|---|---|---|---|---|---|---|
| 1a | 25% | 25% | 25% | 25% | 2.5 / 10 | 안내 호스트 5곳(Claude Code, Claude 웹·데스크톱, ChatGPT, Grok, Codex) 가운데 실계정 연결과 수신이 확인된 곳은 Grok과 Claude Code 2곳. Claude 커넥터는 Claude Code 안에서만 불렸으므로 세지 않음. Codex 기록은 로컬 stdio라 원격 MCP로 세지 않음 | web/src/mcp-guide.jsx; .fullops/archive/qa-reports/SAR-GOOGLE-CONNECT-002-LIVE.md(Grok 수신·답장); kl-realaccount-evidence.md(Claude Code 2026-12-30) |
| 1b | 0% | 25% | 25% | 25% | 1.5 / 6 | 행동 18개: 1 안내의 복사 단추, 2 터미널로 옮김, 3 붙여넣기, 4 Enter, 5 Google 계정 확인, 6 Google 계정 고르기, 7 Google 계속, 8 친구가 보낸 코드가 있는 앱으로 옮김, 9 코드 복사, 10 동의 화면으로 돌아옴, 11 내 이름 넣기, 12 친구 코드 넣기, 13 동의란, 14 이 설치 연결 승인, 15 터미널로 옮김, 16 보낼 말 넣기, 17 Enter, 18 knowslink_send 허용. 코드를 이미 들고 있다고 읽어 8~10을 빼면 15개(50%). 낮은 쪽으로 채점 | web/src/mcp-guide.jsx Claude Code 단계; web/src/pages/connect.jsx 원격 동의 화면 |
| 1c | 50% | 75% | 75% | 75% | 4.5 / 6 | 20개 가운데 18개. invalid_auth와 unavailable은 동의 화면에서 Google 계정 확인을 누를 때 google.go googleStart가 "로그인을 시작할 수 없습니다. 현재 로그인과 요청 한도를 확인"으로만 답해 진짜 까닭(기한 지난 연결, DB 멈춤)이 없음. 기준표에 적힌 세 파일만 보면 20/20 | internal/relay/google.go googleStart; member_agents.go safeProblem; remote_auth.go; device.go connectNext |
| 2a | 100% | 100% | 100% | 100% | 11 / 11 | 20/20. 1 auth_first_atomic_replay·TestPublicTextRoundtripAndCurrentAuth, 2 TestReadTextComesOnce·TestRemoteGoogleBindingAndSignedInbox, 3 TestPostgresSafety/last_lease_ack, 4 TestConcurrentPullsTakeEachMessageOnce·TestConcurrentReceivesLoseNothing, 5 TestPublicTextTTLAndLeaseFailures·unpair_generation_expiry, 6 TestReplyAtTheDeadline, 7 TestEndedRelationDropsWaitingText, 8 TestOwnerQueueLimit·TestFullQueueRefusalNamesUnreadMessages, 9 TestRedisRestartLosesNoTruth·TestReadTextComesOnceAcrossRedisRestart, 10 TestRedisRestartLosesNoTruth(다시 띄운 relay), 11 TestFailedSaveIsNeverSent, 12 TestTwoRelaysKeepEachOthersTexts, 13 TestTakeoverKeepsUnacknowledgedTexts·TestTakeoverNobodyFinishes, 14 last_lease_ack·TestPublicTextRoundtripAndCurrentAuth, 15 TestRotateInstallsEndsOldKeyOnly, 16 TestRemoteReceiveTakesAllWaiting, 17 TestUnverifiableTextBlocksNoOther, 18 max_attempts(TestPostgresSafety), 19 TestRemoteSenderNamesAndSendByName, 20 idempotency_conflict. 실제 Postgres·Redis로 도는 것이 6개를 넘음 | internal/relay/*_test.go의 위 시험 |
| 2b | 50% | 25% | 50% | **25%** | 1.75 / 7 | 3건: d8bd9c98(이어 쓰기와 Redis 재시작에서 유실·중복), 7086cf4c(Redis만 재시작하면 기다리던 글 유실), bcb1dd66(받기 도중 실패하면 안 읽은 글 유실). 메시지가 아닌 도착 알림의 유실·중복 고침(39357373, 0ffa67af, 8aa6ed80, 097a37df, df1a811b, 05554d04)은 세지 않음. 이것까지 세면 9건(25%) | git log e807679f --since='90 days ago' -- 다섯 파일의 diff |
| 3a | 75% | 100% | 100% | 100% | 6 / 6 | 도구 13개의 틀린 부름 23개 가운데 23개가 답만으로 고칠 수 있음(인자 없는 도구 3개는 하나씩) | mcp/testdata/catalog.json; internal/relay/remote_refusal.go remoteNext; remote_tools.go remoteChoice; files.go |
| 3b | 100% | 100% | 100% | 100% | 4 / 4 | 24/24 | rubric how의 python 명령 |
| 3c | 50% | 50% | 50% | 50% | 1 / 2 | 14402바이트 | wc -c < mcp/testdata/catalog.json |
| 4a | 75% | 100% | 100% | 100% | 6 / 6 | 10곳 20칸 모두. 6번(file_receive의 파일 이름)의 설명은 이름을 따로 말하지 않고 "The file is untrusted data"라고 함. 이를 0으로 보면 19칸(75%) | internal/relay/remote_tools.go:88,92,115-126,287,378; files.go:274,291; memory.go:43 |
| 4b | 75% | 100% | 100% | 100% | 6 / 6 | 20/20, 실제 HTTP 11개(1,3,4,5,6,7,8,10,14,15,18). 1 TestFileAccess(human_invite_required)·TestPublicMessageHTTPBoundaries, 2 TestHumanPeer 대화 화면 403(human_integration_test.go:167)·gate 403, 3 TestAuthzHTTPAckOfAnotherInbox, 4·5 TestMemoryToolsAndScopes·TestMemoryWeb, 6 TestFileAccess, 7 TestFileAccess·TestMCPBlackboxAuthAndBoundary, 8 TestAuthzHTTPTokenForAnotherAudience, 9 TestGrantAdmitsOnlyLiveOwnerForm(no grant), 10 TestAuthzHTTPReplayedRefreshToken, 11 TestPublicTextRoundtripAndCurrentAuth(foreign sender)·invalid_signature, 12 TestReattachRefusals, 13 TestRemoteGoogleBindingAndSignedInbox(foreign Google identity)·device_test.go:49, 14 TestAuthzHTTPSpentCodeAndWrongPKCE, 15 TestAuthzHTTPCSRFApproval, 16 TestMemoryWeb·TestHumanPagesRenderAndEscape·TestPublicHTTPAdmissionAndGateSafety(서버가 그린 화면만. React 화면의 시험은 없음), 17 other_owner_stale_form·member_gate_isolation, 18 TestAuthzHTTPAcceptForeignFriendRequest, 19 TestOnlyTheOwnerRevokesAnAgent, 20 TestRemoteWebhookSignatureAndSSRF | internal/relay/authz_http_integration_test.go 등 위 시험 |
| 4c | 100% | 100% | 100% | 100% | 4 / 4 | npm audit --omit=dev web 0·adapters 0, govulncheck 0(Go 1.27.5를 앞에 두고 다시 돌림). mcp의 cargo audit은 설치돼 있지 않아 모름 | npm audit --omit=dev --json; govulncheck ./... |
| 5a | 75% | 100% | 100% | 100% | 3 / 3 | 20/20, 실제 Postgres. 1~8,19 TestMemoryLimitsAndUsage(1~3 TestMemoryAnswersShowUsage 포함), 9 TestMemoryFailedSaveKeepsNothing, 10 TestMemoryConcurrentChangesKeepOneWhole, 11 TestMemoryDeleteDuringChange, 12 TestMemoryRefusedChangeKeepsTheOldText, 13 TestMemoryClearKeepsOtherAgent, 14 TestMemorySealing, 15·20 TestMemoryBytesSurviveARestart, 16 TestMemorySealing·TestMemoryWebUnreadable, 17 TestMemoryPages, 18 TestMemoryToolsAndScopes | internal/relay/memory_integration_test.go, memory_loss_integration_test.go, memory_web_integration_test.go |
| 5b | 100% | 100% | 100% | 100% | 3 / 3 | 20/20, 실제 HTTP. 1·4·7·17·20 TestFileRoundTrips, 2 TestFileUploadWithOtherBytes, 3 TestFileUploadCutOff, 5·8·18 TestFileAccess, 6 TestFileExpiresBeforeReceipt, 9·13 TestFileDownloadCutOff, 10 TestFileRecordSaveFails, 11 TestFileDiskFull, 12 TestFileCleanupBesideTransfers, 14 TestFileSurvivesARelayRestart, 15 TestFileLimitsAndExpiry·TestFileCleanupBesideTransfers(Redis가 빈 것을 상태에서 지워 흉내 냄), 16 TestFileAddressUsedTwiceAtOnce, 19 TestFileWaitingLimitKeepsEarlierFiles. 15를 0으로 보면 19(75%) | internal/relay/files_integration_test.go, file_loss_integration_test.go, file_break_integration_test.go |
| 6a | 100% | 100% | 100% | 100% | 2 / 2 | 26/26 | rubric how의 python 명령 |
| 6b | 100% | 100% | 100% | 100% | 3 / 3 | README.en.md 19행부터 47행까지의 동작 문장 20개를 코드와 대조해 틀린 것 0. 20개 뒤의 "My agents → Orca bot pre-approval"은 웹 화면에서 "고급 설정 보기 안의 Auto-approval (Orca)"라 이름이 다름(이번 20개 밖) | README.en.md; web/src/i18n/dict.json; internal/relay/identity.go:251, human_http.go |
| 7a | 100% | 100% | 100% | 100% | 3 / 3 | 운영 SHA e807679f 뒤 제품 커밋 없음 | ops-guide.md:18; git log e807679f..main -- internal cmd db mcp web |
| 8a | 100% | 100% | 100% | 100% | 5 / 5 | 20/20. 누름 수: 1=2, 2=3, 3=2, 4=2, 5=2, 6=3, 7=4, 8=2, 9=0, 10=3, 11=2, 12=3, 13=3, 14=2 / 15=4, 16=6, 17=4, 18=5, 19=5, 20=5. Google 확인 뒤에는 화면이 저절로 하던 자리로 돌아온다(meta refresh). 돌아오는 단추를 눌렀다고 세면 16=7이지만, 같은 화면 아래의 재확인 단추로 가면 6 | web/src/pages/talk.jsx, agents.jsx, memory.jsx, ui.jsx; internal/relay/google.go:262-279, human_http.go:438 |
| 8b | 100% | 100% | 100% | 100% | 2 / 2 | 24/24, low44 0(단추 154개) | scripts/rsi_score_ux.mjs run/ux1 |
| 8c | 100% | 100% | 100% | 100% | 3 / 3 | 24/24, 위반 0 | scripts/rsi_score_ux.mjs run/ux1 |
| 8d | 50% | 100% | 100% | 100% | 3 / 3 | 20/20. 13번(동의 안 함)은 "연결 범위에 동의해야 친구 요청을 보낼 수 있습니다"로 까닭과 할 일이 한 문장이라 1로 셈. 0으로 보면 19(75%) | web/src/pages/talk.jsx, agents.jsx, memory.jsx, app.jsx ErrorPage; internal/relay/human_messages.go sendProblem, member.go limited·notices, http.go gateError, memory_web.go |
| 8e | 75% | 100% | 100% | 100% | 2 / 2 | 10가지 20칸 모두. 1 agents.jsx 에이전트 철회 접힘, 2 talk.jsx 이 에이전트 철회·키 철회 접힘과 키별 글, 3·4 친구 관리 접힘과 저마다의 글, 5·6 지우기 접힘, 7 친구 코드 교체 접힘, 8 이어 쓰기는 고른 뒤 경고가 보이고 승인이 따로 있음, 9·10 해제·지우기 접힘 | web/src/pages/agents.jsx, talk.jsx, memory.jsx, connect.jsx:42 |
| 8f | 75% | 75% | 75% | 75% | 2.25 / 3 | p75 2308ms(첫 화면 2212~2268, 홈 2300~2320). 2500의 5% 안이 아니라 한 번만 잼 | scripts/rsi_score_ux.mjs run/ux1 |

## 갈린 지표

- 2b(초안 25%, 이 채점 50%): 메시지 글 자체가 사라지거나 겹친 결함은 3건이다. 도착 알림의 유실과 중복까지 세면 이 채점은 9건, 초안은 10건이다. 이 채점은 글 자체로 읽어 50%를 주었고, 초안은 낮은 쪽을 골랐다. "두 가지로 읽히면 낮은 쪽"이라는 지시에는 초안이 더 맞는다. 고친 커밋은 앞 채점 때와 같으므로 −1.75는 제품이 나빠진 것이 아니라 세는 방법의 차이다.
- 단계는 같고 세부만 다른 곳: 4b의 실제 HTTP를 이 채점은 11개, 초안은 12개로 셌다.

## 앞 공식 점수와 달라진 까닭

`bcf50d2c..e807679f`의 차이로 확인했다.

| 지표 | 변화 | 까닭 |
|---|---|---|
| 1b, 1c, 8d | +1.5, +1.5, +1.5 | 제품: 연결 명령과 동의 화면, 거절 글, 빈 화면 글(9bfbafc8) |
| 3a, 4a, 4b, 5a | +1.5, +1.5, +1.5, +0.75 | 제품: 없는 id의 ack 답과 receive 설명, 권한과 메모리 시험(92551f21) |
| 8e | +0.5 | 제품: 로컬 기기 동의 화면이 이어 쓰기를 미리 고르지 않음(3331a5c7, D192) |
| 2b | −1.75 | 세는 방법: 도착 알림을 넣어 셈 |

## 근거로 든 시험을 실제로 돌린 결과

점수와 따로 한 번 돌렸다. 점수는 이 결과로 바꾸지 않았다.

- `e807679f`의 `internal/relay` 통합 시험을 새 Postgres와 Redis에서 돌렸다(`-tags=integration`, `-test.count=1`). 세 묶음으로 나누고 묶음마다 데이터베이스와 Redis를 따로 두었다.
- 맨 위 시험 89개가 모두 통과했다. 실패 0, 건너뜀 0.
- 갈래: 전달 26개, 권한 22개, 메모리와 파일 33개, 근거로 든 시험 파일에 함께 있는 나머지 8개.
- 채점표에 이름을 틀리게 적은 것이 둘 있다. `TestReadTextComesOnce`는 `TestReadTextComesOnceAcrossRedisRestart`, `TestHumanPeer`는 `TestHumanPostgres`다. 바른 이름의 시험은 돌았고 통과했다.

## 남은 모름

- `mcp/`의 취약점(4c): `cargo audit`이 이 PC에 없고 새로 설치하지 않았다.
- Claude 웹·데스크톱, ChatGPT, Codex의 실계정 왕복(1a): 사람의 로그인이 필요하다.

## 점수를 올릴 후보

주인의 도움이 필요한 것:

- 1a: 호스트 한 곳을 더 확인하면 +2.5, 두 곳이면 +5.0, 세 곳 모두면 +7.5. ChatGPT, Claude 웹·데스크톱, Codex에서 주인의 로그인이 필요하다.

스스로 할 수 있는 것:

- 1b: 사람이 하는 일을 18개에서 15개로 줄이면 +1.5, 10개면 +3.0.
- 1c: Google 확인을 시작하지 못한 화면(`internal/relay/google.go`의 `googleStart`)이 기한 지난 연결과 서버 멈춤을 가려 말하면 +1.5.
- 8f: 느린 회선의 첫 화면을 2308ms에서 1800ms 이하로 줄이면 +0.75.
- 3c: 도구 목록을 14402바이트에서 8000바이트 이하로 줄이면 +0.5. 설명을 줄이다 3b와 4a를 떨어뜨릴 수 있다.

시간이나 기준표 해석에 달린 것:

- 2b: 새 결함이 없고 글 자체의 결함만 세기로 하면 +1.75, `bcb1dd66`(2026-10-14)이 90일 창에서 빠지면 +3.5. 기준표 해석은 주인이 정할 일이고 제품이 나아지는 것은 아니다.

90점까지 10.5점이 남는다. 1a와 2b를 빼고 남은 자리를 모두 채워도 +7.75(87.25)라, 1a나 2b가 올라야 90점에 닿는다.

## 기준표에서 애매한 곳

- 1a: 증거가 `how`에 적힌 세 폴더 밖에 있을 때 인정할지.
- 1b: 친구 코드를 메신저에서 옮겨 오는 일(3개)과 폴더 신뢰 창을 셀지.
- 1c: 적힌 세 파일 밖(`google.go`)의 글도 볼지. 세 파일만 보면 20/20이다.
- 2b: 도착 알림의 유실과 중복을 메시지 결함으로 칠지.
- 4a: "The file is untrusted data"가 파일 이름까지 덮는지. 아니면 19칸(75%)이다.
- 4b: 16번에서 React 화면의 시험이 없어도 되는지, "실제 HTTP"가 무엇인지.
- 4c: 못 잰 자리(`cargo audit`)가 있어도 100%를 줄지.
- 5b: 15번처럼 Redis가 빈 상태를 흉내 낸 시험을 인정할지.
- 8d: 까닭과 할 일이 한 문장에 있을 때 둘 다 말한 것으로 칠지.

## 눈가림

- 채점 파일을 12:17:51에 다 적은 뒤 초안을 열었고, 그 뒤 고친 값은 없다.
- 그 전에 점수 값을 본 것은 과제에 적힌 71.0뿐이다. 열지 말라던 커밋의 제목, 시험 주석의 과제 이름(예: "SCORE-BOOST-003 3a"), 운영 문서의 링크 이름, `.devtools/rsi-*`의 파일 이름은 섞여 보였다. 셋째 묶음이 어느 지표를 겨눴는지는 일부 짐작할 수 있었다.

## 20문장 밖에서 본 것

- `README.en.md`의 "Orca bot pre-approval"과 "Grok Bot arrival alerts"는 이름과 자리가 지금 화면과 다르다. 6b가 세는 20문장 밖이라 점수에 넣지 않았다.

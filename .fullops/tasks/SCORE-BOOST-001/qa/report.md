---
title: SCORE-BOOST-001 검증 기록
status: approved
updated: 2026-12-30
owner: dev
tasks: [SCORE-BOOST-001]
summary: "막힌 연결 안내, 도구 인자 규칙, 신뢰하지 않는 이름 표시, 전달·파일 끊김 시험, README 바로잡기의 검증과 화면 전후"
---

# SCORE-BOOST-001 검증

점수 38.8의 근거 기록(회차 2026-12-30-05)에서 사용자에게 나아지는 것만 골랐다. 점수는 다른 세션이 잰다. DB 변경은 없다.

## 바뀐 것

| 지표 | 사용자에게 달라지는 것 | 확인 |
|---|---|---|
| 1b | Google 로그인 뒤 "클라이언트 연결 계속"을 누르지 않아도 동의 화면으로 넘어간다. Claude Code의 마지막 단계가 창을 열며 첫 메시지를 부탁하는 명령 하나가 된다. 동의와 승인은 그대로다 | 실제 Chromium에서 다른 사이트를 거쳐 돌아와도 Strict 세션 쿠키가 다음 화면에 실린다. `TestRemoteOAuthHTTP` |
| 1c | 앱이 받는 거절 다섯 가지(`invalid_grant`, `invalid_client_metadata`, `invalid_redirect_uri`, `invalid_request`, `temporarily_unavailable`)에 까닭과 다음 행동이 붙는다. 웹 안내의 "연결이 막혔을 때"가 같은 코드를 한국어와 영어로 설명한다 | `TestOAuthRefusalSaysCauseAndNextStep` |
| 3a | 크기와 개수 거절이 서버에 설정된 실제 숫자를 말한다. `knowslink_status`에 인자를 주면 인자를 받지 않는다고 알린다. DB 시계가 잠깐 뒤로 갔을 때의 거절이 잠시 뒤 다시 하라고 말한다 | `TestRefusalNamesTheConfiguredLimit`, `TestClockRefusalSaysToTryAgain` |
| 3b | 도구 인자마다 형식, 한도, 값을 얻는 곳이 적힌다. 새 enum이나 길이 제한은 없다. 목록은 11,893에서 14,181바이트가 됐다(상한 16,000) | `TestArgumentRulesAreTheServersOwn`: 설명에 적힌 숫자로 한도에서는 받고 하나 넘으면 거절하는지 서버에 물어본다 |
| 4a | 연결 목록과 보낼 상대 후보의 이름을 신뢰하지 않는 데이터라고 설명과 답 모두에서 알린다. 답에는 `untrusted` 칸만 더했다 | `TestNamesOfOthersAreMarkedUntrusted` |
| 2a, 5b | 동작 변경 없음. 막는다는 것을 실제 Postgres, Redis, HTTP로 보였다 | 아래 표 |
| 6a, 6b | README 두 언어가 "보낼 때마다 사람의 승인이 필요하다"고 틀리게 적은 것을 고쳤다. 도구 표는 도구 하나에 한 줄이다 | 코드 대조, 기준표의 명령으로 26칸 중 26칸 |

`key_exists`와 `invalid_signature`는 지원이 끝나는 로컬 연결 프로그램만 받는다. 그 프로그램은 코드를 보이지 않고 "연결 실패·만료 … 다시 시작하세요"라고 알리므로 화면을 만들지 않았다.

없는 id를 확인 처리해도 성공이라 답하는 것은 되풀이해도 안전하게 하려는 설계라 그대로 두었다.

## 새 통합 시험

| 시험 | 보인 것 |
|---|---|
| `TestReplyAtTheDeadline` | 만료 3초 전 답장은 원래 기한 안에 도착하고, 만료 뒤 답장은 거절되며 저장되지 않는다 |
| `TestConcurrentPullsTakeEachMessageOnce` | relay 둘에서 넷이 동시에 가져가도 12건이 한 번씩 간다 |
| `TestConcurrentReceivesLoseNothing` | 동시에 읽은 답을 합치면 빠진 것이 없고, 확인한 것은 다시 오지 않는다 |
| `TestRedisRestartLosesNoTruth` | Redis가 비고 연결이 끊겨도 바로 답하고, 잃은 메시지를 읽혔다고 하지 않는다 |
| `TestFileUploadCutOff` | 올리다 끊기면 목록, 알림, 디스크, 저장량에 남는 것이 없고 새 주소로 다시 올릴 수 있다 |
| `TestFileUploadWithOtherBytes` | 마지막 1바이트만 달라도 거절하고 남기지 않는다 |
| `TestFileExpiresBeforeReceipt` | 기한이 지나면 정리 전에도 받을 수 없다 |

제품 코드를 15가지로 일부러 틀리게 한 사본에서 해당 시험이 모두 실패했다. Redis 재시작은 저장소를 비우고 연결을 끊어 흉내 냈다. 컨테이너를 실제로 재시작하지는 않았다.

## 시험 결과

Go 단위 시험, 웹 시험 19개, Rust 시험 19개가 통과했다. 통합 시험 79개도 모두 통과했다(데이터베이스 셋으로 나눠 돌렸다). 기존 시험의 기대 값은 허락받은 `mcp/testdata/catalog.json`과 아래 기대 문구 두 곳만 바꿨다. 거절 여부, 오류 코드, 사유 코드는 그대로다(주인 답 2026-12-30: 문구만 친절해지는 변경은 묻지 않는다).

| 시험 | 부름 | 전 | 뒤 |
|---|---|---|---|
| `mcp_blackbox_integration_test.go` 199행 | `knowslink_status`에 `{"x":1}` | `Request refused` | `Request refused: this tool takes no arguments.` |
| `remote_internal_integration_test.go` 거절 반복문의 `{"x":1}` | 위와 같음 | `Request refused` | `Request refused: this tool takes no arguments.` |

이 PC의 CPU가 다른 작업으로 100%인 동안 두 시험이 흔들렸다.

- `TestValidCredentialCleanupFlood`: 고치기 전 코드도 같은 조건에서 실패했다(18번 중 1번 거절). PC가 한가할 때 다시 돌려 통과했다(18번 중 0번 거절).
- `TestMCPBlackboxModern`: DB 시계가 뒤로 가 `abnormal_clock`으로 한 번 거절됐다. 그 거절에 다음 행동이 없던 것을 고쳤고, 다시 다섯 번 돌려 모두 통과했다.

## 화면 전후

390과 1280, 한국어와 영어로 쟀다. 넘침, 잘림, 대비 미달은 앞뒤 모두 0이다. 접근성(axe)은 도구가 없어 재지 못했다.

![guide-ko-390-before.png](guide-ko-390-before.png) ![guide-ko-390-after.png](guide-ko-390-after.png) ![guide-ko-1280-before.png](guide-ko-1280-before.png) ![guide-ko-1280-after.png](guide-ko-1280-after.png)

"연결이 막혔을 때"를 연 모습:

![help-ko-390-after.png](help-ko-390-after.png) ![help-ko-1280-after.png](help-ko-1280-after.png) ![help-en-390-after.png](help-en-390-after.png) ![help-en-1280-after.png](help-en-1280-after.png)

## 확인하지 못한 것

- 실제 Google 계정으로 처음부터 끝까지 이어 가기, 실제 Claude Code 창에 거절 문구가 보이는 모습.
- 웹 첫 화면의 "메시지는 보낼 때마다 내가 승인합니다"도 서버가 강제하지 않는 말이다. 대표 문구라 바꾸지 않고 보고했다.

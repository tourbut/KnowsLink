---
id: handover-dev
title: "SCORE-BOOST-020-DEV — 연결이 막힌 세 코드의 까닭과 할 일을 두 언어로 보이고, 알림이 못 간 파일이 목록에 남는다는 시험을 더한다"
status: draft
updated: 2027-01-01
owner: dev
summary: "연결이 막힌 세 코드의 까닭과 할 일을 두 언어로 보이고, 알림이 못 간 파일이 목록에 남는다는 시험을 더한다"
key: SCORE-BOOST-020-DEV
role: dev
goal: "연결이 막힌 세 코드의 까닭과 할 일을 두 언어로 보이고, 알림이 못 간 파일이 목록에 남는다는 시험을 더한다"
base: bfe673d03ca38b9848f1a13f68191f2efe563d26
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-020-DEV — 연결이 막힌 세 코드의 까닭과 할 일을 두 언어로 보이고, 알림이 못 간 파일이 목록에 남는다는 시험을 더한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 두 가지. 오류 코드, 상태 코드, 동작은 그대로다. 거절 글이 붙어서 바뀌는 기존 기대 값(예: `device_test.go:220`의 본문 전체 비교)은 묻지 않고 맞추고 보고서에 모두 적는다. 다른 기존 기대 값이 바뀌면 바꾸지 말고 `ask`로 묻는다. 설치 묶음 게시(`adapters/releases`, 버전 올리기), DB 변경은 하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_550052e93cf0(여덟째 묶음). 로컬 앱으로 연결하다 막힌 사람이 까닭과 할 일을 자기 언어로 본다. 공격자에게 더 알려 주지는 않는다.

## 현재 상황과 확인 근거

- `internal/relay/device.go:129`의 `connectNext`에는 `invalid_signature`와 `key_exists`만 있다. `connectionResponse`를 거치는 답은 `/v1/connect/start`, `/v1/connect/poll`(`deviceAPI`), `member_agents.go:511`(prepare, complete)이다.
- 세 코드가 나오는 자리: `connections.go:231, 238`(invalid_auth: 시도가 없음, 기한 지남, 에이전트가 철회됨, 계정이 꺼짐), `device.go:46`(capacity: 기다리는 연결 2000개), `device.go:102, 106`(invalid_auth), `connections.go:248, 272`(sender_not_allowed: 다른 앱이거나 순서가 맞지 않음), `connections.go:291`(capacity: 에이전트의 키가 한도). 같은 자리의 429 `capacity`는 `capacity.go`의 `capacityResponse`가 내고 까닭이 없다.
- 로컬 앱: `adapters/src/core.ts:117`은 1~400자이고 제어·서식 문자가 없는 글만 보인다. `reasons.ts`의 `failureOf`는 `unexpected`일 때만 서버의 글을 붙인다. 동의가 끝난 시도는 서버가 무엇으로 거절하든 `unconfirmed`로 답하고 서버의 글을 버린다.
- 파일 알림: `files.go:587`은 글을 못 보내면 `notice: not_sent`로 답한다. 이것을 단언하는 시험이 없다. 없어진 쪽은 `files_integration_test.go:137` `TestFileRoundTrips`가 본다.

## 적용 기준과 예외

- **먼저 드러나는 것을 따진다.** 한 코드가 여러 까닭에서 나오면 글은 코드마다 하나이고, 있을 수 있는 까닭을 함께 말한다. 어느 까닭이었는지, 남의 계정이나 에이전트나 시도가 있는지는 글로도 답의 꼴로도 알 수 없어야 한다. 코드만으로 이미 알던 것보다 더 알려 주게 되면 그 자리는 그대로 두고 보고한다. 자리마다 표로 적는다: 누가 부를 수 있나, 지금 코드가 말하는 것, 새 글이 말하는 것, 판단.
- 글은 `connectNext`의 꼴을 따른다: 영어 다음 한국어, 까닭 한 문장과 할 일 한 문장, 합쳐 400자(UTF-16) 이하, 따옴표와 제어 문자 없음. 그 코드가 나오는 모든 자리에서 사실이어야 한다. `capacity`는 에이전트의 키 한도와 서버 전체의 한도가 섞여 있으니 둘 다 맞는 글로 쓰거나, 나눌 근거가 있으면 적는다.
- 같은 코드라도 연결이 아닌 자리(`/v1/send`, `/v1/pull`, `/files/` 등)의 답은 바꾸지 않는다. 429 `capacity`는 `/v1/connect/` 아래에서만 글을 더하는 것을 검토한다. `retry_at`은 그대로 둔다.
- 로컬 앱: 사람이 보는 답에 그 글이 나오게 한다. 지금 있는 `relayDetail`을 쓰고, 서버의 글은 이미 두 언어이니 `reasons.ts`에 같은 글을 또 만들지 않는다. `unconfirmed`에서는 상태와 까닭 코드, 에이전트, 이름을 그대로 두고 글만 덧붙이는 것을 검토한다. "다시 연결하면 먼저 이 시도를 확인합니다"와 새 글의 할 일이 서로 어긋나지 않는지, 실제로 다시 연결하면 그 시도가 끝나고 새 링크가 나오는지 `login.ts`를 읽고 확인한다. 어긋나면 알린다.
- 옛 설치본은 이 글을 보일 수도 안 보일 수도 있다. 어느 판부터 보이는지 적는다. 게시는 하지 않는다.
- 파일 시험: 실제 소켓 HTTP로 올리기까지 한다. 받는 쪽 대기 글을 한도까지 채워 알림 글만 못 가게 만들고, 답이 `state: sent`와 `notice: not_sent`이고 까닭이 그 한도이며, 받는 쪽의 `knowslink_file_list`에 파일이 있고, `knowslink_file_receive`로 받은 바이트가 같다는 것까지 단언한다. 보낸 쪽에 알림이 안 갔다는 것이 드러나는지도 본다. 시험이 지키는 것을 확인하려고 `fileReady`에서 알림 실패가 파일을 지우거나 오류로 끝나게 잠깐 망가뜨려 실패하는지 본다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/docs/evaluations/RSI-SCORE-2027-01-01-B7/evidence.md`의 "1c에서 깎인 셋"과 `confirm.md`의 1c와 5b

## 해야 할 일과 파일 소유권

- [ ] 드러나는 것 표와 세 코드의 글, 시험
- [ ] 로컬 앱이 그 글을 보이기와 시험(`adapters/src/reasons.ts`, `failure-reasons.test.ts`)
- [ ] 알림이 못 간 파일의 시험
- [ ] 새 시험마다 고치기 전 코드에서 실패하는지(파일 시험은 망가뜨려서) 확인해 보고서에 적는다
- 이 과제가 맡는 것: `internal/relay`의 제품 코드와 시험, `adapters/src/`, 걸리는 문서. 건드리지 않는 자리: `web/`, `internal/relay/*browser*`, `internal/relay/testdata/*browser*`(SCORE-BOOST-019-WEB이 맡는다)

## 완료 기준과 검증

- 확인 명령: 바꾼 부분의 `go test ./internal/relay -run …`, 걸리는 통합 시험, `adapters`의 시험, 끝에 `fullops lint` 한 번. 서로 기대지 않는 시험은 나란히 돌린다.
- 낮추지 않을 조건: OAuth authorize의 JSON 답(D204)은 그대로다. 위 범위 말고는 기존 시험의 기대 값을 바꾸거나 느슨하게 하지 않는다.
- 멈출 때: 동작이나 상태 코드를 바꿔야 할 때, 시험이 파일을 잃는 결함을 찾았는데 고침이 작지 않을 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-020-DEV/qa/report.md`(40줄 이하): 드러나는 것 표, 세 글의 전문, 앱이 보이는 글의 앞뒤, 맞춘 기존 시험 목록, 파일 시험과 망가뜨린 결과, 확인하지 못한 것

## 제약·협업·후속

- 연결을 시험할 때 진짜 `claude`가 불리지 않게 따로 만든 설정 폴더와 PATH를 쓰고, 먼저 어떤 실행본이 불리는지 확인한다.
- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-020-dev/`에만 두고, 만든 임시 폴더는 끝나면 치운다(D:가 14GB쯤 남았다). `.devtools`의 다른 폴더와 `mabu` 컨테이너는 건드리지 않는다. 도커는 `kl-score-boost-020-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지).
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포, 게시, 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-020-DEV/qa/report.md`
- 남은 일:

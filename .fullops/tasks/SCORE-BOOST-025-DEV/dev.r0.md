---
id: handover-dev
title: SCORE-BOOST-025-DEV — 로그인 주소의 JSON 거절에 까닭과 할 일 갖추기(1c)
status: draft
updated: 2027-01-02
owner: dev
summary: 로그인 주소의 JSON 거절에 까닭과 할 일 갖추기(1c)
key: SCORE-BOOST-025-DEV
role: dev
goal: 로그인 주소의 JSON 거절에 까닭과 할 일 갖추기(1c)
base: 7a1343c13de7940a58be75e0d28ed6f50b427615
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-025-DEV — 로그인 주소의 JSON 거절에 까닭과 할 일 갖추기(1c)

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 셋만. 상태, `error` 값, 헤더는 그대로다. 기존 시험은 견주는 글의 말만 바뀔 때 묻지 않고 맞춘다. 그때도 답 전체를 글자 그대로 견주고 "포함한다"로 느슨하게 하지 않는다. 상태, `error` 값, 답의 칸이 바뀌어 기존 시험이 깨지면 멈추고 lead에게 묻는다(D217의 답이 허락한 시험은 그 답대로). 배포, 병합, 기준표 변경, DB 변경, 새 의존성은 하지 않는다. 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 연결이 막히면 사람 화면이든 앱의 JSON이든 까닭과 다음 할 일을 말한다(채점 1c, 75%에서 100%로).

## 현재 상황과 확인 근거

- 채점 근거: `.fullops/docs/evaluations/RSI-SCORE-2027-01-02-B9/confirm.md`의 "초안과 갈린 1c", 20개 코드는 같은 폴더의 `confirm-blind.json`.
- `internal/relay/remote_auth.go`의 `authorizeNext`는 "KnowsLink cannot start this sign-in now." 다음에 할 일만 있다. 왜인지가 없다.
- `internal/relay/capacity.go`의 `admissionBody`는 `/remote/oauth/authorize`를 뺀다. 저장소가 멈추면 `503 {"error":"unavailable"}`뿐이다.
- 등록·토큰·authorize·`.well-known`은 본문을 읽지 못할 때(`bodyUnread`) `422 {"error":"invalid_json"}`뿐이고, 429(`capacityResponse`, `boundedHTTP`의 횟수 한도)에는 앱에도 HTML 화면을 준다.

## 적용 기준과 예외

- 1번: D204를 지킨다. 안쪽 까닭 넷(`invalid_schema`, `invalid_auth`, `capacity`, `unavailable`) 모두에 똑같은 글이고, 어느 까닭인지 글·상태·헤더로 새지 않는다. 까닭 문장은 넷 모두에 참이어야 한다. 한 까닭만 참인 단정("요청이 잘못됐다")은 안 되고, 있을 수 있는 까닭을 나란히 말하는 글은 된다. 까닭을 나누지 않는 대신 사실이 아닌 말을 하지 않는다. `invalid_request`와 400은 그대로다.
- 2번: 등록·토큰과 같은 `oauthNext` 글을 쓰되 authorize에도 참인지 본다. 저장소의 상태나 내부 이름은 드러내지 않는다. `text/html`을 받는 브라우저의 화면은 그대로다.
- OAuth의 `error_description`은 ASCII만, 따옴표와 역빗금 없이 쓴다(RFC 6749 5.2). 새 코드가 `oauthNext`에 들어가면 웹 안내(`web/src/mcp-guide.jsx`)에도 두 언어로 설명해야 하고 기존 시험이 이를 지킨다.
- 3번: 고치기 전에 표부터 만든다. 칸마다 코드 줄이나 시험을 근거로 적는다. `/v1/send`, `/mcp`, `/owner`, `/files`, `/install`, `revoke`는 연결 흐름이 아니라 그대로 둔다.
- 새 분기마다 시험을 둔다. 고치기 전 코드에서 실패하는지 확인한다.

D217의 답: 주인의 답은 아직 없다. 쿠어가 준 선은 이렇다.
- 가(503 `unavailable`인 authorize의 JSON)와 나(422 `invalid_json`인 등록·토큰·authorize·`.well-known`): 제품 코드와 새 시험은 미리 만들어 둔다. 기존 시험(`connect_refusal_test.go`의 214행과 229행 목록, `store_stopped_integration_test.go` 끝의 authorize 두 번)은 바꾸지 않고, 깨진 채로 커밋을 나눠 둔다. 주인의 답이 lead를 거쳐 오면 그때 답 전체를 글자 그대로 견주게 맞춘다. 가와 나의 커밋은 1번·다와 따로 두어 빼기 쉽게 한다. 그 밖이 모두 끝났는데 답이 없으면 `ask`로 lead에게 알리고 기다린다.
- 다(429): 지금 고친다. 등록·토큰과, `text/html`을 받지 않는 authorize에 JSON(`error`, `retry_at`, `error_description`)을 준다. 상태 429와 `Retry-After`는 그대로다. 브라우저로 연 authorize의 화면도 그대로다. 새 답은 전체를 글자 그대로 견주는 시험으로 지킨다. 만들다가 기존 시험이 하나라도 깨지면 바꾸지 말고 묻는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/docs/design-docs/module-design.md`의 연결 거절 부분

## 해야 할 일과 파일 소유권

- [x] 20개 코드 표(authorize, 등록, 토큰, 기기 연결 × 사람 화면, 앱 JSON)
- [x] 1번과 시험
- [x] 2번과 시험
- [x] 표에서 나온, 같은 까닭으로 빠진 자리와 시험
- [x] `module-design.md`와 코드 주석에서 "authorize는 JSON을 그대로 둔다"는 낡은 말 고치기
- 이 과제가 맡는 것: `internal/relay/remote_auth.go`, `capacity.go`, 그 시험, 필요하면 `web/src/mcp-guide.jsx`와 번역, `module-design.md`

## 완료 기준과 검증

- 목표 숫자: 표의 모든 칸에 까닭과 할 일이 있다. 남긴 칸은 까닭을 적는다.
- 확인 명령: `go test ./internal/relay`, 통합은 바꾼 것만(`TestStoppedStoreAnswersHTTP`, `TestConnectRefusalRecoveryHTTP`와 새 시험), 끝에 `fullops lint` 한 번. 전체 `verify-mvp`는 lead가 병합 앞에 한 번 돌리니 여기서는 돌리지 않는다.
- 무거운 것은 한 번에 하나만 돌리고, 메모리 커밋 여유가 6GB보다 적으면 기다린다. 도커 이름은 `kl-score-boost-025-dev-`로 시작하고 끝나면 이름으로 지운다.
- 멈출 때: 위의 묻는 조건에 닿을 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-025-DEV/qa/report.md`(표를 넣고 60줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-025-dev/`에만 둔다. 비밀값, `.env`, 키, 토큰은 읽지 않는다. 운영 서버에 접속하지 않는다. `mabu-*` 컨테이너와 워크트리는 건드리지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-025-DEV/qa/report.md`
- 남은 일: 없음. 독립 리뷰는 lead가 맡긴다.
- 산출물: D02(SAR-CONNECT-SIMPLE-001.md) 고칠 필요 없음 — 그 표의 `rate_limited`는 기기 연결 클라이언트의 실패 사유 코드이고, 이번 변경은 OAuth 로그인 주소 JSON의 `error_description`이라 그 문구와 동작이 바뀌지 않았다.
- 디자인 스킬: 없음(웹 연결 안내 `stuck` 목록에 글 줄만 더하고 고쳤다. 화면 구조·스타일은 바꾸지 않았다)

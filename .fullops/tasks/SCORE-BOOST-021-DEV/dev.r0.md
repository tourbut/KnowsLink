---
id: handover-dev
title: SCORE-BOOST-021-DEV — 연결 거절 20개 코드와 파일 끊김 20개 상황을 엄하게 훑어 모자란 글과 시험을 채운다
status: draft
updated: 2027-01-01
owner: dev
summary: 연결 거절 20개 코드와 파일 끊김 20개 상황을 엄하게 훑어 모자란 글과 시험을 채운다
key: SCORE-BOOST-021-DEV
role: dev
goal: 연결 거절 20개 코드와 파일 끊김 20개 상황을 엄하게 훑어 모자란 글과 시험을 채운다
base: 83ec632ac7c5843172fbc642f112651dd366145d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-021-DEV — 연결 거절 20개 코드와 파일 끊김 20개 상황을 엄하게 훑어 모자란 글과 시험을 채운다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 세 가지. 오류 코드, 상태 코드, 동작은 그대로다. 거절과 안내 글이 붙어서 바뀌는 기존 기대 값(예: `store_stopped_integration_test.go`의 등록·토큰 본문 비교)은 묻지 않고 맞추고 보고서에 모두 적는다. 다른 기존 기대 값이 바뀌면 바꾸기 전에 `ask`로 묻는다. 설치 묶음 게시, 기준표, DB 변경은 하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_ca6ba26413f7(아홉째 묶음). 연결이 막힌 사람이 어느 자리에서든 까닭과 할 일을 보고, 파일의 끊김은 시험이 결과를 통째로 지킨다. 채점마다 앞에서 짚지 않은 자리가 하나씩 새로 나왔으니, 이번에는 먼저 모두 훑는다.

## 현재 상황과 확인 근거

- 기준의 글: `.fullops/rsi/rubric.toml`의 `1c`와 `5b`의 `how`. 앞 채점의 근거: `.fullops/docs/evaluations/RSI-SCORE-2027-01-01-B8/confirm.md`(1c, 5b)와 `confirm-blind.json`(5b에서 센 시험의 이름). 20개 가운데 1c는 `unavailable`, 5b는 15번만 깎였다.
- 저장소가 멈췄을 때의 답은 `capacity.go:352` `admissionFailed`다. 기계가 읽는 자리는 모두 `respond(w, nil, err)`로 가서 `{"error":"unavailable"}`만 나온다: `/remote/oauth/register`, `/remote/oauth/token`, `/.well-known/…`, `/v1/connect/*`. 요청 도중 저장소가 멈춘 경우(`remote_auth.go`, `device.go`의 `fault("unavailable")`)도 있다.
- 여덟째 묶음에서 `connectNext`(device.go:129)에 다섯 코드의 두 언어 글을 넣었다. 그때 `/v1/connect/`의 429 `capacity`(`capacityResponse`)는 앱이 `rate_limited`로 이미 말한다고 보고 그대로 뒀다. 엄하게 읽으면 여기도 까닭 없는 JSON이다.
- `TestFileLimitsAndExpiry`(files_integration_test.go:382-390)는 `clear(st.Files)`로 기록만 지우고, 정리 뒤 남은 파일의 수만 본다.

## 적용 기준과 예외

- **먼저 훑는다(3번).** 코드를 고치기 전에 표 둘을 만든다.
  - 1c 표: 코드 20개마다 연결과 동의 도중 나오는 자리를 모두 찾는다. 사람이 보는 화면(한국어, 영어)과 앱이 읽는 JSON(`/v1/connect/*`, OAuth 등록·토큰·메타데이터·authorize)을 나눠 적고, 자리마다 까닭과 할 일이 둘 다 있는지 본다. 막기 전 단계(`capacity.go`의 admission, 요청 한도, 본문 읽기 실패)도 본다.
  - 5b 표: 상황 20개마다 시험 이름, 괄호 안의 결과 가운데 단언하는 것과 빠진 것, 실제 소켓 HTTP인지를 적는다. 시험의 이름이 아니라 단언을 읽는다. 비슷한 다른 상황이나 결과의 일부만이면 모자란 것이다. 남은 것의 수만 보고 무엇이 남았는지는 안 보는 단언, 상태를 흉내만 낸 것, HTTP를 거치지 않은 것을 특히 찾는다.
  - 모자란 것이 나오면 이 과제에서 함께 고친다. 고침이 크거나 동작을 바꿔야 하면 그 항목만 멈추고 `ask`로 알린다. 점수를 맞추려고 사실과 다른 글이나 지키는 것이 없는 시험을 만들지 않는다.
- **OAuth 등록과 토큰의 글은 영어 ASCII로만 쓴다.** RFC 6749 5.2는 `error_description`에 `%x20-21 / %x23-5B / %x5D-7E` 밖의 글자를 금지하고(MUST NOT), RFC 7591 3.2.2도 ASCII 글이라고 한다. 지금 있는 `oauthNext`가 그래서 영어다(`remote_auth.go:469`). 거기에 `unavailable`을 더하고 같은 길을 쓴다. 쿠어의 지시에는 두 언어로 적혀 있지만 lead가 표준을 확인하고 쿠어에게 알렸다. `/v1/connect/`의 글은 지금처럼 두 언어다(합쳐 UTF-16 400자 이하, 따옴표와 제어 문자 없음).
- 저장소가 멈춘 글은 서버가 지금 답하지 못한다는 것과 잠시 뒤 다시 하라는 것만 말한다. 저장소, 데이터베이스, Redis 같은 내부 이름과 상태는 드러내지 않는다. 요청이 이미 일부 처리됐을 수 있는 자리에서는 "바뀐 것이 없다"고 말하지 않는다(토큰 교환 도중 등). 토큰 교환이 실패한 뒤 같은 코드로 다시 해도 되는지 `remote_auth.go`를 읽고, 사실인 할 일만 쓴다.
- **authorize의 JSON 답은 바꾸지 않는다(D204).** 저장소가 멈췄을 때의 authorize JSON도 마찬가지다. 표에는 적고 "D204로 그대로 둠"이라고 쓴다.
- 연결이 아닌 자리(`/v1/send`, `/v1/pull`, `/mcp`, `/files/`, `/owner`, `/install`, `/web/api`)의 JSON은 바꾸지 않는다.
- 거절 글이 남의 계정이나 에이전트, 시도가 있는지를 더 알려 주게 되는 자리는 그대로 두고 보고한다. `connectNext`에 앞서 쓴 기준과 같다.
- 답에 칸이 하나 늘 때 이미 설치된 앱(0.1.11까지)과 OAuth 클라이언트가 깨지지 않는지 `adapters/src/core.ts`를 읽고 확인한다. 화면의 글이 모자라면 서버가 그리는 글과 `web/src`의 글(`app-text.js`, `view.js`, `i18n`)만 고친다.
- **Redis 시험(2번):** 이 시험이 띄운 Redis만 비운다. 다른 시험이 같은 Redis를 나눠 쓰는지 먼저 보고, 나눠 쓰면 따로 띄우거나 그 시험의 데이터베이스만 비운다. 차례: 실제 HTTP로 파일 둘 이상을 올림 → Redis를 비움(`FLUSHDB`) → relay의 서비스와 HTTP 서버를 새로 만듦(같은 파일 폴더) → 정리를 돌림 → 주인 없는 바이트는 모두 없고, 비운 뒤 새로 올린 파일은 남아서 받은 이름과 바이트가 보낸 것과 같고, 우리 것이 아닌 파일은 이름과 내용까지 그대로임을 단언한다. Redis를 비우면 파일 기록이 정말 사라지는지(기록이 Redis에 있는지 Postgres에 있는지) 먼저 확인하고, 운영에서 Redis가 비워졌을 때와 같은 상태인지 보고서에 적는다. 정리가 지우지 말아야 할 것을 지우거나 남길 것을 잃게 잠깐 망가뜨려 시험이 실패하는지 본다.
- 시험이 제품의 잘못을 찾으면 제품을 고친다.

## 차례와 PC 나눠 쓰기

- SCORE-BOOST-022-WEB이 같은 PC에서 화면 시간을 잰다. **lead가 "재기 끝"이라고 알릴 때까지** 읽기, 표 만들기, 코드와 시험 쓰기, 가벼운 단위 시험(`go test ./internal/relay -run <이름>`)만 한다. 도커, 통합 시험, 웹 빌드, lint는 그 뒤에 한다. 표를 다 만들면 `status`로 모자란 것의 수와 이름을 짧게 알린다(답을 기다리지 않는다).

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/rsi/rubric.toml`의 1c와 5b, `RSI-SCORE-2027-01-01-B8/confirm.md`, `.fullops/tasks/SCORE-BOOST-020-DEV/qa/report.md`의 드러나는 것 표

## 해야 할 일과 파일 소유권

- [x] 1c 표와 5b 표(고치기 전)
- [x] 저장소가 멈췄을 때 등록·토큰의 글, 표에서 나온 다른 자리의 글, 시험
- [x] Redis를 비운 뒤의 시험, 표에서 나온 다른 상황의 시험
- [x] 앞 리뷰의 low 셋: `connectNext`의 `capacity` 글이 서버 전체 한도에도 맞게, `sender_not_allowed` 글에 요청의 꼴이 틀린 경우, 연결이 아닌 자리에는 새 글이 붙지 않는다는 시험
- [x] 새 시험마다 고치기 전 코드나 망가뜨린 코드에서 실패하는지 확인해 보고서에 적는다 (일부 못 함: 5b 기존 시험에 더한 단언 1·4·5·8·13·17은 제품을 망가뜨려 확인하지 않음, 보고서에 적음)
- 이 과제가 맡는 것: `internal/relay`, `adapters/src/`, `web/src`의 글 파일(`app-text.js`, `view.js`, `i18n/`), 걸리는 문서. 건드리지 않는 자리: `web/`의 나머지(SCORE-BOOST-022-WEB이 맡는다)

## 완료 기준과 검증

- 확인 명령: 바꾼 부분의 단위·통합 시험, `adapters`나 `web/test`를 건드렸으면 그 시험, 끝에 `fullops lint` 한 번. 서로 기대지 않는 시험은 나란히 돌린다.
- 낮추지 않을 조건: 위 범위 말고는 기존 시험의 기대 값을 바꾸거나 느슨하게 하지 않는다.
- 멈출 때: 동작이나 상태 코드를 바꿔야 할 때, 파일을 잃는 결함을 찾았는데 고침이 작지 않을 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-021-DEV/qa/report.md`: 두 표(고치기 전과 뒤), 새 글의 전문, 맞춘 기존 시험, Redis 시험과 망가뜨린 결과, 그대로 둔 자리와 까닭, 확인하지 못한 것. 표 때문에 40줄을 넘어도 된다.

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-021-dev/`에만 두고, 만든 임시 폴더는 경로를 보고한다(지우는 것은 lead가 한다). `.devtools`의 다른 폴더와 `mabu` 컨테이너는 건드리지 않는다. 도커는 `kl-score-boost-021-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지).
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 운영 서버에 접속하지 않는다. 배포, 게시, 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-021-DEV/qa/report.md`
- 남은 일:
- 산출물: D02(SAR-CONNECT-SIMPLE-001.md) 고칠 필요 없음 — 그 표는 앱(adapters/src/reasons.ts)이 보이는 글이고, 서버 답에 error_description 칸만 더해 앱의 글과 동작이 그대로다
- 산출물: D05(interface-design.md) `/v1/connect/*`와 OAuth 입장 거절의 error_description을 적음

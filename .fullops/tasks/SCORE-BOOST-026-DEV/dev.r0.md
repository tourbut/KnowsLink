---
id: handover-dev
title: "SCORE-BOOST-026-DEV — Google에서 돌아온 뒤의 거절을 까닭마다 나누고, 없는 id의 메모리 시험과 README의 시험 기록 한 줄을 맞춘다"
status: draft
updated: 2027-01-02
owner: dev
summary: "Google에서 돌아온 뒤의 거절을 까닭마다 나누고, 없는 id의 메모리 시험과 README의 시험 기록 한 줄을 맞춘다"
key: SCORE-BOOST-026-DEV
role: dev
goal: "Google에서 돌아온 뒤의 거절을 까닭마다 나누고, 없는 id의 메모리 시험과 README의 시험 기록 한 줄을 맞춘다"
base: 7dedee01418b3de711ac57cace92047667e3a0be
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-026-DEV — Google에서 돌아온 뒤의 거절을 까닭마다 나누고, 없는 id의 메모리 시험과 README의 시험 기록 한 줄을 맞춘다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 셋만. 상태 코드, 세션, 쿠키, 다시 시도할 수 있는지는 그대로다. 기존 시험은 견주는 글의 말만 바뀔 때 묻지 않고 맞춘다. 그때도 답 전체를 견주는 것을 "포함한다"로 느슨하게 하지 않는다. 상태나 그 밖의 기대 값이 바뀌어야 하면 바꾸기 전에 멈추고 lead에게 `ask`로 묻는다. 배포, 병합, 기준표 변경, DB 변경, 새 의존성은 하지 않는다. 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 로그인이 거절되면 사람이 자기 까닭과 다음 할 일을 안다(채점 1c, 75%에서 100%로). 없는 id로 고치거나 지워도 다른 메모리가 그대로라는 것을 시험이 지킨다(5a, 75%에서 100%로).

## 현재 상황과 확인 근거

- 채점 근거: `.fullops/docs/evaluations/RSI-SCORE-2027-01-02-B10/confirm.md`의 "갈린 지표와 까닭" 1c, 5a.
- `internal/relay/google.go`의 `googleCallback` 끝: `result.Problem`이 남으면 `googleStopped(w, a, 403, "이 계정으로 로그인하거나 재확인할 수 없습니다. … 신규 가입 한도도 적용됩니다.")` 하나로 답한다. 기기 연결은 `connectFailure`가 이미 나눠 말한다.
- lead가 코드를 읽고 본 길(직접 다시 확인한다):
  - 원격 연결(`a.Remote`): `invalid_auth`(이 요청을 먼저 잡은 계정과 다름), `capacity`, `inactive`. `expired`는 대개 `consentRefused`로 먼저 나간다.
  - 웹 로그인: `expired`(Google이 답하는 동안 시도가 끝남), `capacity`, `inactive`
  - 재확인(`a.Member`가 있음): `identity_mismatch`. `signIn`이 "다른 계정"과 "하던 세션이 끝남"을 한 값으로 돌려준다.
  - 기기 연결에서 `connectFailure`가 ""를 돌려주는 값(`inactive`, `identity_mismatch`)도 이 글로 온다.
- 이 글은 `internal/relay/i18n_en_member.go`와 `web/src/i18n/dict.json`에도 있다.

## 적용 기준과 예외

- 1번
  - 먼저 표를 만든다: 길(원격 연결, 웹 로그인, 재확인, 기기 연결) × Problem 값마다 올 수 있는지, 지금 글, 새 글, 새로 드러나는 것이 있는지. 칸마다 코드 줄이나 시험을 근거로 적는다.
  - 까닭마다 그 까닭 하나와 할 일만 말한다. 할 일은 그 화면에서 실제로 되는 것이어야 한다(`googleStopped`가 길마다 보여 주는 단추와 맞춘다).
  - 지킬 선: Google 인증을 마친 본인에게 자기 일만 말한다. 다른 회원이 있는지, 어떤 이메일이 가입돼 있는지, 남은 가입 자리 수, 내부 이름(Problem 값, `capacity`, `inactive` 등)이 글, 상태, 헤더, 화면의 단추로 드러나면 안 된다. 특히 "다른 계정" 글은 지금 고른 계정이 회원이든 아니든 똑같아야 한다.
  - 나누면 그것이 드러나는 길이 있으면 그 길은 나누지 말고 까닭을 보고서에 적는다.
  - `identity_mismatch`의 두 까닭은 본인의 세션 이야기라 나눌 수 있어 보인다. `signIn`의 판정 순서와 부작용은 바꾸지 않고, 나누는 데 안쪽 값이 하나 더 필요하면 더해도 된다. 그 값을 읽는 모든 호출 자리(`member.go`의 이메일 로그인 포함)가 전과 같이 답하는지 본다.
  - 모르는 값이 오면 어느 까닭도 단정하지 않는 안전한 글로 답한다.
  - D204(로그인 시작 주소 `/remote/oauth/authorize`의 답은 까닭을 가리지 않는다)는 그대로다. `connectFailure`의 글도 그대로다.
  - 한국어와 영어 둘 다 넣고, 쓰지 않게 된 옛 글은 사전에서 지운다.
  - 시험: 길과 값마다 화면의 글과 상태를 견준다. "다른 계정" 글이 회원인 계정과 아닌 계정에 똑같은지, 모르는 값이 안전한 글로 가는지도 본다. 고치기 전 코드에서 실패하는지 확인한다.
- 2번: `memory_integration_test.go`나 `memory_loss_integration_test.go`의 방식대로 통합 시험 하나를 더한다. 같은 에이전트와 다른 에이전트에 다른 메모리를 두고, 없는 id로 고치기와 지우기를 한 뒤 답(상태와 코드), 두 에이전트의 다른 메모리의 글, 저장량 합계가 그대로인지 본다. 제품 코드를 잠깐 망가뜨려 시험이 실패하는지 확인하고 되돌린다. 시험이 제품의 결함을 드러내면 제품을 고치고 보고서 맨 위에 적는다.
- 3번: `README.en.md` 96행 "This repository has test records only for Grok Bot."와 `README.md` 100행 "이 저장소의 시험 기록은 Grok Bot만 있다."를 `.fullops/docs/operations/ops-guide.md`의 "실계정 연결 확인 기록 — 2026-12-30"에 맞춘다. Claude Code는 이미 해 둔 연결로 메시지를 주고받은 것이지 새 로그인을 확인한 것이 아니다. 그보다 넓게 말하지 않는다. Claude 웹·데스크톱, ChatGPT, Codex는 기록이 없다.
- 하지 않을 것: 친구 코드를 링크에 미리 채우기나 초대 링크, 첫 화면의 큰 변경(D208), 도구 설명 줄이기.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/docs/design-docs/module-design.md`의 로그인과 연결 거절 부분

## 해야 할 일과 파일 소유권

- [x] 길 × Problem 값 표
- [x] 1번 글 나누기(한국어, 영어)와 시험
- [x] 2번 시험
- [x] 3번 README 두 줄
- [x] `module-design.md`에 이 거절을 적은 자리가 있으면 맞추기
- 이 과제가 맡는 것: `internal/relay/google.go`, `identity.go`(안쪽 값이 필요할 때만), `i18n_en_member.go`, `web/src/i18n/dict.json`, 그 시험, 메모리 통합 시험, README 두 개

## 완료 기준과 검증

- 목표 숫자: 표에서 올 수 있는 모든 칸이 까닭 하나와 할 일을 말한다. 나누지 않은 칸은 까닭을 적는다.
- 확인 명령: `go test ./internal/relay`, 통합은 바꾼 것만(새 메모리 시험과 Google 로그인 시험), 끝에 `fullops lint` 한 번. 전체 `verify-mvp`는 lead가 병합 앞에 한 번 돌리니 여기서는 돌리지 않는다.
- 무거운 것은 한 번에 하나만 돌리고, 메모리 커밋 여유가 6GB보다 적으면 기다린다. 도커 이름은 `kl-score-boost-026-dev-`로 시작하고 끝나면 이름으로 지운다.
- 멈출 때: 위의 묻는 조건에 닿을 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-026-DEV/qa/report.md`(표를 넣고 60줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-026-dev/`에만 둔다. 비밀값, `.env`, 키, 토큰, 메시지, 메모리, 회원 내용은 읽지 않는다. 운영 서버에 접속하지 않는다. `mabu-*` 컨테이너와 워크트리는 건드리지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-026-DEV/qa/report.md`
- 남은 일:

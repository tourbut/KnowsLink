---
id: handover-dev
title: "SCORE-BOOST-023-DEV — 연결 거절의 남은 빈자리(8KB 초과 본문)에 글을 붙이고, 로컬 앱이 안내된 시각을 함께 보인다"
status: draft
updated: 2027-01-01
owner: dev
summary: "연결 거절의 남은 빈자리(8KB 초과 본문)에 글을 붙이고, 로컬 앱이 안내된 시각을 함께 보인다"
key: SCORE-BOOST-023-DEV
role: dev
goal: "연결 거절의 남은 빈자리(8KB 초과 본문)에 글을 붙이고, 로컬 앱이 안내된 시각을 함께 보인다"
base: 4a3dd626c5e35b813b5700043445f086502c503a
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-023-DEV — 연결 거절의 남은 빈자리(8KB 초과 본문)에 글을 붙이고, 로컬 앱이 안내된 시각을 함께 보인다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 셋만. 오류 코드, 상태 코드, 동작은 그대로다. 기존 시험의 기대 값은 글이 더해져 바뀌는 것만 맞추고 보고서에 적는다. 설치 묶음 게시와 배포는 하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 아홉째 묶음(쿠어 중계 msg_ca6ba26413f7). 연결이 막힌 사람이 어느 자리에서든 까닭과 할 일을 보고, "안내된 시각"이라고 말하면 그 시각도 보인다.

## 현재 상황과 확인 근거

- 리뷰 기록: `.fullops/tasks/SCORE-BOOST-021-DEV/reviews/65b36300fb13/report.md`의 발견 사항 1~3.
- `internal/relay/capacity.go:325`: 입장이 본문을 읽지 못하면(8KB 초과 등) `respond(w, nil, readErr)`로 답해 `/v1/connect/*`에서도 `{"error":"invalid_json"}`만 나간다. `device.go:141`의 주석과 021의 1c 표는 글이 붙는다고 적었다.
- `adapters/src/core.ts`의 `relayDetail`은 `[code] 글`만 돌려준다. `rate_limited`와 `agent_rate`의 글은 "안내된 시각"을 말하는데, `reasons.ts`의 `unconfirmed` 길과 `connect.ts`의 CLI는 시각을 보이지 않는다. 시각은 오류의 `message` 끝에 `retry_at=…`로 이미 있다.

## 적용 기준과 예외

- 1번은 `admissionBody`를 지나게 한다. 글은 `/v1/connect/`에만 붙고, 다른 주소의 답은 바이트까지 그대로다(`/v1/send`, `/mcp`, `/files/` 등). `TestAdmissionRefusalsSayNextStepOnlyWhileConnecting`에 이 길을 더한다. 8KB를 넘는 폼 POST가 브라우저에 JSON으로 나가는 것은 그대로 둔다.
- 2번은 `relayDetail` 한 곳에서 고쳐 두 자리가 함께 낫게 한다. `reasons.ts:77`의 시각 꼴(`2026-10-27 01:02 UTC`)을 다시 쓰고, 시각이 없으면 지금과 같은 글이다. `relayDetail`을 부르는 모든 자리를 찾아 시각이 두 번 보이는 곳이 없는지 본다. 서버가 준 값은 지금처럼 `/^[0-9TZ:.-]+$/`를 지난 것만 쓴다.
- nit: `remote_auth.go:712`의 `r`이 요청을 가리니 이름만 바꾼다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, 위의 리뷰 기록

## 해야 할 일과 파일 소유권

- [x] 1번과 시험, 2번과 시험, nit
- [x] 새 시험이 고치기 전 코드에서 실패하는지 확인
- [x] 021의 보고서가 아니라 이 과제의 보고서에 1c 표의 그 줄이 이제 맞다고 적는다
- 이 과제가 맡는 것: `internal/relay/capacity.go`, `remote_auth.go`(이름만), `adapters/src/`, 해당 시험

## 완료 기준과 검증

- 목표 숫자: 없음
- 확인 명령: `go test ./internal/relay`와 `npm test --prefix adapters`를 나란히, 끝에 `fullops lint` 한 번. 도커는 필요 없다.
- 멈출 때: 연결이 아닌 자리의 답이나 기존 기대 값을 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-023-DEV/qa/report.md`(25줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-023-dev/`에만 둔다. 비밀값, 키, 토큰은 읽지 않는다. 진짜 `claude`를 부르거나 운영 서버에 접속하지 않는다. 배포, 게시, 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-023-DEV/qa/report.md`
- 산출물: D03(architecture.md) 고칠 필요 없음 — `retry_at` backoff 동작은 그대로이고 글에 시각을 보일 뿐이다. D10은 module-design.md 153행에 반영했다.
- 남은 일: 병합 전 독립 리뷰(lead)

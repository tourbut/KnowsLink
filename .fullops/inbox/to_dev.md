---
id: handover-dev
title: SCORE-BOOST-024-DEV — 연결 거절의 호출 자리를 지키는 시험과 로컬 앱 시각 표시 바로잡기
status: draft
updated: 2027-01-01
owner: dev
summary: 연결 거절의 호출 자리를 지키는 시험과 로컬 앱 시각 표시 바로잡기
key: SCORE-BOOST-024-DEV
role: dev
goal: 연결 거절의 호출 자리를 지키는 시험과 로컬 앱 시각 표시 바로잡기
base: e07065e7f6e21622f5a5eb9e87ef3897c6df6d16
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-024-DEV — 연결 거절의 호출 자리를 지키는 시험과 로컬 앱 시각 표시 바로잡기

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 넷만. 서버의 동작과 답은 그대로다(1번은 시험만 더한다). 전부터 있던 시험의 기대 값은 바꾸지 않는다. 바꿔야 하면 멈추고 묻는다. 설치 묶음 게시, 배포, 병합은 하지 않는다. 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 연결이 막힌 사람에게 보이는 시각이 글과 맞고, 고친 자리를 누가 되돌리면 시험이 실패한다.

## 현재 상황과 확인 근거

- 리뷰 기록: `.fullops/tasks/SCORE-BOOST-023-DEV/reviews/5d96c2f004d1/report.md`의 발견 사항 1~4.
- `internal/relay/capacity.go:326`의 `bodyUnread` 호출을 `respond`로 되돌려도 relay 단위 시험이 모두 통과한다. 지금 시험(`connect_refusal_test.go:201`)은 `bodyUnread`를 직접 부른다.
- `adapters/src/core.ts`의 `relayDetail`은 `retry_at`이 있으면 언제나 시각을 붙인다. `capacity`의 글은 "몇 분 뒤 다시"인데 그 옆에 1초 뒤 시각이 붙는다. "안내된 시각"을 말하는 글은 `rate_limited`와 `agent_rate`뿐이다.
- `relayHttpError`는 `/^[0-9TZ:.-]+$/`만 봐서 `retry_at=1`도 `(1 UTC)`로 보인다.

## 적용 기준과 예외

- 1번: 실제 `s.Handler()`로 8KB를 넘는 `POST /v1/connect/start`를 보내 까닭과 할 일이 붙는지 본다. 데이터베이스 없이 단위 시험으로 되는지 먼저 보고, 안 되면 있는 통합 시험에 한 줄로 넣는다.
- 2번: 글이 시각을 말할 때만 시각을 붙인다.
- 3번: 시각의 꼴(`2026-10-27T01:02`로 시작하는 UTC 시각)이 맞을 때만 사람에게 보인다. 서버가 실제로 보내는 꼴(RFC 3339, 소수 초 포함)은 모두 지금처럼 통과한다. `retry_at=…`을 읽는 다른 자리(`inbox.ts`, `mcp-shared.ts`, `reasons.ts`)가 깨지지 않는지 본다.
- 4번: `module-design.md:153`의 "붙인다"와 "`retry_at`" 사이 마침표.
- 시각을 분으로 올리는 것은 하지 않는다. 기존 시험의 기대 값이 바뀌어 쿠어에게 물었고, 답이 오면 lead가 알린다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, 위의 리뷰 기록

## 해야 할 일과 파일 소유권

- [ ] 1번 시험. 326행을 `respond`로 되돌리면 실패하는지 확인하고 되돌린 것은 원래대로
- [ ] 2번, 3번과 시험. 고치기 전 코드에서 실패하는지 확인
- [ ] 4번
- 이 과제가 맡는 것: `internal/relay/connect_refusal_test.go`(또는 통합 시험 한 곳), `adapters/src/core.ts`와 그 시험, `module-design.md` 한 줄

## 완료 기준과 검증

- 목표 숫자: 없음
- 확인 명령: `go test ./internal/relay`와 `npm test --prefix adapters`를 나란히, 끝에 `fullops lint` 한 번. 1번이 통합 시험으로 가면 그 시험만 도커로 돌리고 `kl-score-boost-024-dev-` 이름을 쓴 뒤 이름으로 지운다.
- 멈출 때: 전부터 있던 기대 값이나 서버의 답을 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-024-DEV/qa/report.md`(25줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-024-dev/`에만 둔다. 비밀값, 키, 토큰은 읽지 않는다. 진짜 `claude`를 부르거나 운영 서버에 접속하지 않는다. `mabu-*` 컨테이너는 건드리지 않는다.
- 병합은 쿠어가 점수 확정을 알린 뒤에 lead가 한다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-024-DEV/qa/report.md`
- 남은 일:

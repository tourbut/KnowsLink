---
id: handover-dev
title: SAR-RECV-SENDER-NAME-001-DEV — 보안 리뷰 reject 수정
status: draft
updated: 2026-12-03
owner: dev
summary: 보안 리뷰 reject 수정
key: SAR-RECV-SENDER-NAME-001-DEV
role: dev
goal: 보안 리뷰 reject 수정
base: 8c3b30802f54465180845ca5ba38284a33551ad7
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-RECV-SENDER-NAME-001-DEV — 보안 리뷰 reject 수정

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 보안 리뷰 지적 4건 수정, 시험, D05 정합. 원래 과제 범위(받기 이름 표시·contacts·이름으로 보내기) 안에서만 고친다.
- 추가 승인이 필요한 행위: 인가·토큰 인증·DB 스키마 변경, 새 의존성, 운영 배포.

## 현재 상황과 확인 근거

- 리뷰 보고: `.fullops/tasks/SAR-RECV-SENDER-NAME-001-DEV/reviews/f7cd4caced24/report.md`(결론 reject, high 0). 먼저 이 보고를 읽는다.

## 해야 할 일과 파일 소유권

- [ ] medium 1(`adapters/src/text.ts:254` `resolvePeer`): 인자가 agent id 모양이면 이름 해석을 건너뛰고 그 id를 그대로 쓴다. 지금은 id 모양 이름을 가진 짝이 있으면 다른 id로 바뀌어 보내진다. 원격(Go/Rust) 해석도 같은 규칙인지 확인하고 맞춘다. 시험: id 모양 이름을 가진 짝이 있을 때 id 입력.
- [ ] medium 2(`text.ts:238` `contacts()`): 짝마다 따로 요청하는 1+N 전역 잠금 요청을 목록 조회 1회로 줄인다. 필요한 정보가 기존 API 한 번으로 오지 않으면, 최소 변경(기존 내부 API에 필드 추가)과 이유를 보고한다.
- [ ] low 1: 로컬 자리표시 이름을 D05와 맞춘다(문서 또는 코드, 근거 보고).
- [ ] low 2: 원격 이름의 Cf(형식 문자) 정리를 로컬과 같게 맞춘다.
- [ ] 시험 통과 발췌, qa 보고 갱신(40줄 안), lint 통과.

## 완료 기준과 검증

- adapters 시험·관련 Go·`cargo test` 통과, `fullops lint --from <base>` 통과. 수정 뒤 lead가 같은 보안 리뷰를 다시 배정한다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.

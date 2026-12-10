---
id: handover-dev
title: SAR-AGENT-REATTACH-001-DEV — 리뷰 medium F-01(원격 동의 이어 쓰기 기본 선택) 수정과 low 2 처리
status: draft
updated: 2026-11-30
owner: dev
summary: 리뷰 medium F-01(원격 동의 이어 쓰기 기본 선택) 수정과 low 2 처리
key: SAR-AGENT-REATTACH-001-DEV
role: dev
goal: 리뷰 medium F-01(원격 동의 이어 쓰기 기본 선택) 수정과 low 2 처리
base: 224b92415a62483add239af2edca1ac09299ae9f
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-AGENT-REATTACH-001-DEV — 리뷰 medium F-01(원격 동의 이어 쓰기 기본 선택) 수정과 low 2 처리

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-11-30
- From / To: coor(lead) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: SAR-AGENT-REATTACH-001-DEV 리뷰 지적을 고친다. 리뷰는 `.fullops/tasks/SAR-AGENT-REATTACH-001-DEV/reviews/a0a3688fbc2e/report.md`에 있고 결론은 accept, high 0, medium 1, low 2다. 되돌릴 수 있는 결정은 추천안으로 정한다. `fullops done`을 실행해도 된다.
- 추가 승인이 필요한 행위: 운영 배포, DB 마이그레이션, 보안 규칙 완화
- 상위 의도: [SAR-AGENT-REATTACH-001](../../docs/planning/intents/SAR-AGENT-REATTACH-001.md)

## 현재 상황과 확인 근거

- medium F-01: 원격 동의 화면이 '이어 쓰기'를 기본으로 고른다. 이 판단에 쓰는 클라이언트 이름은 클라이언트가 스스로 신고한 값(DCR `client_name`)이다. 피싱 클라이언트가 같은 이름을 대면, 주인이 그대로 동의하기만 해도 기존 agent의 연결을 가져갈 수 있다.
- low 1: 원격 교체가 코드 교환 전에 실행된다. 교환이 실패하면 기존 연결은 이미 끊긴 상태가 된다.
- low 2: grant 생성 규칙의 코드 주석과 D05가 서로 맞지 않는다.

## 해야 할 일

- [ ] F-01: 원격 동의 화면에서는 이어 쓰기를 기본으로 고르지 않는다. 이어 쓰려면 주인이 목록에서 agent를 직접 골라야 한다. 이어 쓰기를 고르면 짧은 경고를 보인다: "이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다." 문구는 ko와 en을 모두 쓴다. 로컬 setup-connect 쪽은 지문 확인이 있으므로 지금 기본값을 유지해도 된다. 다르게 정하면 근거를 적는다.
- [ ] low 1: 교체를 코드 교환이 성공한 뒤로 옮길 수 있으면 옮긴다. 복잡하면 그대로 두고, 이유와 영향(가용성만 해당하고 보안 영향은 없음)을 D07에 한 줄 적는다.
- [ ] low 2: 주석과 D05를 실제 동작에 맞춘다.
- [ ] 표적 테스트: 원격 동의 화면의 기본값이 '새 에이전트'인지 확인한다. low 1을 고쳤다면 그 테스트도 둔다.

## 완료 기준과 검증

- `fullops lint --from <base>` 통과. 결과는 `tasks/SAR-AGENT-REATTACH-001-DEV/qa/report.md`에 수정 절로 덧붙인다.

## 제약·협업·후속

- 범위 밖: 웹 rotate가 원격 agent 키를 폐기하는 기존 동작(별도 판단), README·웹 문구 정리(다음 과제)
- 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

---
id: handover-dev
title: SAR-ORCA-GRANT-UX-001-DEV — grant 화면 재인증 실패를 일반 오류 화면 대신 같은 화면의 분명한 안내로 보인다
status: draft
updated: 2026-11-30
owner: dev
summary: grant 화면 재인증 실패를 일반 오류 화면 대신 같은 화면의 분명한 안내로 보인다
key: SAR-ORCA-GRANT-UX-001-DEV
role: dev
goal: grant 화면 재인증 실패를 일반 오류 화면 대신 같은 화면의 분명한 안내로 보인다
base: 2085a71f63d4abe7dac3dbe5445e507971a5f3df
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-GRANT-UX-001-DEV — grant 화면 재인증 실패를 일반 오류 화면 대신 같은 화면의 분명한 안내로 보인다

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-11-30
- From / To: coor(lead) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인이 승인한 순서 ⑤다. 되돌릴 수 있는 결정은 추천안으로 정한다. 검사를 통과한 병합은 lead가 바로 push하므로 `fullops done`을 실행해도 된다.
- 추가 승인이 필요한 행위: 운영 배포, DB 마이그레이션, grant 보안 규칙 변경. 보안 규칙은 다음과 같고 바꾸지 않는다.
  - 생성·철회는 주인 웹 세션에서만 하고 5분 재인증을 거친다.
  - agent API와 `confirmed:true`로는 만들 수 없다.
- 상위 의도: [SAR-ORCA-BOT-001](../../docs/planning/intents/SAR-ORCA-BOT-001.md)

## 현재 상황과 확인 근거

- 문제(`.fullops/tasks/SAR-ORCA-BOT-001-OPS/qa/report.md` 148행): grant 생성·철회는 5분 재인증이 필요하다. 재인증 없이 제출하면 일반 '오류' 페이지만 뜨고 목록은 그대로다. 사용자는 왜 실패했는지 모른다.
- 같은 '내 에이전트' 화면의 routine 폼(SAR-GROK-WAKE-002-DEV)은 이 문제를 이미 피했다(`.fullops/tasks/SAR-GROK-WAKE-002-DEV/qa/report.md` 32행).
  - 재인증 없음(403)·형식 오류(422)·동의 없음이면 화면을 다시 그리고 맨 위에 `role="alert"` 오류를 보인다.
  - 재인증 전이면 절 안에 '로그인 다시 확인' 버튼을 미리 보인다.
- 운영 grant 3개의 만료는 2026-12-28T05:08Z다. 주인이 그 전에 다시 만들어야 한다.

## 적용 기준과 예외

- 새 스타일이나 컴포넌트를 만들지 않는다. routine 폼과 같은 패턴을 grant 생성·철회에 쓴다.
- 문구는 ko와 en을 모두 쓴다.
- 표적 테스트만 둔다. designer 검수는 배정하지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`
- `internal/relay/human_http.go`(`grant-create`·철회, `reauthWindow`, routine-set 처리), `human_pages.go`, `i18n_*`

## 해야 할 일과 파일 소유권

- [ ] grant 생성·철회가 재인증 없음, 형식 오류, 동의 없음으로 실패하면 '내 에이전트' 화면을 그대로 다시 그린다. 맨 위에 `role="alert"`로 이유와 다음 행동을 보인다. 입력값은 가능하면 유지한다.
- [ ] 재인증 전이면 grant 절 안에 '로그인 다시 확인' 버튼을 미리 보인다(routine 절과 같게).
- [ ] grant 목록에 만료일이 보이는지 확인한다. 안 보이면 보이게 하고, 만료 7일 이내면 '곧 만료, 다시 만들어 주세요' 정도를 보인다. 만료 전 연장 기능은 새로 만들지 않는다. 필요하면 보고에 추천만 적는다.
- [ ] 문서: D05, D07에 해당 절이 있으면 짧게 고친다.

## 완료 기준과 검증

- 표적 테스트:
  - 재인증 없는 생성·철회 → 같은 화면 + alert, grant 변화 없음
  - 재인증 뒤 생성 성공 → 목록에 보임
  - 만료 표시
- `fullops lint --from <base>` 통과. 결과는 `tasks/SAR-ORCA-GRANT-UX-001-DEV/qa/report.md`에 적는다.

### UI 작업의 디자인 기준과 검증

- routine 절과 같은 구조·컴포넌트·문구 톤을 쓴다. 새 스타일 없음.

## 갱신할 산출물

- D05, D07(해당 시)

## 기대 산출물

- 코드, 표적 테스트, qa 보고

## 제약·협업·후속

- 범위 밖: Skills(⑥), SDK 2.x(⑦), Dots(주인 결정으로 제외)
- 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다. 남은 일에는 배포 뒤 주인 단계(12-28 전 grant 재생성)를 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

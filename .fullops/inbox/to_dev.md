---
id: handover-dev
title: INGRESS-CLAUDE-ROUTINE-001 — 적용 스크립트가 도착 알림 조회 실패를 정상으로 넘기지 않게 고친다
status: approved
updated: 2026-12-27
owner: dev
summary: 적용 스크립트가 도착 알림 조회 실패를 정상으로 넘기지 않게 고친다
key: INGRESS-CLAUDE-ROUTINE-001
role: dev
goal: 적용 스크립트가 도착 알림 조회 실패를 정상으로 넘기지 않게 고친다
base: 424019b951b6a307344b0cea1b7440f6342a2dbd
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# INGRESS-CLAUDE-ROUTINE-001 — 적용 스크립트가 도착 알림 조회 실패를 정상으로 넘기지 않게 고친다

같은 과제의 후속은 이 본문에 반영한다.

- 작성일: 2026-12-27
- From / To: lead(main 창) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on(작은 수정이라 나누지 않는다)
- 승인된 범위: 1차(`dev.r0.md`)와 같다.
- 추가 승인이 필요한 행위: 1차와 같다. 운영 서버에 닿지 않는다.
- 상위 의도: 없음
- 병합 책임자 / 기본 브랜치: lead / main

## 현재 상황과 확인 근거

lead가 `424019b9`를 읽었다. 규칙, 검사, 1초 측정 간격(지시의 0.5초 대신)은 그대로 받는다. 적용 스크립트에 고칠 것이 하나 있다.

- `apply` 끝에서 `back_again`이 실패하면 `again`이 `?/?`가 된다. 앞뒤가 같아서 `[ "${again%/*}" = "${again#*/}" ]`가 참이 되고, 첫 실패에서 바로 멈추며 경고도 나오지 않는다.
- `BEFORE=$(streams || true)`는 적용 전 조회가 실패해도 빈 값이 되어 `0/0`으로 정상처럼 끝난다.

## 적용 기준과 예외

공통 기준은 `.fullops/guide/rules/common/README.md`. 예외 없음.

## 먼저 읽을 문서

- `.fullops/tasks/INGRESS-CLAUDE-ROUTINE-001/dev.r0.md`

## 해야 할 일과 파일 소유권

소유: `.fullops/tasks/INGRESS-CLAUDE-ROUTINE-001/qa/`의 스크립트와 `report.md`.

- [ ] 적용 전 조회가 실패하면 live를 바꾸기 전에 멈춘다.
- [ ] 적용 뒤 조회가 실패하면 90초 안에서 다시 시도하고, 끝까지 못 읽으면 WARNING으로 알린다. 되돌리지는 않는다.
- [ ] 다른 동작은 바꾸지 않는다.

## 완료 기준과 검증

- `bash -n`과 1차의 가짜 도구로 세 경우를 돌린다: 정상 적용, 적용 전 조회 실패(live와 백업에 변화 없음, 재시작 없음, 0이 아닌 코드), 적용 뒤 조회 실패(WARNING, 적용 유지). 결과를 `qa/report.md`에 절로 덧붙인다.
- `fullops lint --from 424019b951b6a307344b0cea1b7440f6342a2dbd` 통과. 새 스크립트 `sha256`을 완료 보고에 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

1차와 같다. 이 수정 뒤 다른 세션이 독립 리뷰를 한다.

## 갱신할 산출물

없음.

## 기대 산출물

고친 스크립트, `qa/report.md`의 덧붙인 절.

## 제약·협업·후속

주인이 기다리고 있다. 이 두 줄만 고친다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/<과제 키>/qa/report.md`(역할별로 나눈 키는 `<키>-DEV` 그대로) 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다. 다른 역할의 후속(예: tester 독립 QA)은 `fullops done --followup "<역할>: <글>"`로 넘기면 병합할 때 PLANS.md `## 완료 보고 후속 요청`에 등재된다.
UI 파일을 바꿨으면 `디자인 스킬: <스킬>(<단계>), …`나 `디자인 스킬: 없음(<사유>)` 한 줄을 적는다(R-12).
결함을 고쳤으면 `같은 꼴: <찾은 명령> → <결과>` 한 줄로 같은 결함이 다른 자리에도 있는지 찾은 것을 적는다. 찾지 않았으면 `같은 꼴: 없음(<사유>)`이다.
lint DEP-001이 있으면 파일별 의존성 변경 여부·필요성·표준 라이브러리 대안을 적는다. 의존성 변경이 없으면 그 근거를 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/dev` / 0ec24ed0
- 변경 이유: 도착 알림 조회 실패가 `?/?`·빈 값으로 정상처럼 끝나던 두 곳을 고쳤다.
- 적용 전 조회 실패: 백업·live 쓰기 전에 멈춘다. 적용 뒤 조회 실패: 90초 안에서 다시 읽고, 끝까지 못 읽으면 WARNING, 되돌리지 않는다. `back_again`이 조회 실패를 1로 돌려준다.
- 스크립트 sha256: `a640cef31a67f7494c4674e94ced36aa8b23d441cf137aa3e7265cf946e0ebdb`
- 검증: `bash -n`, 가짜 도구 세 경우(정상, 적용 전 실패, 적용 뒤 실패) 기대대로, `fullops lint --from 424019b9` 통과. 상세는 [qa/report.md](../tasks/INGRESS-CLAUDE-ROUTINE-001/qa/report.md) 2차 절.
- 같은 꼴: 이 스크립트에서 `|| true`·`|| echo`로 실패를 삼키는 곳을 찾았다. 남은 곳은 `code()`(상태 코드가 비면 판정이 실패함)와 `git fetch`(뒤의 ancestor 검사가 막음)뿐이다.
- 남은 일: 독립 리뷰, lead 병합, 운영 적용.

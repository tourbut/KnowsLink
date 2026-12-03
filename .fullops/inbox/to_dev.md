---
id: handover-dev
title: SAR-PEER-NAME-EVENTS-FIX-001-DEV — ID 모양 이름 발송과 자동 수신 off일 때 Events 동작 수정
status: draft
updated: 2026-12-03
owner: dev
summary: ID 모양 이름 발송과 자동 수신 off일 때 Events 동작 수정
key: SAR-PEER-NAME-EVENTS-FIX-001-DEV
role: dev
goal: ID 모양 이름 발송과 자동 수신 off일 때 Events 동작 수정
base: d56908ef75c3041fcf8d5b4a12b680b0192fc5d4
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PEER-NAME-EVENTS-FIX-001-DEV — ID 모양 이름 발송과 자동 수신 off일 때 Events 동작 수정

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/text.ts`·`mcp.ts`·`orca-host.ts`(필요 시), 원격 이름 해석(Go `remote_tools.go`)의 같은 규칙, 시험, D05.
- 추가 승인이 필요한 행위: 인가·토큰·DB 변경, 운영 배포, 설치 묶음 재게시.
- 근거: tester 실측 `.fullops/tasks/SAR-MCP-EVENT-LIVE-001-TESTER/qa/report.md` 29~30행(D-LV-01, Events 미동작).

## 현재 상황과 확인 근거(lead 확인)

1. 이름 발송 403:
   - `text.ts` 253행 `resolvePeer`가 `AGENT`(`core.ts` 54행, `/^[a-z][a-z0-9_:-]*$/`)에 맞는 입력을 무조건 ID로 쓴다. 그래서 `events-test-a` 같은 소문자 ASCII 이름은 ID로 보내져 403 `sender_not_allowed`가 난다.
   - 이것은 SAR-RECV-SENDER-NAME-001 리뷰 수정의 대가였다. 그 리뷰가 막으려던 것은 "ID 모양 이름을 가진 짝 때문에 다른 ID로 바뀌어 보내지는" 오발송이다.
2. Orca 설치본의 Events 미동작:
   - `orca-host.ts` 143행이 Orca 설치본 기본값을 `KNOWSLINK_AUTO_RECEIVE=off`로 둔다. Orca watch가 따로 받기 때문이다.
   - 그런데 `mcp.ts` 293행 근처에서 stdio Events push가 이 자동 수신 여부에 묶여 있다. 그래서 Events를 선언하고 구독해도 heartbeat만 오고 event는 0건이다.

## 해야 할 일

- [ ] 이름 해석 규칙을 바꾼다. 입력이 contacts의 agent ID와 정확히 같으면 그 ID로 보낸다. 아니면 이름이 유일하게 맞을 때 그 ID로 보낸다. 둘 다 아니면 지금처럼 거절하고 후보를 보여 준다.
  - contacts에 없는 ID 모양 입력을 지금처럼 그대로 보낼지(승인되지 않은 상대는 relay가 거절)는 근거를 적어 정한다.
  - 리뷰가 막은 오발송(어떤 짝의 이름이 다른 짝의 ID와 같을 때)은 ID 일치를 먼저 보므로 생기지 않아야 한다. 시험으로 보인다.
  - 원격(Go) 해석도 같은 규칙으로 맞춘다.
- [ ] Events push를 자동 수신과 떼어 낸다. 클라이언트가 Events를 선언하고 구독하면, 자동 수신이 off여도 도착 신호를 보낸다. 본문 저장이나 announce는 하지 않는다.
  - Orca watch와 MCP가 같은 agent의 relay 스트림을 둘 다 열 때 agent당 상한 2에 걸리지 않는지 확인한다. 걸리면 방법을 보고한다.
- [ ] 시험:
  - `events-test-a` 같은 이름으로 발송
  - ID 입력
  - 어떤 이름이 다른 짝의 ID와 같은 경우
  - 자동 수신 off에서 Events 구독 시 event 수신
  - 미선언 클라이언트는 무변화
- [ ] D05 갱신, qa 보고(40줄 안). 운영 반영 범위(relay·로컬 adapter 재설치·묶음 0.1.3)를 적는다.

## 완료 기준과 검증

- adapters 시험·관련 Go 시험 통과, `fullops lint --from <base>` 통과. 병합 전 보안 리뷰 1회(lead가 배정, 이름 해석 규칙 변경 때문).

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.

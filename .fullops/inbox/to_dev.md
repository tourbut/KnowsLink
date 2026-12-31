---
id: handover-dev
title: INBOX-STORE-RACE-001-DEV — 같은 메시지를 동시에 저장해도 받기가 실패하지 않고 글이 사라지거나 두 번 보이지 않게 한다
status: draft
updated: 2026-12-31
owner: dev
summary: 같은 메시지를 동시에 저장해도 받기가 실패하지 않고 글이 사라지거나 두 번 보이지 않게 한다
key: INBOX-STORE-RACE-001-DEV
role: dev
goal: 같은 메시지를 동시에 저장해도 받기가 실패하지 않고 글이 사라지거나 두 번 보이지 않게 한다
base: 0bd7e1236a9ed4db41bde2054a36f1c0e909b405
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# INBOX-STORE-RACE-001-DEV — 같은 메시지를 동시에 저장해도 받기가 실패하지 않고 글이 사라지거나 두 번 보이지 않게 한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: `adapters/`의 로컬 받은 편지함 저장을 고치는 것까지다. 서버(`internal/`), 데이터베이스, 의존성은 바꾸지 않는다. migration이 필요하면 멈추고 묻는다. 배포와 병합은 하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 지시 msg_d22cb95862d1. 같은 메시지를 동시에 저장해도 받기가 실패하지 않고, 메시지가 사라지거나 두 번 보이거나 두 번 알리지 않는다.

## 현재 상황과 확인 근거

- `adapters/src/inbox.ts`의 `Inbox.store`는 `<id>.json.<pid>.tmp`를 `open(wx)`로 만든다. 같은 프로세스에서 같은 id를 동시에 저장하면 둘째가 EEXIST로 던지고, 사용자는 받기 실패(`failed`)를 본다.
- SCORE-BOOST-007-DEV가 자동 받기의 시작과 손으로 받기를 줄 세워 가장 흔한 길은 막았다. 그러나 `mcp-text.ts`의 받기가 `autoStarted()`를 지난 뒤 새 연결이 끝나 `startAuto`가 돌면 아직 나란히 저장할 수 있다(그 과제의 독립 리뷰 low 1).
- `store`를 부르는 곳: `inbox.ts`(자동 받기 tick), `mcp-text.ts`, `orca.ts`, `text.ts`. 부르기 전에 모두 다시 찾아본다.

## 적용 기준과 예외

- 임시 파일 이름만 다르게 하는 것으로는 부족하다. 두 저장이 모두 `true`를 돌려 알림이 두 번 가고, 먼저 저장된 글을 `take()`가 읽은 뒤 늦은 rename이 `.json`을 되살려 같은 글이 두 번 보인다.
- 저장이 실패하면 나란히 기다리던 쪽도 성공으로 답하면 안 된다. 성공으로 답하면 relay에 받았다고 알려(ACK) 메시지가 사라진다. 실패한 뒤의 다음 저장은 다시 될 수 있어야 한다.
- 다른 프로세스와의 동작(pid가 다른 임시 파일, `.read`, `.wake`, prune)은 지금보다 나빠지지 않아야 한다. 다른 프로세스끼리도 같은 틈이 있으면 작은 변경으로 막을 수 있는지 보고, 크면 고치지 말고 보고서에 적는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- `.fullops/tasks/SCORE-BOOST-007-DEV/qa/report.md`와 그 리뷰 `reviews/7deda0d77e31/report.md`

## 해야 할 일과 파일 소유권

- [ ] `adapters/src/inbox.ts`의 `store`에서 근본을 한 번에 고친다. 부르는 곳마다 고치지 않는다.
- [ ] 가까운 시험(`inbox-files.test.ts` 또는 `inbox-retry.test.ts`)에 더한다: (1) 같은 id를 동시에 여러 번 저장하면 던지지 않고 정확히 하나만 `true`다, (2) 동시 저장과 `take()`가 섞여도 글은 한 번만 나온다, (3) 앞 저장이 실패하면 기다리던 쪽도 성공으로 답하지 않고, 그다음 저장은 성공한다, (4) 다른 id의 저장은 서로 막지 않는다.
- [ ] 007이 넣은 줄 세우기(`autoStarted`)는 그대로 둔다. 이제 필요 없어 보이면 지우지 말고 보고서에 적는다.

## 완료 기준과 검증

- 목표 숫자: 새 시험이 고치기 전 코드에서 실패하고, 고친 뒤 20번 되풀이해 실패 0.
- 확인 명령: 어댑터 시험(받은 편지함 관련과 `connect-simple.test.ts`), `python3 scripts/make.py lint`, 전체 `make test`는 `fullops lint`가 돌리는 것으로 한 번.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다. 필요하면 바꾸기 전에 `ask`로 묻는다. 시험은 시간을 기다리는 대신 순서를 정해 재현한다.
- 멈출 때: 데이터베이스나 서버 변경이 필요할 때, 파일 형식을 바꿔야 해서 이미 저장된 글을 못 읽게 될 때.

## 갱신할 산출물

- `tasks/INBOX-STORE-RACE-001-DEV/qa/report.md`(40줄 이하)

## 제약·협업·후속

- 다른 세션이 이 PC에서 점수를 재고 있다. 무거운 시험은 한 번에 하나만 돌리고, 도커와 `verify-mvp`는 돌리지 않는다. 그 세션과 다른 과제의 `.devtools` 폴더와 컨테이너는 건드리지 않는다. 점수 이야기를 다른 세션에 전하지 않는다.
- 도구와 임시 산출물은 `D:/workspace/KnowsLink/.devtools/inbox-store-race/`에만 둔다. 이 PC의 진짜 받은 편지함과 연결 폴더는 열지 않고 임시 폴더로만 시험한다. 비밀값과 메시지 내용은 읽지 않는다.

## 완료 보고

- 증거: `tasks/INBOX-STORE-RACE-001-DEV/qa/report.md`
- 남은 일:

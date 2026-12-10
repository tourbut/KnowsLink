---
id: handover-web
title: RSI-74 — Inbox 저장 실패 때 임시 파일을 지워 다음 시도에서 저장되게
status: draft
updated: 2026-12-10
owner: web
summary: Inbox 저장 실패 때 임시 파일을 지워 다음 시도에서 저장되게
key: RSI-74
role: web
goal: Inbox 저장 실패 때 임시 파일을 지워 다음 시도에서 저장되게
base: a2007548892a8ce47177d2e18c3e1071db90e64a
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-74 — Inbox 저장 실패 때 임시 파일을 지워 다음 시도에서 저장되게

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/inbox.ts`의 `Inbox.store`(약 31~47행), 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. 시험이 rename 실패를 주입할 최소 이음매(기본값은 지금 동작)는 허용. 추가 승인이 필요한 행위: 기존 inbox 시험 수정, store의 반환 의미(이미 있으면 false) 변경, ACK 순서·prune 규칙 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-74. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: 수신 경로는 RSI-56·66을 한 web. ops는 0.1.9 릴리스 준비 중이라 묶음 파일을 바꾸면 안 되므로, 이 과제는 0.1.9 뒤 판에 들어간다.

## 현재 상황과 확인 근거

- `store`는 `<id>.json.<pid>.tmp`를 `open(wx)`로 만든다. `writeFile`·`sync`·`close`·`rename` 가운데 하나가 실패하면 tmp가 남는다. 같은 프로세스가 lease 만료 뒤 같은 메시지를 다시 받으면 `open(wx)`가 EEXIST로 매번 실패한다. prune은 1시간 지난 tmp만 지운다(약 107행).
- store가 ACK보다 먼저라 ACK가 나가지 않고, relay는 시도 상한 뒤 envelope를 지운다. Windows에서 백신·색인기의 일시 EPERM/EBUSY가 이 메시지에는 영구 실패가 된다.

## 해야 할 일과 파일 소유권

- [ ] 쓰기·동기화·rename 중 실패하면 tmp를 지우고(지우기 실패는 무시) 원래 오류를 다시 던진다. 성공 경로·반환값은 그대로.
- [ ] 새 시험: 임시 Inbox 폴더에서 rename을 한 번만 실패시킨 뒤 같은 메시지를 다시 store하면 true, `<id>.json`이 있고 tmp가 남지 않는다. 첫 실패는 오류로 올라온다.

## 완료 기준과 검증

- `cd adapters; npm test` 전부(기존 inbox 시험 포함), `npm run check` 통과(Node 22.22.2).
- `fullops lint --from a2007548892a8ce47177d2e18c3e1071db90e64a` ERROR 0, `fullops rsi check RSI-74` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-74/qa/report.md --task RSI-74`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/inbox.ts`, 새 시험, `.fullops/tasks/RSI-74/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 시험은 임시 폴더만 쓴다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-74/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### RSI-74 완료 보고 (web)

- 브랜치 / SHA: `fullops/web` / 이 보고 커밋(코드 커밋 `fix(adapters): Inbox.store 실패 때 임시 파일 정리 RSI-74`).
- 변경 이유: store 중 쓰기·sync·close·rename이 실패하면 tmp가 남아 같은 프로세스의 재시도가 `open(wx)` EEXIST로 영구 실패했다. 실패 시 tmp를 지우고 원래 오류를 다시 던진다.
- 검토 필요: `adapters/src/inbox.ts` store의 catch 블록 하나. 반환값·ACK 순서·prune 그대로.
- 검증: `npm run check`, `npm test` 25개 파일 통과, `fullops lint` ERROR 0, `fullops rsi check RSI-74` 위반 0. 못 한 것: Node 22.22.2 미설치로 v24.13.0에서만 실행.
- 스스로 정한 선택: 코드 이음매 없이 기존 `inbox-files.test.ts`의 `mock.method(fs, ...)` 방식으로 rename 실패 주입. 되돌리기: 새 시험 파일과 목록 한 줄 삭제.
- 산출물: [tasks/RSI-74/qa/report.md](../tasks/RSI-74/qa/report.md).
- 남은 일: 없음. 릴리스는 lead가 0.1.9 뒤 판에서.

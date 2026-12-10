---
id: handover-ops
title: RSI-64 — watch 잠금 pid가 다른 폴더의 watch면 살아 있다고 보지 않기
status: draft
updated: 2026-12-10
owner: ops
summary: watch 잠금 pid가 다른 폴더의 watch면 살아 있다고 보지 않기
key: RSI-64
role: ops
goal: watch 잠금 pid가 다른 폴더의 watch면 살아 있다고 보지 않기
base: f190eed7ccde4c9ec938aa7edb19c7406e9d20ac
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-64 — watch 잠금 pid가 다른 폴더의 watch면 살아 있다고 보지 않기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca-host.ts`의 `isWatch`/`liveWatch` 판정(폴더 비교 추가), 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. 추가 승인이 필요한 행위: 기존 시험 함수 본문 수정·삭제, 잠금 파일 형식 변경, Windows/Linux 프로세스 조회 방식 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-64. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: orca-host watch 정비(RSI-48·RSI-55)를 한 ops가 맡는다. web은 RSI-63 진행 중(README·`mcp-shared.ts` 쪽이라 겹치지 않음).

## 현재 상황과 확인 근거

- `orca-host.ts` 약 88행 shortcut: `isWatch`는 폴더 인자를 보지 않는다. `liveWatch`(약 175행)는 잠금 pid가 node로 `orca watch`를 돌기만 하면 살아 있다고 본다.
- 같은 파일 `sameAgentWatches`(약 153행)는 폴더를 `resolve(f).toLowerCase()`로 비교한다. 같은 key 함수를 재사용한다(새 정규화 규칙을 만들지 않는다).
- 명령줄에서 폴더는 `watchFolder(cmd)`로 읽는다(따옴표 든 경로 포함). Linux `/proc` 경로는 RSI-55 뒤 argv를 그대로 쓴다.

## 해야 할 일과 파일 소유권

- [ ] `liveWatch`가 잠금 pid의 명령줄 폴더(`watchFolder`)를 이 폴더와 같은 key로 비교해 다르면 null을 돌려준다. 명령줄에서 폴더를 읽지 못하면 지금처럼 판정한다(옛 watch 호환). 이 선택을 보고에 적는다.
- [ ] shortcut 주석을 지운다.
- [ ] 새 시험 파일(기존 `orca.test.ts`는 바꾸지 않는다): 고정값 probe로 (1) 다른 폴더 watch → null, (2) 같은 폴더(대소문자 차이·따옴표·공백 경로) → 잠금 반환, (3) 폴더를 읽을 수 없는 명령줄 → 지금과 같은 결과.

## 완료 기준과 검증

- `cd adapters; npm test` 전부(기존 isWatch·liveWatch 시험 포함), `npm run check` 통과(Node 22.22.2).
- `fullops lint --from f190eed7ccde4c9ec938aa7edb19c7406e9d20ac` ERROR 0, `fullops rsi check RSI-64` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-64/qa/report.md --task RSI-64`로 시작해 시험 발췌를 적는다. 실제 두 폴더 watch로 확인하지 못했으면 그렇다고 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/orca-host.ts`, 새 시험, `.fullops/tasks/RSI-64/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 시험은 실제 프로세스를 띄우거나 죽이지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-64/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 코드 커밋 e8f1bbd6.
- 변경 이유: 다른 폴더의 watch가 재사용 pid를 잡으면 이 폴더 잠금이 살아 있다고 보였다.
- 검토 필요: 폴더 비교 `watchesOther`(`adapters/src/orca-host.ts`).
- 검증: Node 22.22.2 `npm test` 22개 파일·`npm run check` 통과, lint ERROR 0(WARNING 2: 파일 길이 475줄, product-test 123초), rsi check 위반 0. 실제 두 폴더 watch·Linux 실행은 못 했다.
- 선택과 되돌리는 방법: 읽을 수 없거나 상대 경로인 폴더는 기존 판정, 공백 폴더는 명령줄에서 통째로 찾는다. `watchesOther` 조건을 고치면 된다.
- 산출물: `.fullops/tasks/RSI-64/qa/report.md`.
- 남은 일: 플러그인 릴리스는 병합 뒤 lead. symlink·8.3 등 다른 표기의 같은 폴더는 다른 폴더로 본다.

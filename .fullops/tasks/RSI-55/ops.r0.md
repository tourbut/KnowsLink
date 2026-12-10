---
id: handover-ops
title: RSI-55 — Linux에서 공백 든 폴더의 orca watch를 /proc cmdline으로 찾기
status: draft
updated: 2026-12-10
owner: ops
summary: Linux에서 공백 든 폴더의 orca watch를 /proc cmdline으로 찾기
key: RSI-55
role: ops
goal: Linux에서 공백 든 폴더의 orca watch를 /proc cmdline으로 찾기
base: d5914e70d763eb5aeb724258169eacd036e733f4
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-55 — Linux에서 공백 든 폴더의 orca watch를 /proc cmdline으로 찾기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca-host.ts`의 Linux 감시 프로세스 읽기(`watchFolders`, 필요하면 같은 파일의 Linux `ps` 경로), 새 시험 파일(또는 새 시험 케이스 추가). 추가 승인이 필요한 행위: 기존 시험 케이스 수정·삭제, Windows 경로 동작 변경, 릴리스·운영 배포(모두 하지 않는다).
- 상위 의도: 없음(원천: RSI 레저 RSI-55)
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유, web은 RSI-56(`mcp-shared.ts`·`text.ts`) 진행 중. 이 과제는 `orca-host.ts`만 바꿔 겹치지 않는다.

## 현재 상황과 확인 근거

- `adapters/src/orca-host.ts` `watchFolders`(base d5914e70 약 86~99행): Linux에서 `ps -eo args=` 출력을 줄마다 `isWatch`로 거르고 `watchFolder` 정규식으로 폴더를 읽는다. shortcut 주석대로 `ps`는 argv를 공백으로 이어 붙여 공백 든 폴더가 잘린다(`start()`가 넘기는 argv에는 따옴표가 없다).
- 같은 파일 약 62~67행 Linux `processInfo(pid)`도 `ps -o command=`를 쓴다. `isWatch`는 폴더를 보지 않아 영향이 적지만, 고치는 김에 같은 cmdline 읽기를 쓸 수 있으면 함께 쓴다.
- Windows 경로(`Get-CimInstance`)는 이 과제 범위 밖이다.

## 해야 할 일과 파일 소유권

- [ ] Linux에서 `/proc/<pid>/cmdline`(NUL 구분 argv)을 읽어 `node … orca watch <폴더> --bot …` 꼴의 프로세스를 찾고, `watch` 다음 argv를 폴더로 그대로 돌려준다. 읽을 수 없는 pid(권한·사라짐)는 건너뛴다.
- [ ] `/proc`가 없거나 읽을 수 없을 때만 지금의 `ps` 경로로 내려간다.
- [ ] 시험할 수 있게 `/proc` 루트(또는 cmdline 목록 읽기)를 주입할 수 있게 하되, 공개 API 모양은 바꾸지 않는다(기본값은 실제 `/proc`).
- [ ] shortcut 주석을 지운다.
- [ ] 새 시험을 더한다(기존 시험은 바꾸지 않는다).

## 완료 기준과 검증

- 새 시험: 임시 폴더에 가짜 `/proc/<pid>/cmdline` 고정값(공백 든 폴더, 따옴표 든 폴더, watch가 아닌 node 프로세스, 읽을 수 없는 pid)을 만들어 `watchFolders`가 watch 폴더만 원래 값 그대로 돌려줌을 확인. `/proc`가 없을 때 `ps` 경로로 내려감도 확인(플랫폼 분기는 주입으로 시험, 실제 프로세스를 띄우지 않는다).
- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2).
- `fullops lint --from d5914e70d763eb5aeb724258169eacd036e733f4` ERROR 0, `fullops rsi check RSI-55` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-55/qa/report.md --task RSI-55`로 시작해 시험 결과 발췌를 적는다. 실제 Linux에서 확인하지 못했으면 그렇다고 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/orca-host.ts`, 새 시험, `.fullops/tasks/RSI-55/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 시험이 만든 임시 폴더만 지운다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-55/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 코드 8589cad2.
- 변경 이유: `ps`가 argv를 공백으로 이어 붙여 공백 든 폴더가 잘렸다. Linux는 `/proc/<pid>/cmdline`을 읽고, `processInfo`도 같은 읽기를 쓴다.
- 검토 필요: lint WARNING 2건(`orca-host.ts` 465줄로 상한 초과(이전 435), 시험 끝의 ok 출력은 기존 시험 관례).
- 검증한 것과 못 한 것: Node 22.22.2 check·시험 17개 파일 통과, Docker `node:22` 실제 `/proc` 확인. systemd 설치 상태의 watch는 미확인.
- 스스로 정한 선택과 되돌리는 방법: `processInfo`까지 `/proc` 사용, 새 시험을 `run-tests.mjs`에 등록. 되돌리기는 8589cad2 revert.
- 산출물·로그 링크: `tasks/RSI-55/qa/report.md`.
- 남은 일: 플러그인 릴리스(lead).

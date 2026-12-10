---
id: handover-ops
title: RSI-70 — orca-host.ts를 watch 감지와 watch 수명 관리로 나누기(동작 무변경)
status: draft
updated: 2026-12-10
owner: ops
summary: orca-host.ts를 watch 감지와 watch 수명 관리로 나누기(동작 무변경)
key: RSI-70
role: ops
goal: orca-host.ts를 watch 감지와 watch 수명 관리로 나누기(동작 무변경)
base: 18be781432394ffaa6ece0aebab9f0d7cd761790
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-70 — orca-host.ts를 watch 감지와 watch 수명 관리로 나누기(동작 무변경)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca-host.ts`를 나눈 새 모듈 하나(예: `orca-watch.ts`)와 import 경로만 바뀌는 곳. 기존 시험 파일은 손대지 않는다: `orca-host.ts`가 옮긴 이름을 다시 내보내(re-export) 기존 import가 그대로 돌게 한다. 추가 승인이 필요한 행위: 동작·문구·exit code 변경, 기존 시험 수정, 새 기능, 릴리스(하지 않는다).
- 원천: RSI 레저 RSI-70(537줄, 오늘 RSI-48·55·64가 이 파일의 서로 다른 부분을 고침). RSI-47(`mcp.ts` 분할)과 같은 방식.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- 감지 쪽(약 42~243행): `ProcessInfo`·`processInfo`·`isWatch`·`watchFolder`·`watchFolders`·`sameAgentWatches`·`watchLock`·`liveWatch`·`claimWatch`·`releaseWatch`와 그 내부 helper.
- 수명·설치 쪽(약 244행~): `orcaRoot`·`orcaDefaults`·`toolsAdd`·`installedCommand`·`autostartArgs`·`serviceFile`·`serviceUnit`·`configured`·`start`·`stop`·`engineOk`·`install`·`autostart` 등.
- import하는 곳: `orca.ts`, `orca.test.ts`, `orca-tools-add.test.ts`, `orca-watch-folder.test.ts`, `orca-watch-proc.test.ts`.

## 해야 할 일과 파일 소유권

- [ ] watch 감지(프로세스 조회·폴더 판정·잠금)를 새 모듈로 옮긴다. 공유 helper(`execAsync`·`argValue`·`flag`·`say`)는 한 곳에만 둔다(순환 import 없이).
- [ ] `orca-host.ts`는 옮긴 공개 이름을 다시 내보낸다. `orca.ts`는 그대로 두거나 import만 바꾼다.
- [ ] 줄 이동 외 코드 변경은 하지 않는다. 보고에 옮긴 이름 목록과 두 파일 줄 수를 적는다.

## 완료 기준과 검증

- `cd adapters; npm run check`·`npm test` 전부 통과(Node 22.22.2), 기존 시험 무변경(`git diff --stat`에 시험 파일 없음).
- `python scripts/package_plugin.py --verify`(또는 plugin-release.md 4절의 `--verify` 명령) exit 0: 새 모듈이 묶음에 들어가는지 확인.
- `fullops lint --from 18be781432394ffaa6ece0aebab9f0d7cd761790` ERROR 0, `fullops rsi check RSI-70` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-70/qa/report.md --task RSI-70`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/orca-host.ts`, 새 모듈, `.fullops/tasks/RSI-70/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.
- fullops 실행본: 2.9.15 설치 알림 전까지 npx 설치·`fullops install`·`upgrade`를 부르지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-70/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 코드 `b1877d46`.
- 변경 이유: `orca-host.ts`(538줄)를 watch 감지(`orca-watch.ts`, 213줄)와 수명 관리(`orca-host.ts`, 351줄)로 나눴다. 동작·문구·exit code는 바꾸지 않았다.
- 검토 필요: 없음. 코드 차이는 줄 이동과 import·re-export다.
- 검증: `npm run check`, `npm test`(25개 파일, 2회차), 패키지 `--verify`, `fullops lint`, `fullops rsi check` 통과. 1회차에 `inbox.test.js` 시각 단언 1건이 간헐 실패했다. Linux 실기와 실제 `orca install`은 실행하지 않았다.
- 스스로 정한 선택: `execAsync`·`quiet`를 `orca-watch.ts`로 옮겼다. 되돌리려면 `b1877d46`을 revert한다.
- 산출물·로그: [검증 보고](../tasks/RSI-70/qa/report.md).
- 남은 일: 없음.

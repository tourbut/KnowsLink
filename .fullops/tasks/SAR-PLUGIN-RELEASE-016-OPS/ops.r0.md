---
id: handover-ops
title: "SAR-PLUGIN-RELEASE-016-OPS — 플러그인 0.1.6 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
status: draft
updated: 2026-12-10
owner: ops
summary: "플러그인 0.1.6 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
key: SAR-PLUGIN-RELEASE-016-OPS
role: ops
goal: "플러그인 0.1.6 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
base: a92fdcf92b99278f12e31b4a8461243440cd1f22
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-016-OPS — 플러그인 0.1.6 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: [plugin-release.md](../docs/operations/plugin-release.md) 1~4절과 5.1(커밋까지). `OLD=0.1.5`, `NEW=0.1.6`.
- 하지 않는 것(lead가 병합 뒤 한다): 태그 `plugin-v0.1.6`·태그 push·`gh release create`(5.2), 공개 확인(5.3), 6절 기록. 서버 접속·운영 배포 없음.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main
- 원천: RSI 레저 RSI-53(연결 실패 사유 분리)·RSI-55(Linux /proc cmdline으로 watch 찾기)·RSI-56(메시지 도구 오류 코드별 안내)을 담는 판.

## 현재 상황과 확인 근거

- 지난 판 0.1.5: 태그 `plugin-v0.1.5`(main 30fa4508), GitHub 릴리스와 서버 공개(PUBLIC-OK) 완료. 절차 기록은 [0.1.5 보고](../tasks/SAR-PLUGIN-RELEASE-015-OPS/qa/report.md).
- `BASE`는 이제 태그 `plugin-v0.1.5`다. lead 확인: `plugin-v0.1.5..a92fdcf9` 묶음 대상 diff 10개 파일(RSI-53·55·56), 서버 diff(`install_files.go`·`public-ingress.yml`, `$DEPLOYED..HEAD`) 출력 없음.

## 해야 할 일과 파일 소유권

- [x] 1절 준비: `OUT=.fullops/local/plugin-release/0.1.6-r1`(있으면 -r2), node v22.22.2, 깨끗한 작업 트리, 두 `git diff --stat` 확인.
- [x] 2절: 태그·릴리스·공개 경로 충돌 확인(읽기만), 0.1.5 → 0.1.6 일괄 변경, `docs/hosts.md` 괄호 판 수정(공개 판은 0.1.5). 3·4절 통과 뒤 커밋.
- [x] 3절 시험, 4절 `--verify`·재현성(REPRODUCIBLE)·설치기 고정값·`claude plugin validate`.
- [x] 5.1: `SHA256SUMS`, `adapters/releases/0.1.6.sha256` 커밋. `BUILT` SHA를 보고에 적는다.
- [x] 멈출 조건(0절 표)에 걸리면 그 자리에서 멈추고 출력 그대로 `ask`로 보고한다.

## 완료 기준과 검증

- 완료 보고·증거에: 완료 SHA, `BUILT` SHA, `$OUT` 절대 경로, `sha256.txt` 5줄, REPRODUCIBLE, `test files passed` 줄, `--verify`의 `exit=0` 5줄·`PASS` 3줄, `claude plugin validate` 두 결과.
- `$OUT`은 지우지 않는다(lead가 그 경로의 묶음으로 GitHub 릴리스를 만든다).
- `fullops lint --from a92fdcf92b99278f12e31b4a8461243440cd1f22` ERROR 0.
- 증거: `fullops doc stamp --path tasks/SAR-PLUGIN-RELEASE-016-OPS/qa/report.md --task SAR-PLUGIN-RELEASE-016-OPS`로 시작한다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(서버 접속 금지).

## 갱신할 산출물

`docs/hosts.md`·`adapters/README.md`의 판 표기(2절).

## 기대 산출물

버전 올림 커밋, `adapters/releases/0.1.6.sha256`, `.fullops/tasks/SAR-PLUGIN-RELEASE-016-OPS/qa/report.md`, `$OUT` 아래 로그·묶음(커밋 안 함).

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다(순서가 있는 절차).
- 범위 없는 파괴적 정리는 하지 않는다. `$OUT`이 이미 있으면 -r2를 쓴다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-PLUGIN-RELEASE-016-OPS/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / `BUILT` f888bf3996b87296ead934d7af72130845974a54, 해시 기록 5fedf3448a683ae21ed5c5d1967efe7ba58486fc.
- 변경 이유: RSI-53·55·56을 담는 0.1.6 릴리스 준비.
- 검토 필요: 없음.
- 검증한 것과 못 한 것: 시험 18개 파일·`--verify`·REPRODUCIBLE·validate 통과. 커밋 뒤 묶음 재생성과 게시·공개 확인은 안 함.
- 스스로 정한 선택과 되돌리는 방법: `docs/hosts.md` 조사 2곳 수정(`0.1.6이`·`0.1.6은`). 버전·해시 커밋은 `git revert`.
- 산출물·로그 링크: [보고](../tasks/SAR-PLUGIN-RELEASE-016-OPS/qa/report.md), `$OUT` = `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.6-r1`.
- 남은 일: lead의 `main` 병합·push, 5.2~6절.

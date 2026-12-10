---
id: handover-ops
title: "SAR-PLUGIN-RELEASE-019-OPS — 플러그인 0.1.9 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
status: draft
updated: 2026-12-10
owner: ops
summary: "플러그인 0.1.9 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
key: SAR-PLUGIN-RELEASE-019-OPS
role: ops
goal: "플러그인 0.1.9 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
base: 90e122f99334c782856198f66b94405f487c501d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-019-OPS — 플러그인 0.1.9 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: [plugin-release.md](../docs/operations/plugin-release.md) 1~4절과 5.1(커밋까지). `OLD=0.1.8`, `NEW=0.1.9`.
- 하지 않는 것(lead가 병합 뒤 한다): 5.2(담긴 항목·노트 파일·태그·`gh release create`), 5.3 공개 확인, 6절 기록. 서버 접속·운영 배포 없음.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main
- 원천: RSI 레저 RSI-66(`knowslink_status`에 실행 중인 판)·RSI-72(Windows 설치기 콘솔 출력 UTF-8, 한글 경로 등록 확인)을 담는 판.

## 현재 상황과 확인 근거

- 지난 판 0.1.8: 태그 `plugin-v0.1.8`(main f2da7aa2), PUBLIC-OK. 기록 [0.1.8 보고](../tasks/SAR-PLUGIN-RELEASE-018-OPS/qa/report.md).
- `BASE`는 태그 `plugin-v0.1.8`. lead 확인: 묶음 대상 diff 7개 파일, 서버 diff 출력 없음.
- RSI-66 뒤 판 글자는 `adapters/src/mcp.ts`의 `const info = { name: "knowslink", version: "…" }` 한 곳이다(2절 일괄 변경이 그대로 덮는다). RSI-60 `plugin-version.test.ts`·RSI-66 `status-version.test.ts`가 3절에서 판 일치를 확인한다.
- RSI-72가 더한 `scripts/autosetup/test_console_encoding.py`는 지금 어느 실행기에도 묶여 있지 않다. 3절에서 `python scripts/autosetup/test_console_encoding.py`를 한 번 따로 돌려 결과를 보고에 적는다(실패하면 멈춘다).
- 이 과제 동안 web이 RSI-74(`adapters/src/inbox.ts`)를 진행한다. 이 판에는 넣지 않는다(base 고정).

## 해야 할 일과 파일 소유권

- [x] 1절 준비: `OUT=.fullops/local/plugin-release/0.1.9-r1`(있으면 -r2), node v22.22.2, 깨끗한 작업 트리, 두 `git diff --stat` 확인.
- [x] 2절: 충돌 확인(읽기만), 0.1.8 → 0.1.9 일괄 변경, `docs/hosts.md` 괄호 판 수정(공개 판은 0.1.8). 3·4절 통과 뒤 커밋.
- [x] 3절 시험(+ 위 설치기 인코딩 시험), 4절 `--verify`·REPRODUCIBLE·설치기 고정값·`claude plugin validate`.
- [x] 5.1: `SHA256SUMS`, `adapters/releases/0.1.9.sha256` 커밋. `BUILT` SHA를 보고에 적는다.
- [x] 멈출 조건(0절 표)에 걸리면 그 자리에서 멈추고 출력 그대로 `ask`로 보고한다.

## 완료 기준과 검증

- 완료 보고·증거에: 완료 SHA, `BUILT` SHA, `$OUT` 절대 경로, `sha256.txt` 5줄, REPRODUCIBLE, `test files passed` 줄, 설치기 인코딩 시험 결과, `--verify`의 `exit=0` 5줄·`PASS` 3줄, `claude plugin validate` 두 결과.
- `$OUT`은 지우지 않는다.
- `fullops lint --from 90e122f99334c782856198f66b94405f487c501d` ERROR 0.
- 증거: `fullops doc stamp --path tasks/SAR-PLUGIN-RELEASE-019-OPS/qa/report.md --task SAR-PLUGIN-RELEASE-019-OPS`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(서버 접속 금지).

## 갱신할 산출물

`docs/hosts.md`·`adapters/README.md`의 판 표기(2절).

## 기대 산출물

버전 올림 커밋, `adapters/releases/0.1.9.sha256`, 보고, `$OUT` 아래 로그·묶음(커밋 안 함).

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다.
- 범위 없는 파괴적 정리는 하지 않는다. `$OUT`이 이미 있으면 -r2를 쓴다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-PLUGIN-RELEASE-019-OPS/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 버전 올림(`BUILT`) `37a77b54`, 해시 기록 `3fafad40`.
- 변경 이유: RSI-66·RSI-72를 담는 0.1.9 릴리스 준비. 검토 필요: 없음(멈출 조건 해당 없음).
- 검증: 시험 24파일·설치기 시험 2종·`--verify`·REPRODUCIBLE·`plugin validate` 통과. 게시·공개 확인은 안 함.
- 선택: `docs/hosts.md` 조사 `0.1.9가`·`0.1.9는`(되돌리기: 두 곳 수정).
- 산출물·로그: [보고](../tasks/SAR-PLUGIN-RELEASE-019-OPS/qa/report.md), `.fullops/local/plugin-release/0.1.9-r1`.
- 남은 일(lead): 병합·push, 5.2, 5.3, 6절.

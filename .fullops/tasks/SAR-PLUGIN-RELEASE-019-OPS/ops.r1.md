---
id: handover-ops
title: "SAR-PLUGIN-RELEASE-019-OPS — 0.1.9 묶음을 현재 main(RSI-74 포함)에서 다시 만들기: 3~5.1을 -r2로"
status: draft
updated: 2026-12-10
owner: ops
summary: "0.1.9 묶음을 현재 main(RSI-74 포함)에서 다시 만들기: 3~5.1을 -r2로"
key: SAR-PLUGIN-RELEASE-019-OPS
role: ops
goal: "0.1.9 묶음을 현재 main(RSI-74 포함)에서 다시 만들기: 3~5.1을 -r2로"
base: 01d85b0bdb99cc21f39f6dcc2c1470885ccdc28b
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-019-OPS — 0.1.9 묶음을 현재 main(RSI-74 포함)에서 다시 만들기: 3~5.1을 -r2로

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: [plugin-release.md](../docs/operations/plugin-release.md) 3~4절과 5.1을 현재 main에서 다시. `NEW=0.1.9`(판 글자는 이미 0.1.9로 main에 있다, 2절 일괄 변경은 다시 하지 않는다). 하지 않는 것: 5.2~6절(lead), 서버 접속·운영 배포.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.

## 수정 이유

- 1차 준비(`BUILT` 37a77b54, `$OUT` 0.1.9-r1)를 병합하기 전에 RSI-74(`adapters/src/inbox.ts` 저장 실패 때 tmp 삭제, `inbox-retry.test.ts`, `run-tests.mjs` 한 줄)가 main에 먼저 들어갔다. 5.2의 `git diff --stat "$BUILT" "$SHA"` 확인에서 이 3개 파일이 나와 절차대로 3절부터 다시 한다. 0.1.9는 RSI-66·RSI-72·RSI-74를 담는다.
- `0.1.9` 태그·릴리스·공개 경로는 아직 없다(lead가 5.2 전에 멈췄다).

## 해야 할 일

- [x] 현재 main에서 `OUT=.fullops/local/plugin-release/0.1.9-r2`. r1은 지우지 않는다.
- [x] 3절 시험(+ `python scripts/autosetup/test_console_encoding.py`), 4절 `--verify`·REPRODUCIBLE·설치기 고정값·`claude plugin validate`.
- [x] 5.1: `SHA256SUMS`를 r2로 다시 만들고 `adapters/releases/0.1.9.sha256`을 그 값으로 바꿔 커밋한다. `BUILT`는 r2를 만든 기준 커밋으로 보고에 적는다.

## 완료 기준과 검증

- 보고에 r2의 완료 SHA, `BUILT`, `$OUT` 절대 경로, `sha256.txt` 5줄, REPRODUCIBLE, `test files passed` 줄, 인코딩 시험, `--verify` `exit=0` 5줄·`PASS` 3줄, validate 두 결과를 1차 결과 아래 "r2" 절로 더한다.
- `fullops lint --from 01d85b0bdb99cc21f39f6dcc2c1470885ccdc28b` ERROR 0. 증거 문서는 끝낼 때 `fullops doc stamp … --status review`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-PLUGIN-RELEASE-019-OPS/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / `BUILT` `605c20e1`, 해시 기록 `93026fee`.
- 변경 이유: RSI-74가 먼저 병합돼 0.1.9 묶음을 현재 `main`에서 다시 만듦. 검토 필요: 없음(멈출 조건 해당 없음).
- 검증: 시험 25파일·설치기 시험 2종·`--verify`·REPRODUCIBLE·`plugin validate` 통과. 게시·공개 확인은 안 함.
- 선택: 없음.
- 산출물·로그: [보고 r2 절](../tasks/SAR-PLUGIN-RELEASE-019-OPS/qa/report.md), `.fullops/local/plugin-release/0.1.9-r2`.
- 남은 일(lead): 병합·push, r2로 5.2, 5.3, 6절. r1 묶음은 쓰지 않는다.

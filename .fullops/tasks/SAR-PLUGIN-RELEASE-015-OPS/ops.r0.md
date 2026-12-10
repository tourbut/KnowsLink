---
id: handover-ops
title: "SAR-PLUGIN-RELEASE-015-OPS — 플러그인 0.1.5 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
status: draft
updated: 2026-12-10
owner: ops
summary: "플러그인 0.1.5 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
key: SAR-PLUGIN-RELEASE-015-OPS
role: ops
goal: "플러그인 0.1.5 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
base: e6318ece2449b86e3781bc984bb998d7623d3db0
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-015-OPS — 플러그인 0.1.5 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: [plugin-release.md](../docs/operations/plugin-release.md) 1~4절과 5.1(커밋까지). `OLD=0.1.4`, `NEW=0.1.5`.
- 하지 않는 것(lead가 병합 뒤 한다): 태그 `plugin-v0.1.5`·`git push` 태그·`gh release create`(5.2), 공개 확인(5.3), 6절 기록. 운영 서버 접속·운영 배포는 이 과제에 없다.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main
- 원천: RSI 레저 RSI-47(mcp.ts 모듈 분리, 동작 무변경)·RSI-48(bot tools add 인용 수정, D115·D116 승인)을 담는 판.

## 현재 상황과 확인 근거

- 지금 판 0.1.4(`adapters/.claude-plugin/plugin.json`). 태그·GitHub 릴리스는 아직 없다(이 판이 GitHub 릴리스 경로의 첫 판).
- `DEPLOYED=5e1463565109abfdf780b24724708209f9f8325c`(D111) 이후 바뀐 묶음 대상은 RSI-47·RSI-48뿐(`adapters/src/mcp*.ts`, `adapters/src/orca-host.ts`, `adapters/README.md`, 시험·`run-tests.mjs`·`package.json`).
- 서버 변경 확인(`install_files.go`·`public-ingress.yml`의 `$DEPLOYED..HEAD` diff): lead 확인 결과 출력 없음.
- 서버 가져오기(plugin-puller)는 12-10 운영 배포됨(D113).

## 해야 할 일과 파일 소유권

- [ ] 1절 준비: `OUT=.fullops/local/plugin-release/0.1.5-r1`(있으면 -r2), node v22.22.2, 깨끗한 작업 트리, 두 `git diff --stat` 확인(둘째는 출력 없어야 함).
- [ ] 2절: 태그·릴리스·공개 경로 충돌 확인(읽기만), 버전 문자열 0.1.4 → 0.1.5 일괄 변경, `docs/hosts.md` 괄호 판 수정. 3·4절 통과 뒤 커밋.
- [ ] 3절 시험, 4절 묶음 생성·`--verify`·재현성(REPRODUCIBLE)·설치기 고정값·`claude plugin validate`.
- [ ] 5.1: `SHA256SUMS`를 만들고 `adapters/releases/0.1.5.sha256`로 커밋한다. `BUILT` SHA를 보고에 적는다.
- [ ] 멈출 조건(0절 표)에 하나라도 걸리면 그 자리에서 멈추고 출력 그대로 `ask`로 보고한다.

## 완료 기준과 검증

- 완료 보고에: 브랜치 `fullops/ops`의 완료 SHA(버전 올림 커밋과 해시 기록 커밋 포함), `BUILT` SHA, `$OUT` 절대 경로, `sha256.txt` 5줄, REPRODUCIBLE 줄, `test files passed` 줄, `--verify`의 `exit=0` 5줄·`PASS` 3줄, `claude plugin validate` 두 결과.
- `$OUT`(`.fullops/local/`, 커밋 안 함)은 지우지 않는다. lead가 그 경로의 `a/0.1.5/knowslink-*`와 `SHA256SUMS`로 GitHub 릴리스를 만든다.
- `fullops lint --from e6318ece2449b86e3781bc984bb998d7623d3db0` ERROR 0.
- 증거: `fullops doc stamp --path tasks/SAR-PLUGIN-RELEASE-015-OPS/qa/report.md --task SAR-PLUGIN-RELEASE-015-OPS`로 시작해 위 항목을 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(서버 접속 금지). 게시는 GitHub 릴리스이고 lead가 병합 뒤 한다.

## 갱신할 산출물

`docs/hosts.md`·`adapters/README.md`의 판 표기(2절).

## 기대 산출물

버전 올림 커밋, `adapters/releases/0.1.5.sha256`, `.fullops/tasks/SAR-PLUGIN-RELEASE-015-OPS/qa/report.md`, `$OUT` 아래 로그·묶음(커밋 안 함).

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다(순서가 있는 절차).
- 범위 없는 파괴적 정리는 하지 않는다. `$OUT`이 이미 있으면 지우지 않고 -r2를 쓴다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-PLUGIN-RELEASE-015-OPS/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / `BUILT` `426bdd508dabe97810dcf7601bdc4fe971382955`, 해시 기록 `55c172f86cf8aab5c906a3378aba616c7a25611f`.
- 변경 이유: RSI-47·RSI-48을 담는 플러그인 0.1.5 게시 전 준비.
- 검토 필요: 없음. validate 경고(타입, `LICENSE_MISSING`·`ICON_MISSING`)는 허용 범위라 고치지 않았다.
- 검증한 것과 못 한 것: 3·4절 합격(15개 시험 파일, `--verify`, REPRODUCIBLE, validate). 게시·공개 확인·실제 PC 설치는 하지 않았다.
- 스스로 정한 선택과 되돌리는 방법: `docs/hosts.md` 괄호를 0.1.4로 고침. 전체는 두 커밋 `git revert`로 되돌린다.
- 산출물·로그 링크: [report](../tasks/SAR-PLUGIN-RELEASE-015-OPS/qa/report.md), `.fullops/local/plugin-release/0.1.5-r1`.
- 남은 일: lead가 병합 뒤 5.2~6절(태그, GitHub 릴리스, 공개 확인, 기록).

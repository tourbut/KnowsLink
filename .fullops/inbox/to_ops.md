---
id: handover-ops
title: RSI-95 — lint product-test에 required와 제품 경로 paths를 넣어 Makefile·의존성·SQL·설치기·대조 문서 변경에서도 시험이 돌게 하기
status: draft
updated: 2026-12-10
owner: ops
summary: lint product-test에 required와 제품 경로 paths를 넣어 Makefile·의존성·SQL·설치기·대조 문서 변경에서도 시험이 돌게 하기
key: RSI-95
role: ops
goal: lint product-test에 required와 제품 경로 paths를 넣어 Makefile·의존성·SQL·설치기·대조 문서 변경에서도 시험이 돌게 하기
base: d38c00588da9a58672775e6b96e7e9a1420eb7e7
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-95 — lint product-test에 required와 제품 경로 paths를 넣어 Makefile·의존성·SQL·설치기·대조 문서 변경에서도 시험이 돌게 하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `.fullops/config/lint.json`의 `product-test` 항목에 `required: true`와 `paths`(제품 경로)를 더한다. 보고서. 다른 lint 항목·`Makefile`·시험 파일은 바꾸지 않는다.
- 추가 승인이 필요한 행위: 다른 lint 항목 변경, `fullops.toml` 변경, 시험 파일·Makefile 변경.
- 사람 승인: lint 설정(보호 경로) 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다.
- 담당 워크트리 / 브랜치: ops 역할 워크트리 / `fullops/ops`(main d38c0058을 먼저 병합한다). 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- RSI 레저 RSI-95(`fullops rsi observe RSI-95`): `fullops lint`는 코드 확장자 밖 파일만 바뀌면 required가 아닌 `kind: test` 명령을 "코드 파일 변경 없음"으로 건너뛴다. RSI-90 병합(Makefile만 변경)에서 product-test가 skipped였다. `paths`만으로는 못 넓히고 `required: true`가 함께 있어야 한다(RSI 실험).
- 지금 항목: `{"name": "product-test", "kind": "test", "run": ["python3","scripts/make.py","test"], "cwd": "."}`.
- 이 동작은 fullops 실행본 2.9.20 기준이다. `paths`·`required`의 정확한 뜻은 `.fullops/guide/lint.md`(또는 `fullops lint --help`)로 먼저 확인한다.

## 해야 할 일

- [ ] `paths`: `Makefile`, `go.mod`, `go.sum`, `Dockerfile`, `compose.yaml`, 그리고 `cmd`·`internal`·`adapters`·`web`·`mcp`·`orca-plugin`·`scripts`·`deploy`·`db`·`docs` 아래. `.fullops/`는 넣지 않는다.
- [ ] `required: true`.

## 완료 기준과 검증

- 임시 커밋(병합하지 않음, 임시 복제본이나 버리는 브랜치)에서 `fullops lint --from HEAD~1 --json`의 product-test status:
  - `Makefile`만, `adapters/package-lock.json`만, `db/queries/relay.sql`만, `scripts/autosetup/knowslink-setup.ps1`만 바꾼 커밋 각각: skipped가 아님(passed 또는 failed).
  - `.fullops/PLANS.md`만 바꾼 커밋: skipped.
- `required: true`로 LINT-002 같은 새 경고가 나오는지 결과에 적는다.
- 본 브랜치 `fullops lint --from d38c00588da9a58672775e6b96e7e9a1420eb7e7` ERROR 0, `fullops rsi check RSI-95` 결과. 판정 줄 위주 발췌 5줄 이내.
- 보고: `fullops doc stamp --path tasks/RSI-95/qa/report.md --task RSI-95`로 시작.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`.fullops/config/lint.json`, `.fullops/tasks/RSI-95/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 임시 커밋·복제본은 이 작업이 만든 것만 이름으로 지정해 지운다.
- tester가 같은 시각에 `Makefile` test 묶음(RSI-91)을 바꾸고 있다. `Makefile`은 건드리지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-95/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 결과 (2026-12-10, ops)
- 브랜치 / SHA: `fullops/ops` / 설정 `1f494d72`.
- 변경 이유: 코드 확장자 밖 파일만 바뀌면 product-test가 건너뛰어졌다.
- 검토 필요: 보호 경로라 사람 승인 필요. 실제 시험 1회는 `dist/mcp.test.js`에서 실패(단독 재실행 PASS), `LINT-002`(131초) 새 경고.
- 검증: 지시한 5개 사례 일치(명령은 stub). lint ERROR 0. 전체 시험 통과는 확인 못 함.
- 선택과 되돌리기: 지시서 `paths` 그대로 사용. `1f494d72` revert.
- 산출물: `.fullops/tasks/RSI-95/qa/report.md`.
- 남은 일: `.codex/hooks.json`은 `paths` 밖, `mcp.test.js` 간헐 실패 원인 미확인, `.devtools/rsi-95/` 정리.

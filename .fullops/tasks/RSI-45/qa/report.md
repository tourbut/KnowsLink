---
title: RSI-45 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-45]
summary: 추적 문서의 깨진 상대 링크 398개를 옮겨 간 보관 위치로 고치기
---

# RSI-45 검증 보고

## 전후 개수

집계: `git ls-files '*.md'`에서 `archive/`·`node_modules/` 제외, `http(s):`·`mailto:`·`<`·`/`·`#` 시작 링크 제외, 문서 폴더 기준 대상 존재 확인. 스크립트는 `.fullops/local/links.py`(커밋 안 함, `count`·`plan`·`apply`·`check`).

| 시점 | 깨진 링크 |
|---|---:|
| 수정 전 (`51e18697` 워크트리) | 399 |
| 수정 후 (`python .fullops/local/links.py count`) | 5 |

- 수정 전 399 = lead 집계 398 + 지시서 `.fullops/inbox/to_ops.md:34`의 예시 문자열 `상대경로#앵커` 1.
- 398개 처리: 경로 정정 353, `(보관 안 됨)` 표기 41, 원문 유지 4. 변경 문서 138개.
- 남은 5개: 위 예시 문자열 1(`fullops done`이 지시서를 치우면 사라진다)과 역할 지침의 링크 4.
  - `.fullops/guide/roles/designer.md:37`, `:45` → `.fullops/archive/qa-reports/SAR-LANDING-GUIDE-001-VISUAL/` 아래 보고
  - `.fullops/guide/roles/dev.md:44` → `.fullops/docs/exec-plans/phases/SAR-AUTO-RECEIVE-001-DEV.md`
  - `.fullops/guide/roles/dev.md:74` → `.fullops/archive/qa-reports/SAR-DB-WAIT-001-DEV-test/report.md`
- 남긴 이유: 이 네 줄을 고치면 `fullops rsi check RSI-45`가 줄 전체를 추가 줄로 보고, 원래 있던 `coor`·`SAR-DB-WAIT-001`을 "누출" 위반 4건으로 낸다(실측 `89bfabb40667..f5fa9493a44f`). 위반 0 조건과 10개 이하 조건을 함께 맞추려고 원문으로 되돌렸다. 고치려면 lead가 이 오탐을 허용한 뒤 위 경로로 바꾼다.

## 링크 외 글자 무변경

`python .fullops/local/links.py check <변경 문서 138개>` (워크트리 대 `51e18697`): `changed lines 338 non-link changes 0`.
바뀐 줄마다 링크 대상 `](...)`을 지우고 `(보관 안 됨)` 치환을 되맞춘 뒤 원문과 같은지 비교한다. 줄 수는 모든 문서에서 같다.
`git diff --numstat`의 추가·삭제 줄 수도 모든 파일에서 같다(338/338).

## 스스로 정한 선택

- `handovers/to_dev.md`·`to_ops.md`는 파일명 후보가 `.fullops/inbox/`에 하나 있지만 연결하지 않고 `(보관 안 됨)`으로 남겼다. inbox는 `fullops done`이 지우는 현재 과제 파일이라 옛 지시서 내용이 아니다. 되돌리려면 해당 표기를 `[to_dev.md](<상대경로>/inbox/to_dev.md)`로 바꾼다.
- 표시 글자가 옛 경로·파일명과 같으면 `` `옛 경로` (보관 안 됨) ``만 남기고, 설명 글자면 글자 뒤에 같은 표기를 붙였다.
- 파일명만 같은 단일 후보(폴더 이름 다름)는 옮겨 간 위치로 확인해 연결했다: `handovers/logs/<날짜>_to_*.md` → `.fullops/archive/handovers/`, 역할 지침 `archive/*.md` → `.fullops/archive/contexts/`, `project.md` → `.fullops/guide/project.md`, `../AGENTS.md` → 루트 `AGENTS.md`.
- 전체 되돌리기: 이 과제의 `RSI-45:` 커밋을 `git revert`한다.

## 확인하지 못한 것

- 앵커(`#...`)는 그대로 두었고 대상 문서에 해당 제목이 있는지는 검사하지 않았다.
- `lint` 경고 SIZE-002(변경 추가 515줄): 링크 경로만 바뀐 기계적 치환이라 나누지 않았다.
- 병렬 방침 on이지만 스크립트 하나로 처리하는 작업이라 하위 에이전트를 쓰지 않았다.

---
id: handover-ops
title: SAR-SHELL-GUARD-HOTFIX-001-OPS — shell_guard check()의 scan 실패 경로 UnboundLocalError 수정(판정은 그대로)
status: draft
updated: 2026-12-10
owner: ops
summary: shell_guard check()의 scan 실패 경로 UnboundLocalError 수정(판정은 그대로)
key: SAR-SHELL-GUARD-HOTFIX-001-OPS
role: ops
goal: shell_guard check()의 scan 실패 경로 UnboundLocalError 수정(판정은 그대로)
base: 910d262c61f73c57a6575d0f5d91c9343671243f
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-SHELL-GUARD-HOTFIX-001-OPS — shell_guard check()의 scan 실패 경로 UnboundLocalError 수정(판정은 그대로)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: lead(coor) → ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `scripts/shell_guard.py` 수정, `scripts/test_shell_guard.py`에 시험 추가.
- 추가 승인이 필요한 행위: deny/allow 판정 결과를 바꾸는 변경, 기존 시험 줄 수정·삭제.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: lead(coor) / main

## 현재 상황과 확인 근거

RSI-35 병합(main `910d262c`, 완료 SHA 37e00b0) 뒤 회귀다.

- `check()`(`scripts/shell_guard.py:340`)는 `scan(text)`가 None일 때(따옴표·치환 불균형, `:257`) else 경로로 가는데 `data`를 정하지 않는다.
- 그 뒤 `tokenize(text)`가 성공하면 `:377`의 `if data and ...`에서 `UnboundLocalError`가 난다. main()이 이를 "shell guard could not read the hook payload (UnboundLocalError)"로 deny한다. 닫힌 쪽 실패라 안전하지만 정상 명령이 막힌다. lead 세션에서 두 번 막혔다.
- 재현 입력: 큰따옴표 문자열 안에 `"$PWD\"`가 끼어 scan은 불균형으로 보고 tokenize는 통과하는 PowerShell 명령. 예: ``% { "$($_.Path.Replace("$PWD\",'')):$($_.LineNumber)" }``
- 전체 payload: `C:\Users\shin\AppData\Local\Temp\claude\s\363092819356\scratchpad\rsi35\crash_payload.json`
- RSI-35 이전 판(`3800059272c9`)은 같은 payload를 허용(exit 0)했다.

## 적용 기준과 예외

`.fullops/guide/rules/common/README.md`와 연결된 코딩·테스트·보안 규칙. 예외 없음. 삭제 안전 판정을 완화하지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`
- `scripts/shell_guard.py`의 `scan()`, `check()`, `main()`
- `.fullops/tasks/RSI-35/qa/report.md`(직전 변경의 의도)

## 해야 할 일과 파일 소유권

- [ ] 재현 입력으로 실패하는 시험을 `scripts/test_shell_guard.py`에 먼저 더한다. 기대: 예외 없이 허용(RSI-35 이전 판과 같은 판정).
- [ ] `check()`의 else 경로에서 `data`를 빈 값으로 정한다(한 줄). 다른 판정 로직은 바꾸지 않는다.
- [ ] scan이 None이 되는 다른 입력(불균형 따옴표 + 삭제 낱말 등)이 예외 없이 지금 판정(deny)을 유지하는지 시험 한두 개로 확인한다.

## 완료 기준과 검증

- `python scripts/test_shell_guard.py` 전부 OK. 기존 시험은 바꾸지 않고 더하기만 한다.
- 위 payload를 표준 입력으로 `python -I scripts/shell_guard.py`에 넣으면 exit 0(허용).
- `fullops lint --from 910d262c` 통과(cwd: ops 워크트리).
- 증거 문서는 `fullops doc stamp --path tasks/SAR-SHELL-GUARD-HOTFIX-001-OPS/qa/report.md --task SAR-SHELL-GUARD-HOTFIX-001-OPS`로 시작하고, 위 명령 출력 발췌(최대 5줄)를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음(UI 없음).

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`scripts/shell_guard.py`, `scripts/test_shell_guard.py`, `.fullops/tasks/SAR-SHELL-GUARD-HOTFIX-001-OPS/qa/report.md`.

## 제약·협업·후속

범위 없는 파괴적 정리(`docker system prune`, 작업 폴더 밖의 `rm -rf`·`git clean`)는 하지 않는다. 하위 에이전트는 쓰지 않는다(한 줄 수정).
다음 ops 과제는 SAR-PLUGIN-RELEASE-DOC-001-OPS(PLANS 대기)다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 남은 일을 항목당 1~2줄로 쓰고, 상세는 `tasks/SAR-SHELL-GUARD-HOTFIX-001-OPS/qa/report.md`로 링크한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.

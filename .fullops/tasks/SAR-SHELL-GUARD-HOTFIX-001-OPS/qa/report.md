---
title: SAR-SHELL-GUARD-HOTFIX-001-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-SHELL-GUARD-HOTFIX-001-OPS]
summary: shell_guard check()의 scan 실패 경로 UnboundLocalError 수정(판정은 그대로)
---

# SAR-SHELL-GUARD-HOTFIX-001-OPS 검증 보고

## 변경

- 원인: `scan()`이 None인 else 경로가 `data`를 정하지 않아 `tokenize()` 성공 시 `UnboundLocalError`(닫힌 쪽 실패, 정상 명령 차단).
- 수정: `scripts/shell_guard.py`의 `check()` else 경로를 `code, data = text, []`로 바꾼 한 줄. 다른 판정 로직 변경 없음.
- 시험: `scripts/test_shell_guard.py`에 추가만 5줄(ALLOW 1, DENY 2, 주석 2). 수정 전 ALLOW 시험이 4개 제공자 모두 `UnboundLocalError`로 실패(failures=4).

## 검증

```
$ python scripts/test_shell_guard.py   → Ran 4 tests in 35.480s / OK
$ python -I scripts/shell_guard.py < crash_payload.json   → exit=0
$ fullops lint --from 910d262c   → 통과: head 4c9ffcf2855f / ERROR 0 / WARNING 1(product-test 134초)
```

못 한 것: 실제 Claude Code hook 세션에서의 재확인은 하지 않음(병합 후 적용).

## 되돌리기

`git revert 4c9ffcf2`.

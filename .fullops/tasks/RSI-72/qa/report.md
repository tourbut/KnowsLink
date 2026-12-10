---
title: RSI-72 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-72]
summary: Windows 설치기가 한글 경로 UTF-8 출력을 깨지 않고 읽게 하기
---

# RSI-72 검증 보고

## 결과 (구현 SHA b076e6d4)

`knowslink-setup.ps1`이 `Invoke-Setup` 앞에서 `[Console]::OutputEncoding`을 UTF-8로 두고 `finally`에서 되돌린다. 새 시험은 `scripts/autosetup/test_console_encoding.py`다. 실제 설치기를 가짜 `claude.cmd`로 돌리고 동의 질문에 `n`을 답해 아무것도 설치하지 않는다.

수정 후 (`python scripts/autosetup/test_console_encoding.py`, 종료 0):

```
PASS powershell UTF-8 Korean path is read, encoding restored
PASS powershell encoding restored after a stopped setup
PASS powershell run without a console
PASS pwsh UTF-8 Korean path is read, encoding restored
PASS pwsh encoding restored after a stopped setup
OK
```

수정 전 설치기(base 6e567a9b, 같은 시험에 경로를 인자로 전달): 5.1·7 모두 `UTF-8 Korean path is read` FAIL, `2 case(s) failed`. 설치기가 한글 경로를 읽지 못해 `Action: new install`로 갔다.

기존 시험 `test_get_registered.py`: `OK (Desktop 5.1.26100.9818)`, `OK (Core 7.7.0)`.
`fullops lint --from 6e567a9b`: ERROR 0, WARNING 4(새 시험의 `print` SLOP-004 3건은 시험 결과 출력이다, LINT-002 1건). `fullops rsi check RSI-72`: 위반 0.

## 콘솔 없는 실행

`FreeConsole` 뒤 설정하면 Windows PowerShell 5.1은 예외(`핸들이 잘못되었습니다`)를 내고, pwsh 7은 내지 않는다. 설정과 복원을 각각 `try`로 감싸 5.1의 그 경우만 건너뛴다. 이때 5.1은 기존처럼 코드페이지 949로 디코딩하므로 한글 경로는 여전히 깨진다.

pwsh 7은 `FreeConsole` 뒤에 `claude.cmd`를 실행하지 못해 `[F-10]`이 난다. 수정 전 설치기도 같다. 그래서 콘솔 없는 경우는 5.1만 시험한다.

## 확인하지 못한 것

- 실제 `claude`·`codex` CLI와 실제 설치 전 과정, Ctrl+C 중단 시 복원(`finally`에 의존).
- 새 시험은 `Makefile`의 `test-autosetup`에 묶지 않았다(승인된 파일 범위 밖). 묶으려면 그 타깃에 `python3 scripts/autosetup/test_console_encoding.py` 한 줄을 더한다. Windows가 아니면 `SKIP`한다.

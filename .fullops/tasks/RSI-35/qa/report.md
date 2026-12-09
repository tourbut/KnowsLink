---
title: report
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-35]
summary: shell_guard heredoc 본문·따옴표 인자 오탐 감소 시험·재생 결과
---

# RSI-35 — shell_guard heredoc·따옴표 오탐 줄이기

## 변경

`scripts/shell_guard.py`의 `check()`가 명령 전체 텍스트 대신 `scan()`이 나눈 조각에 정규식을 건다(+171/-4줄).

- 데이터 heredoc 본문(`cat`·`tee`·`git`·`fullops`·`orca`·`gh`·`grep`·`cd`·`mkdir` 등 받는 쪽만 있는 줄)은 삭제 낱말 검사에서 뺀다.
- 따옴표 안 인자는 그 줄(`; | & 줄바꿈`으로 나눈 한 명령)에 셸·인터프리터(`LAUNCHER`·`INTERPRETER`)가 없을 때 뺀다. 있으면 전과 같이 본문 그대로 본다.
- `python`·`node`·`deno`·`bun` heredoc은 `program_deny()`가 본다: 문자열 밖의 `PROGRAM_DELETE`, 또는 문자열 밖의 `subprocess`·`os.system`·`getattr`·`exec` 같은 실행·동적 호출과 본문의 삭제 낱말이 함께 있으면 막는다. `ruby`·`perl`은 본문을 코드로 본다.
- `$(…)`·백틱 치환은 안쪽을 `check()`로 다시 검사한다(따옴표 안 `"$(rm …)"`·`` `rm …` ``은 전에 통과하던 구멍). 실행기 줄 안의 치환은 안쪽 텍스트도 코드로 본다(`bash -c "$(cat <<'EOF' …)"`).
- `bash <<EOF`·`ssh <<EOF`·`| bash`처럼 셸이 읽거나 받는 쪽이 모호한 heredoc은 본문을 코드로 본다(fail closed).
- 데이터 heredoc 본문에 삭제 낱말이 있고 같은 명령에 셸·인터프리터가 있으면(`cat > f.sh <<EOF … EOF` 뒤 `bash f.sh`) 막는다.
- 따옴표가 닫히지 않거나 치환 괄호가 안 맞으면 전체 텍스트를 전처럼 검사한다.

## 시험

`scripts/test_shell_guard.py`에 DENY 29건·ALLOW 12건을 추가만 했다(기존 줄 삭제·변경 0, `git diff 02e60a97 -- scripts/test_shell_guard.py`의 `-` 줄 0). 추가 전 13건이 빨강(오탐 9, 치환 속 삭제 통과 4)이었고, 지금은 4개 제공자 모두 통과한다.

```
$ python3 scripts/test_shell_guard.py
Ran 4 tests in 26.360s
OK
```

우회 시험: 셸에 먹이는 heredoc(`bash <<EOF`, `ssh <<EOF`, `cat <<EOF | bash`, `| xargs rm`), 치환(`$(…)`·백틱·따옴표 안·중첩·heredoc 본문 안), `;`·`&&` 뒤 삭제, 쓴 스크립트 실행, `getattr`·`os.remove`·`shutil.rmtree`·`Path.unlink`·`fs.rmSync`·`subprocess.run(['rm'…])` 인터프리터 heredoc, `bash -c "$(cat <<EOF …)"`·`eval "$(…)"`.

## 재생: 최근 14일 세션 기록의 shell_guard 차단 고유 명령 55건

수집: `~/.claude/projects`와 `%APPDATA%\orca\claude-profiles\*\home\projects`의 tool_result에서 `Blocked by scripts/shell_guard.py`가 든 줄 305건 → 고유 명령 55건. 원문은 `.fullops/local/RSI-35/blocked_commands.json`(커밋 안 함), 재생기 `replay.py`.

| 분류 | 건수 | 전 `check()` 차단 | 새 `check()` 차단 | 새 `check()` 허용 |
|---|---|---|---|---|
| 삭제 낱말이 heredoc 본문에만 있음 | 16 | 14 | 3 | 13 (전부터 허용 2 포함) |
| heredoc도 있고 heredoc 밖에도 삭제 낱말이 있음 | 14 | 14 | 12 | 2 (6번·24번) |
| heredoc 없음 | 25 | 20 | 17 | 8 (전부터 허용 5 포함) |

- 본문 전용 16건 중 전에 막힌 14건에서 11건이 풀렸다(79%). 남은 3건은 heredoc으로 쓴 스크립트를 같은 명령에서 `bash`·`python`으로 실행하는 형태(0번 `gen-theme.sh`, 17번 `s6.py`, 23번 `bash -n deploy-events.sh`)라 의도대로 막는다. 과제 기준(20건 중 15건)은 모은 표본이 14건뿐이라 비율로만 대조했다.
- 새로 풀린 건 중 heredoc 외: 3번(`grep -n '<삭제 낱말 패턴>' $s`), 16번(`sed -i` 인자 안 `rm` 임포트 줄), 42번(`fullops rsi add --hypothesis "…rm…"`). heredoc 밖에 삭제 낱말이 있는데 풀린 2건은 24번(`docker rm`은 `rm` 동사가 아님)과 6번(heredoc 뒤 단일 파일 `rm -f t-mcp.test.js`, 명시 대상·비재귀라 기존 규칙상 허용 형태)이며 이 과제가 그 규칙을 바꾼 것은 아니다.
- 실행 위치에 `rm -rf`·`Remove-Item`·`rmtree`·`docker volume prune` 등이 있는 사례(4·5·19·20·27·29–32·34·35·38·44–50·52–54 등)는 전부 계속 막힌다.

## 남은 오탐·우회 위험

- 쓴 스크립트를 다른 도구 호출에서 실행(`cat > f.sh <<'EOF' … EOF` 다음 호출에서 `bash f.sh`)하면 이 가드는 보지 못한다. heredoc 본문을 데이터로 푼 만큼 같은 호출 안의 쓰기+실행만 막는다. 전에도 파일 경로 실행은 문서화된 우회였다.
- `source /dev/stdin <<EOF`·`xargs rm <<EOF`는 받는 쪽이 DATA 목록에 없어 본문을 코드로 보지만, 명시 대상이 있는 비재귀 `rm`은 기존 규칙대로 허용된다(전과 같다).
- 인터프리터 heredoc의 문자열 이어붙이기(`'rm'+'tree'`)와 `getattr`·`exec` 없는 우회는 못 본다. 문자열 안 삭제 낱말은 같은 본문에 실행·동적 호출이 있을 때만 막는다.
- PowerShell 백틱 이스케이프는 bash 치환 백틱으로 읽힐 수 있다(짝이 안 맞으면 전체 텍스트를 전처럼 검사).
- 이 변경은 삭제 안전 게이트를 완화하므로 lead가 사람 승인을 받은 뒤 병합한다.

## lint 메모

- SIZE-002(변경 추가 1911줄): 기준 02e60a97 이후 lead의 RSI 회차 기록·배정 커밋이 함께 잡힌 값이다. 이 과제의 실제 변경은 `scripts/shell_guard.py` +174/-4, `scripts/test_shell_guard.py` +44, 이 보고서와 인박스뿐이다.
- SIZE-001(`shell_guard.py` 329줄, 상한 300): 데이터·프로그램 heredoc 분류와 치환 재검사가 한 번의 스캔에 묶여 있어 분할하면 `scan()`·`tokenize()`가 서로를 부르는 모듈 경계가 어색해진다. 경고로 두고 후속에서 분할을 판단한다.
- ANTI-002는 `DYNAMIC`·`EXEC_CALL` 정규식 문자열이 `exec(` 꼴로 잡힌 오탐이라 정규식을 `exec\w*\(`로 바꿔 해소했다(코드에 `eval`/`exec` 호출은 없다).

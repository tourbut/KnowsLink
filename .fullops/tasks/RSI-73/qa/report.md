---
title: RSI-73 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [RSI-73]
summary: Linux 설치기에서 확인 못 한 연결 뒤 --fresh로 새 연결을 시작할 길 주기
---

# RSI-73 검증 보고

테스트 레벨 lite. 코드 SHA `b981916c`, 브랜치 `fullops/ops`.

## 변경

- `scripts/autosetup/knowslink-setup.sh`: `--fresh` 인자를 `orca setup-connect`에 그대로 넘기고 usage에 적었다. exit 3이면 "웹에서 에이전트 연결 상태를 확인한 뒤 --fresh를 붙여 다시 실행하세요"로 끝낸다. 그 밖의 실패 문구는 그대로다.
- `scripts/autosetup/test_linux_fresh.py`(새 파일), `docs/hosts.md`에 `--fresh` 안내 한 문장.

## 종료 코드 확인

`set -o pipefail`이 이미 켜져 있고 `while` 루프는 0으로 끝나므로, 파이프의 종료 코드는 원래도 setup-connect의 값이었다. 파이프 구조는 바꾸지 않고 `||` 블록에서 `$?`만 갈랐다. exit 3 시험이 이 값을 확인한다.

## 결과 (Windows, Git Bash 5.2)

| 검증 | 결과 |
| --- | --- |
| `test_linux_fresh.py` (Git Bash, PowerShell에서 각각 실행) | 5/5 PASS |
| 같은 시험을 이전 설치기(`7255aa24`)에 실행 | `--fresh` 관련 3건 FAIL(exit 3 안내, argv 전달, usage), 나머지 2건 PASS |
| `test_get_registered.py` | 통과 |
| `test_console_encoding.py` (powershell, pwsh) | 5/5 PASS |
| `bash -n knowslink-setup.sh` | 통과 |

## 못 한 것과 남은 점

- 실제 Linux와 실제 relay에서는 실행하지 않았다. 시험은 `uname`·`id`·`node`·`curl`·`tar`가 가짜다.
- `agent.json`이 이미 있는 폴더에서는 `--fresh`를 줘도 setup-connect를 부르지 않는다(갱신만 한다). `setup-connect`의 기존 동작과 같고 별도 안내는 넣지 않았다.
- exit 3 안내 바로 위에 setup-connect의 JSON 줄이 보인다. 그 `message`는 "다시 연결하면 먼저 이 시도를 확인합니다"라서, 일시적 장애라면 `--fresh` 없이 다시 실행해도 확인될 수 있다. 문구 변경은 범위 밖(`reasons.ts`)이다.
- 설치기는 다음 플러그인 판부터 배포본에 반영된다. 릴리스·배포는 하지 않았다.

## 작업 중 hook 거부 1건

편집과 시험 실행을 한 Bash heredoc에 넣은 첫 명령을 `scripts/shell_guard.py`가 "삭제 단어가 든 heredoc"으로 거부했다(시험 코드의 `unlink`). 아무것도 바뀌지 않았다. 그 삭제 호출을 시험에서 빼고(케이스별 argv 파일), 파일 작성은 편집 도구로 하고 실행은 따로 했다. 직접 삭제·이동 명령은 실행하지 않았고, 시험과 설치기는 자기가 만든 임시 폴더만 스스로 정리한다. 이전 설치기 비교용 사본 `old.sh`는 세션 scratchpad에 남아 있다.

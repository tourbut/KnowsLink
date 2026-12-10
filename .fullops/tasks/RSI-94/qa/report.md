---
title: RSI-94 검증 보고
status: draft
updated: 2026-12-10
owner: tester
tasks: [RSI-94]
summary: Claude mod 시험(adapters/hooks/register.test.ts)을 make test에 묶어 lint 게이트가 전송 승인·차단 회귀를 잡게 하기
---

# RSI-94 검증 보고

## 결과 — 통과 (코드 SHA `beb30646a51e665429ac207c11e80d66372f3eb8`, Windows 11, Claude Code 2.1.341)

변경: `Makefile` `test-claude-mod` 목표(`test` 묶음, `-j9`), 도우미 `scripts/test_claude_mod.py`. 제품 코드·`adapters/hooks` 변경 없음.

| 확인 | 결과 |
|---|---|
| `python3 scripts/make.py test` | exit 0, Claude mod `13 pass 0 fail` |
| `register.ts`에 임시 결함(승인 답 검사를 무력화, 커밋 안 함) 후 `make.py test` | exit 2, `12 pass 1 fail` (`cancel, a failed dialog, ...`), 이후 `git checkout`으로 원복 |
| PATH에서 `claude` 폴더를 뺀 셸의 `make.py test-claude-mod` | `skip test-claude-mod: claude CLI not on PATH`, exit 0 |
| `make.py test` 전·후 해시: `$CLAUDE_CONFIG_DIR/settings.json`, `~/.claude/settings.json`, `~/.claude.json` | 무변경 |
| `make.py test` 시간 전 → 후 (각 1회) | 198초 → 137초. 편차(캐시 등)이며 단축 효과 아님. mod 시험 자체는 3~9초 |
| `fullops lint --from 5318f88c` | `통과: ERROR 0 / WARNING 1 / 실행 불가 0` |
| `fullops rsi check RSI-94` | `위반 0건` |

- 설정 격리: 격리 없이 `claude plugin test`를 돌리면 `$CLAUDE_CONFIG_DIR/.claude.json` 해시가 바뀌었다(실행 중인 세션이 쓴 것인지는 분리하지 않음). 격리 폴더로 돌리면 그 안에 `.claude.json`이 생긴다. 그래서 도우미가 `CLAUDE_CONFIG_DIR`을 임시 폴더로 준다.
- 재귀 실행: 시험은 `process.spawn`·`tool.call`을 가짜로 받아 모델이나 새 `claude` 세션을 부르지 않는다(`register.test.ts` 확인). 빈 설정 폴더(로그인 없음)에서도 13건 통과.
- WARNING 1건 `SLOP-004`: 건너뜀 안내 `print`이며 요구된 출력.
- 임시 폴더: `tempfile.TemporaryDirectory`가 자기 폴더만 지운다. `%TEMP%\tmp*` 개수 실행 전후 9 → 9.
- 못 한 것: Linux·macOS 실행, `claude plugin test`가 없는 구버전 CLI(그 경우 실패로 드러남). PATH 없는 경우는 전체 `test`가 아니라 해당 목표만 실행.
- 남은 시험용 자료: 세션 scratchpad의 `probe/`, `cfg/`, 로그(레포 밖, 세션 한정).

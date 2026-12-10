---
title: RSI-90 검증 보고
status: review
updated: 2026-12-10
owner: tester
tasks: [RSI-90]
summary: orca-plugin 자체 시험을 make test에 묶어 lint 게이트가 플러그인 결함을 잡게 하기
---

# RSI-90 검증 보고

## 결과: 통과

- 대상 커밋: `50894b21` (base `eb543c42`). 변경은 `Makefile` 하나: `test-orca-plugin` 대상, `test` 목록·`.PHONY`에 이름 추가, `-j5`를 `-j6`으로.
- 대상은 `command -v orca`가 있으면 `orca plugin test orca-plugin --json`, 없으면 `skip test-orca-plugin: orca CLI not on PATH` 한 줄 뒤 exit 0.

## 확인 출력

| 확인 | 결과 |
|---|---|
| `python3 scripts/make.py test` | exit 0, `# tests 10 / # pass 10 / # fail 0`, `"ok": true` |
| 결함 주입: `worker.ts` `arrived()`의 저장값을 `n` → `n + 1` | exit 2, `# pass 6 / # fail 4`, `make[1]: *** [Makefile:38: test-orca-plugin] Error 1` |
| 되돌린 뒤 `git status` | `orca-plugin` 변경 없음(당시 미커밋 `Makefile`만) |
| PATH에서 orca 폴더 제거 | 대상 단독·`make test` 전체 모두 exit 0, 건너뜀 안내 출력 |
| `fullops lint --from eb543c42…` | ERROR 0 / WARNING 0. `product-test`는 "코드 파일 변경 없음"으로 건너뜀(위 `make test` 직접 실행으로 확인) |
| `fullops rsi check RSI-90` | 위반 0건 |

## 시간

- 전: 99초. 후: 1회 164초, 2회 98초. 시험 단독은 약 5초.
- 병렬 묶음이라 전체 증가는 측정 오차 안으로 본다. 164초의 원인은 확인하지 않았다(ops 작업 동시 실행 가능성).

## 못 한 것·위험

- Linux는 실행하지 않았다. Orca 터미널 밖의 Linux에서 `orca`는 GNOME 화면 낭독기(`/usr/bin/orca`)일 수 있어, 건너뛰지 않고 낭독기를 실행한 뒤 실패할 수 있다. 승인 범위(`orca` PATH 확인)대로 두었다. 필요하면 후속 과제로 Linux 분기(`orca-ide`)를 더한다.
- `orca`는 있지만 `plugin test`가 없는 구버전 Orca에서는 `make test`가 실패한다(확인하지 않음).
- `docs/development.md`의 `make test` 설명(`-j4`, 목록)은 이전부터 낡았고 갱신 범위 밖이라 두었다.
- ops의 SAR-FASTSHIP-001-OPS가 같은 `test:` 줄을 바꾸면 병합 충돌이 날 수 있다.

## 환경 메모

- 이 워크트리에 `adapters/node_modules`가 없어 변경 전 `make test`가 `tsc` 미발견으로 실패했다. `python3 scripts/make.py install` 뒤 통과.
- 기존 `test_shell_guard.py`는 실행마다 `%TEMP%\shell-guard-ws-*`를 남긴다(이번 변경과 무관, 삭제하지 않음).
- 로그: `D:/workspace/KnowsLink/.devtools/rsi-90/`(`before.log`, `after1.log`, `after2.log`, `defect.log`, `noorca.log`).
- 선택: `--json`을 써서 결과 객체를 로그에 남긴다. 되돌리기는 `git revert 50894b21`.

## round 1: Orca 터미널에서만 실행 (통과)

- `143f22a0`(base `bf72a6fd`): `test-orca-plugin` 조건에 `[ -n "$$ORCA_APP_VERSION" ]` 추가. 위 round 0의 PATH 확인만 하던 조건과 Linux 낭독기 위험을 대체한다.
- `python3 scripts/make.py test-orca-plugin`, Orca 터미널(`ORCA_APP_VERSION=1.4.304`): exit 0, tests 10 / pass 10 / fail 0, `"ok": true`.
- `env -u ORCA_APP_VERSION python3 scripts/make.py test-orca-plugin`(빈 값도 동일): exit 0, `skip test-orca-plugin: orca CLI not on PATH`.
- `fullops lint --from bf72a6fd…`: ERROR 0 / WARNING 0, `product-test`는 코드 파일 변경 없음으로 건너뜀. `fullops rsi check RSI-90`(완료 전, 범위 `3c83419e..da25f31c`): 위반 0건.
- 한계: Linux 미실행, `make test` 전체 재실행 안 함. Orca 밖에서는 `orca`가 PATH에 있어도 안내 문구가 "not on PATH"다(문구 유지 지시).

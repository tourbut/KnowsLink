---
title: RSI-91 검증 보고
status: review
updated: 2026-12-10
owner: tester
tasks: [RSI-91]
summary: web·mcp 자체 시험을 make test 묶음에 더해 lint 게이트가 웹 화면·MCP 서버 결함을 잡게 하기
---

# RSI-91 검증 보고

## 결과: 통과

- 대상 커밋 `b25c0bbe` (base `db95883c`). 제품 변경은 `Makefile`뿐: `test-web`·`test-mcp` 추가, `test` 묶음과 `.PHONY` 갱신, `-j6`에서 `-j8`로.
- `web/test`·`mcp/src` 기존 시험 무변경, 의존성 추가 없음. `web/node_modules` 없는 워크트리에서 실행했다.

## 확인 출력

| 확인 | 결과 |
|---|---|
| `python3 scripts/make.py test` 2회 | exit 0, web `# pass 19 / # fail 0`, mcp `17 passed; 0 failed` |
| 결함: `web/src/view.js` `hash.slice(1)`을 `slice(0)`으로 | exit 2, `not ok 15 - hashID …`, `test-web] Error 1` |
| 결함: `mcp/src/shell.rs` 도구 이름 대체값 `-`를 `_`로 | exit 2, `tool_paths_stay_one_segment ... FAILED`, `test-mcp] Error 101` |
| PATH에서 `.cargo` 제거 | exit 0, `skip test-mcp: cargo not on PATH` |
| 게이트: 위 mcp 결함을 임시 커밋하고 `fullops lint --from b25c0bbe` | exit 2, `[failed] product-test`. 임시 커밋은 되돌림 |
| `fullops lint --from db95883c…` | ERROR 0 / WARNING 0. `product-test`는 "코드 파일 변경 없음"으로 skipped(위 직접 실행이 근거) |
| `fullops rsi check RSI-91` | 위반 0건 (`c5bfc3ad..b25c0bbe`) |

```text
# pass 19
test result: ok. 17 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out
test result: FAILED. 16 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out
skip test-mcp: cargo not on PATH
통과: head b25c0bbe417e / ERROR 0 / WARNING 0 / 실행 불가 0
```

## 시간 (`make test` 전체)

| 실행 | 시간 | mcp 컴파일 |
|---|---|---|
| 변경 전 | 147초 | 해당 없음 |
| 변경 후 1회(`mcp/target` 없음) | 108초 | 53.6초 |
| 변경 후 2회 | 118초 | 1.3초 |

각 1회 측정이고 실행 간 편차(98~147초)가 커서, 두 대상 추가로 늘어난 시간은 편차 안이다. 빨라졌다는 뜻은 아니다.

## 선택

- 지시서의 `cargo test --manifest-path mcp/Cargo.toml` 대신 `cd mcp && cargo test --locked`를 썼다. rustup은 작업 폴더에서 `rust-toolchain.toml`을 읽어, 루트에서 실행하면 `stable`, `mcp`에서는 고정 `1.99.1`이다(`rustup show active-toolchain`으로 확인).
- `web`은 `npm test` 대신 지시서대로 `node --test test/*.test.js`. 글롭은 make의 sh가 푼다(`scripts/make.py` 경유 19건 실행 확인).
- 되돌리기: `git revert b25c0bbe`.

## 못 한 것·위험

- Linux는 실행하지 않았다.
- cargo가 없는 환경에서는 mcp 시험 없이 통과한다(지시서 요구). 게이트 통과가 mcp 시험 실행을 뜻하지 않을 수 있다.
- cargo는 있고 `1.99.1`이나 crate 캐시가 없는 환경은 첫 실행에 네트워크가 필요하다(확인하지 않음).
- `docs/development.md`의 `make test` 설명(`-j4`, 목록)은 이전부터 낡았고 범위 밖이라 두었다.
- 로그: `D:/workspace/KnowsLink/.devtools/rsi-91/` (`before`, `after1`, `after2`, `defect-web`, `defect-mcp`, `nocargo`, `gate-mcp`의 `.log`).

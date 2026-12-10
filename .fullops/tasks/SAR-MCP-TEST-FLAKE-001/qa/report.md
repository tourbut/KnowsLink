---
title: SAR-MCP-TEST-FLAKE-001 검증 보고
status: draft
updated: 2026-12-11
owner: web
tasks: [SAR-MCP-TEST-FLAKE-001]
summary: make test 전체 실행에서만 나는 adapters mcp.test 간헐 실패(MCP synthetic boundary check failed) 원인을 찾아 고치기
---

# SAR-MCP-TEST-FLAKE-001 검증 보고

## 결론

- 원인(시험 쪽): 시험 서버가 `listen(0)`으로 받은 포트가 WHATWG Fetch 금지 포트(1719, 2049, 5060, 6000, 6665-6669, 10080 등)이면 Node `fetch`가 연결 없이 `fetch failed`(cause `bad port`)로 거절한다.
- 이 개발 호스트의 TCP 동적 범위가 기본값이 아닌 1024–15000이다(`netsh int ipv4 show dynamicport tcp`). 그 안에 금지 포트 19개가 있어 bind 약 700회에 1회꼴로 걸린다. 리눅스 기본 범위(32768–60999)에는 금지 포트가 없다.
- mcp.test의 유일한 실제 네트워크는 redirect 검사다. 금지 포트가 걸리면 `adapter.request`는 거절되지만 서버에 닿지 않아 `requests`가 0이 되고, `assert.equal(requests, 1, "redirect must not follow even a local target")`가 실패한다. 같은 빌드의 단독 실행이 통과하는 것과도 맞는다(포트가 무작위다).
- 같은 원인이 `listen(0)` + fetch를 쓰는 시험 11개(14곳) 모두에 있다. 전체 실행은 bind가 많아 어느 파일이든 하나가 걸릴 확률이 커진다.

## 근거(실패 출력 발췌)

- 루프백 프로브(`listen(0)` → 302 서버 → `fetch`, 4개 동시 × 300회): `{"ok":299,"fetch failed bad port":1}`.
- 수정 전 부하 실행(TEST_JOBS=8 + `go test -race -count=1 ./internal/...` 동시) 중 relay-failure.test: `actual: 'fetch failed'`, `expected: 'relay HTTP 401 invalid_auth'`. 새 서버에 처음 보내는 요청이라 keep-alive 경합이 아니다.
- RSI-95의 mcp.test 실패는 catch가 오류를 버려 원문이 없다. 위 기제가 그 자리의 단언을 실패시키는 유일한 네트워크 경로라서 같은 원인으로 판정했다(직접 출력으로 확인하지는 못함).

## 수정

- `adapters/src/test-listen.ts`(새 파일): `listenLocal(server)`가 127.0.0.1에 bind하고, 금지 포트를 받으면 닫고 다시 bind한다.
- 시험 11개의 `listen(0, "127.0.0.1")` 14곳을 `await listenLocal(server)`로 바꿨다. 기대 값과 단언은 그대로다(포트 선택만 바뀜).
- `mcp.test.ts`, `trial-boundaries.test.ts`의 `main().catch`가 실패한 단언·오류를 출력한다. 출력되는 값은 합성 fixture뿐이고 실제 비밀값은 없다.
- helper 확인: 첫 `address()`가 6000을 돌려주게 만든 스텁에서 다시 bind하고 fetch가 `ok`를 받았다(임시 스크립트, 커밋 안 함).

## 검증

| 조건 | 결과 |
|---|---|
| 수정 전 `python3 scripts/make.py test` | 3/3 통과(재현 안 됨, Go는 캐시됨) |
| 수정 전 mcp.test 단독 24개 동시 × 3회(node 24) + 24개 동시 × 2회(node 22.22.2) | 120/120 PASS |
| 수정 전 부하 실행 10회 | mcp 10/10 ok. 다른 파일 실패 4회: trial-boundaries 2, relay-failure 1(`fetch failed`), codex-session 1(`'failed' !== 'denied'`) |
| 수정 후 부하 실행 20회 | mcp.test 19/19 ok(fix4는 실행 자체가 아래 외부 종료로 결과 없음). fix6~fix20의 15회 연속 전체 통과 |
| `npm test --prefix adapters` | `all 27 test files passed` |
| `npm run check`(prettier, eslint, tsc) | 통과 |

## 남은 간헐 실패(이번 범위 밖)

- trial-boundaries `/v1/send`(fix1): `The input did not match the regular expression /too large/. Input: 'TimeoutError: relay request timed out'`. 부하에서 65537바이트 응답이 시험이 지정한 100ms 스트림 제한을 넘는다. 시간 의존 단언이고 금지 포트와 무관하다. 대기값을 바꾸면 시험의 뜻(100ms 제한 확인)이 바뀌므로 손대지 않았다. 후속 과제 후보다.
- 외부 종료(fix2~fix5, 23:54:00–23:54:41): 동시에 돌던 시험 여러 개가 같은 순간 출력 없이 끝났다. fix4는 run-tests.mjs 자체가 출력 0바이트로 exit 1이었다. 시험 단언 실패가 아니다. 같은 시간 다른 세션(main checkout `make lint`, fullops `cargo test`)이 돌고 있었다. 저장소 안의 kill 경로(`orca-host.ts` `stop`)는 시험에서 불리지 않는다. 원인 프로세스는 찾지 못했다.

## RSI-97 사례(coor 문의)

- `run-tests.mjs`는 파일마다 `--- ok|FAIL dist/<이름>.test.js`(stdout)와 끝에 `FAILED: …`(stderr)를 출력한다. 따라서 이 줄들이 없이 `Error 1`만 남았다면 run-tests.mjs가 결과를 출력하기 전에 죽은 것이다. 위 fix4(출력 0바이트, exit 1)와 모양이 같다. 이 경우 금지 포트 원인이 아니라 외부 종료로 본다. 다만 lint가 출력 일부만 보관했을 가능성은 확인하지 못했다.
- 개별 결과는 파일이 끝나야 출력되므로 도중에 죽으면 이름이 남지 않는다. 추적을 막는 요인이 맞다. 시작 줄을 바로 출력하는 변경은 이번 범위 밖이며, 필요하면 후속 과제로 둔다.

## 되돌리기

이 과제 커밋을 revert한다(시험 코드만 바뀜).

## lint

```
[passed] product-lint: python3 scripts/make.py lint (19.6초)
[passed] product-test: python3 scripts/make.py test (57.3초)
WARNING SIZE-001 codex-session/connect-simple/inbox.test.ts 각 +1줄(import), 기존 상한 초과
통과: head b63218aa1540 / ERROR 0 / WARNING 3 / 실행 불가 0
```

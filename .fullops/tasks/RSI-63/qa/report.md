---
title: RSI-63 검증 보고
status: done
updated: 2026-12-10
owner: web
tasks: [RSI-63]
summary: adapters README 송신 실패 안내를 NEXT_BY_CODE와 맞추고 대조 시험 더하기
---

# RSI-63 검증 보고

## 변경

- `adapters/README.md` "불확실한 송신은 …" 문단의 코드별 문장을 `NEXT_BY_CODE`(`adapters/src/mcp-shared.ts`) 뜻으로 고쳤다. 12개 코드 전부를 이름으로 적고, relay 미도달(outage) 안내 한 문장을 더했다. 재시도·receipt·idempotency_conflict·철회 문장은 그대로다. 문서 줄 순증 0.
- `NEXT_BY_CODE`에 `export`만 붙였다(값·동작 무변경).
- 새 시험 `adapters/src/readme-next.test.ts`, `adapters/run-tests.mjs` 목록 한 줄.

## 시험

- 문단은 "불확실한 송신은"으로 시작하는 줄로 찾고, 없으면 실패한다. 코드 목록은 `NEXT_BY_CODE.keys()`에서 읽는다.
- 코드 일치는 앞뒤 `[a-z_]` 경계로 본다(`capacity`가 `service_capacity`에 묻히지 않게).
- 음성 확인: 같은 시험 안에서 코드 하나씩 지운 메모리 사본 12개가 모두 그 코드 하나만 누락으로 잡는다.

## 실행 결과 (Node v22.22.2)

```
--- ok dist/readme-next.test.js (0s)
readme-next: 12 codes named
all 22 test files passed
```

`npm run check`(prettier·eslint·tsc) 통과.

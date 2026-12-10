---
title: RSI-47 검증 보고
status: draft
updated: 2026-12-10
owner: web
tasks: [RSI-47]
summary: adapters/src/mcp.ts를 도구 묶음별 모듈로 나눠 각 500줄 이하로(동작 무변경)
---

# RSI-47 검증 보고

## 범위

`adapters/src/mcp.ts`(955줄)를 조립·기동 진입점과 도구 묶음별 모듈 7개로 나눴다. 도구 이름·스키마·설명·등록 순서·응답은 그대로 옮겼다. 시험 파일과 `package.json`은 바꾸지 않았다. 모듈 구성은 [D10 RSI-47 절](../../../docs/design-docs/module-design.md#플러그인-mcp-서버-모듈-구성--rsi-47)에 적었다.

## 줄 수 (`wc -l`, 상한 500)

| 파일 | 줄 |
|---|---|
| `adapters/src/mcp.ts` | 113 |
| `adapters/src/mcp-shared.ts` | 91 |
| `adapters/src/mcp-events.ts` | 186 |
| `adapters/src/mcp-approval.ts` | 98 |
| `adapters/src/mcp-receive.ts` | 95 |
| `adapters/src/mcp-connect.ts` | 193 |
| `adapters/src/mcp-trial.ts` | 100 |
| `adapters/src/mcp-text.ts` | 181 |

## tools/list 비교

[tools-list.mjs](tools-list.mjs)가 빌드한 `dist/plugin.js`를 세 환경(default, codex: `KNOWSLINK_SESSION_HOST=codex`, orca: `KNOWSLINK_HOST=orca`)으로 띄워 2025-06-18 `initialize` 뒤 `tools/list` 결과를 정렬 없이 직렬화한다. 조건부 등록(`knowslink_session`, orca `knowslink_send`·`knowslink_receive`)까지 덮는다.

```
ec73c07a8b831e8640c915ab2e19b4374341be23a61d67b98599e4239949cef5 *tools-before.json
ec73c07a8b831e8640c915ab2e19b4374341be23a61d67b98599e4239949cef5 *tools-after.json
```

`cmp` 결과 동일. before는 base 소스를 Node 22.22.2로 새로 `npm ci`·빌드해 떴다(작업 전 `dist/`는 12-02 빌드라 쓰지 않았다).

## 검사 (Node 22.22.2, `adapters/`)

- `npm run check`(format:check·lint·typecheck): 통과.
- `npm test`: `all 14 test files passed`. 발췌: `PASS: MCP initialize/discovery, held without network/key reads, invalid config, redirect rejection; no secrets in tool output`, `PASS: codex session bind/decline/single receiver/take/per-send approval/no elicitation/parallel first call/2026 MRTR/forged and replayed requestState`, `PASS: SSE initial/push/reconnect/coalesce/serial/fallback/cancel and strict metadata frames`.

## 못 한 것

- `events/list`·`events/stream`(2026-07-28 era)은 직렬화 비교에 넣지 않았다. 기존 `events.test.ts`·`mcp.test.ts` 통과로 대신한다.
- 시스템 기본 Node 24·npm 11은 `engines`에 막혀 `npm ci`가 실패한다. 검증은 `.devtools/node-v22.22.2-win-x64`로 했다.

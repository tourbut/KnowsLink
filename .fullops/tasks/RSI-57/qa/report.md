---
title: RSI-57 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-57]
summary: docs/hosts.md 연결 실패 사유 표를 reasons.ts와 맞추고 대조 시험 더하기
---

# RSI-57 검증 보고

## 변경

- `docs/hosts.md` 사유 표: `unreachable` 아래에 `server_unavailable`, `unexpected` 두 행.
- `adapters/src/reasons.ts`: `REASONS` export 한 줄. 목록은 `TEXT.ko` 키이고, `Record<Reason, string>` 타입이라 `Reason`과 어긋나면 typecheck가 실패한다. 문구·판정 무변경.
- `adapters/src/hosts-reasons.test.ts`(새 파일), `adapters/run-tests.mjs` 목록 한 줄.

## 검증

Node v22.22.2, `adapters/`.

- `npm test`: `all 19 test files passed` (`--- ok dist/hosts-reasons.test.js` 포함).
- `npm run check`: format:check, lint, typecheck 통과.
- 두 행을 빼고 `node dist/hosts-reasons.test.js` 실행: exit 1. 행을 되돌리면 exit 0.

```
AssertionError [ERR_ASSERTION]: docs/hosts.md reason table is missing codes
+ [
+   'server_unavailable',
+   'unexpected'
+ ]
```

시험 범위: 코드의 사유가 표에 있는지만 본다. 표에만 남은 옛 사유와 뜻 문구는 대조하지 않는다.

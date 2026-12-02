---
title: SAR-MCP-STDIO-SDK2-001-DEV QA (lite)
status: draft
updated: 2026-12-03
owner: dev
summary: SDK 2.4.0 이행·MRTR 승인·structuredContent lite QA
---

# SAR-MCP-STDIO-SDK2-001-DEV QA (lite)

## SDK·스펙 확인 메모

- 근거: `@modelcontextprotocol/server`·`client` 2.4.0 README·`.d.mts`, v2.4.0 docs(upgrade-to-v2, support-2026-07-28, servers/input-required, examples/mrtr).
- 패키지: 1.x `@modelcontextprotocol/sdk` → `server`/`client` 분리. import는 `@modelcontextprotocol/server`, `/server/stdio`, `@modelcontextprotocol/client`, `/client/stdio`.
- 서버 API: `registerTool` inputSchema는 Standard Schema(`z.object`), raw shape는 deprecated. `setRequestHandler`/`setNotificationHandler`는 스키마 대신 method 문자열. `callTool`의 결과 스키마 인자 제거.
- era: stdio 두 era 동시 제공은 `serveStdio(factory)`. `server/discover`면 modern, `initialize`면 legacy 인스턴스를 연결마다 고정한다. 탐색 뒤 fallback이면 factory가 다시 불린다.
- MRTR: 2026-07-28에는 server→client 요청이 없다(`ctx.mcpReq.elicitInput`은 modern에서 throw). handler가 `inputRequired({inputRequests, requestState})`를 반환하고 클라이언트가 `inputResponses`·`requestState`를 실어 재호출한다.
- `requestState`는 공격자 입력이다. `createRequestStateCodec`(HMAC-SHA256, 서명만·암호화 아님, TTL)을 `ServerOptions.requestState.verify`에 두면 실패 시 handler 전에 `-32602`.
- legacy 호환: SDK legacy shim(기본 켜짐)이 2025 연결에서 `inputRequired` 반환을 실제 `elicitation/create`로 보내고 handler를 재진입한다. verify 훅도 매 라운드 돈다. 한 handler로 두 era를 쓴다.

## 구현 선택

- 승인 게이트 하나(`mcp.ts` `ownerAccepts`): AsyncLocalStorage로 호출 ctx를 읽어 첫 라운드는 일회 코드+nonce를 서버 메모리에 두고 `input_required`, 재진입은 nonce를 지우고(한 번만) 응답 코드·대화상자 본문 일치를 본다. `CodexSession`은 바뀌지 않았다.
- legacy 전용 `elicitInput` 분기를 따로 두지 않고 shim을 썼다. legacy 클라이언트가 받는 wire(`elicitation/create`, 5분)는 이전과 같다. 되돌리려면 `inputRequired.legacyShim:false` + 기존 `elicitInput` 분기 복구.
- 대화상자 동안 호출을 붙잡지 않으므로, 그 사이 다른 `on`은 자기 대화상자를 받을 수 있다. 결속은 하나뿐이다(D05 기록).

## 시험 결과 (2026-12-03, Windows, Node 22)

- `npm run check`(prettier·eslint·tsc) 통과. `npm test` 14개 PASS. 발췌:
  - `PASS: codex session bind/decline/single receiver/take/per-send approval/no elicitation/parallel first call/2026 MRTR/forged and replayed requestState`
  - `PASS: orca schema, ... untrusted receive, ...`(structuredContent = text JSON 확인 추가)
- 새 시험(`codex-session.test.ts` 7·8절): modern pin 클라이언트에서 decline·blind·wrong → declined, 코드 입력 → bound·발송, `structuredContent`가 text JSON과 같음, elicitation 미선언 modern 클라이언트 → declined, state 끝 2자 변조 → `-32602`, 같은 state·코드 재사용 → denied(재발송 없음), 다른 본문으로 옮긴 state → denied. requestState 안에 코드 없음.
- 변이 확인: nonce 일회 삭제를 빼면 「a replayed requestState never sends again」로 실패한다.
- 블랙박스: `python scripts/package_plugin.py --verify` — claude·codex·claude-desktop 추출본 standalone MCP 시험 PASS, 준비·개인 폴더 경계 PASS. Dots 제외.

## 확인하지 않은 것

- modern 연결의 `notifications/message`(자동 수신 알림) 실제 도착은 시험하지 않았다. SDK modern 레지스트리와 stdio passthrough 경로만 코드로 확인했다.
- 실제 Codex·Claude Code 호스트에서의 MRTR 대화상자 표시는 미검증(로컬 SDK 클라이언트로만).
- 배포: 설치 파일 형식·버전 동일. `make plugin`으로 다시 묶어 배포한다.

# MCP Events 조사 (2026-12-03, 읽기 전용)

## 1. 스펙: Events는 core가 아니라 공식 확장
- 식별자 `io.modelcontextprotocol/events`, 확장 단계 **Beta**, SEP-3415 **Final**, Tasks and Events WG 관리. 프로토콜 `2026-07-28` 이상 필요(per-request capabilities·`server/discover`·`subscriptions/listen`에 기댐). [overview](https://modelcontextprotocol.io/extensions/events/overview), [events.mdx](https://github.com/modelcontextprotocol/ext-events/blob/main/specification/beta/events/events.mdx), [SEP-3415](https://modelcontextprotocol.io/seps/3415-events-extension.md)
- 협상: 서버는 `server/discover`의 `capabilities.extensions["io.modelcontextprotocol/events"]`(옵션 `listChanged`)로 광고. 클라이언트는 요청마다 `_meta["io.modelcontextprotocol/clientCapabilities"].extensions`에 선언(MAY). 미광고 서버에 `events/*`를 보내면 안 되고(MUST NOT), 미지원 서버는 `-32601`. (events.mdx 38-80행)
- 메서드: `events/list`(이벤트 타입: name·inputSchema·payloadSchema·delivery). 배달 3종은 모두 선택, 이벤트 타입마다 부분집합 광고.
  - Poll `events/poll`: 상태 없음, `{events,cursor,nextPollMs,truncated}`.
  - Push `events/stream`: 구독마다 긴 요청 1개. HTTP는 POST가 SSE 응답, **stdio는 stdout 알림**. 알림 `notifications/events/active`(첫 확인, heartbeatMs) → `event` → `heartbeat`(MUST, 기본 30s 권장) / `error` / `terminated`. `_meta["io.modelcontextprotocol/subscriptionId"]`=요청 id. stdio 취소는 `notifications/cancelled`. 서버 SDK는 이 요청을 동시 요청 상한에서 빼야 함(MUST). (289-372행)
  - Webhook `events/subscribe`·`events/unsubscribe`: https callback, TTL 갱신, Standard Webhooks HMAC 서명, 엔드포인트 검증·SSRF 방어·redirect 금지(MUST).
  - `notifications/events/list_changed`만 core `subscriptions/listen` 스트림으로 온다.
- 인가: 인증된 경우 구독 시 권한 검사 MUST, 배달 시 재검사 SHOULD, 이벤트 수신은 행동 권한이 아님. 미인증 서버는 poll·push만(webhook 불가). 새 턴 생성은 규범 없음(호스트 재량). (837-845행)

## 2. Rust rmcp
- 3.12.0(고정) 소스(`~/.cargo/registry/.../rmcp-3.12.0/src`)에 `events/*`·`io.modelcontextprotocol/events` 0건. `subscriptions/listen`만 있음.
- 최신 3.12.1(2026-12-02) CHANGELOG에도 Events 없음. **PR #1489 "feat: support the Events extension (SEP-3415)" open**(11-24 생성, 12-02 갱신): `ServerHandler::events()`→`EventsServer`, 비기본 feature 3개. [PR](https://github.com/modelcontextprotocol/rust-sdk/pull/1489). 병합·릴리스 시점 미확인.
- 우리 `mcp/`는 rmcp 모델 타입만 쓰고 events/*는 JSON 그대로 Go 내부 API로 전달하므로 SDK 지원과 무관하게 이미 동작.

## 3. TypeScript SDK 2.4.0 (adapters)
- `adapters/node_modules/@modelcontextprotocol/{core,server,client}` 2.4.0(npm latest, 2026-10-23)에 `events/*` 0건. `subscriptions/listen`·`notifications/subscriptions/acknowledged`만, 필터는 core 4필드(`core/dist/schemas-DscsoNZN.mjs:523`).
- **PR #3209 "feat: Events extension (SEP-3415)" open**(11-19): `ext/events` 서브패스, experimental, `new McpServer(info,{extensions:[events]})`. 선행 #3203(listen 확장점) open. 미릴리스.

## 4. 클라이언트 지원
- 공식 [client matrix](https://modelcontextprotocol.io/extensions/client-matrix.md): Claude web·Desktop·Code **빈칸**. Events 지원은 ChatGPT(webhook), OpenCode(push), Hermes·OpenClaw·Eve(webhook), fast-agent(poll·push). Grok 행 없음.
- Claude Code: [mcp docs](https://code.claude.com/docs/en/mcp.md)·[CHANGELOG](https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md)(2.1.335까지)에 Events 언급 0건 → **미지원(근거 없음)**. 서버 push 경로는 Channels(`notifications/claude/channel`, research preview, stdio, 2026-07-28 협상 서버는 채널 등록 안 됨 → `MCP_PROTOCOL_NEGOTIATION=legacy`)와 `type:"ws"` 원격(OAuth 없음).
- Grok Bot: xAI "MCP support" 표(docs.x.ai/llms-full.txt 135028·135061행) "**Subscriptions & MCP Events (`resources/subscribe`, webhooks) — Not yet supported, Planned post-beta**". stdio는 Bot 클라우드 컴퓨터에서 지원.

## 5. 레포 현황
- Go relay `internal/relay/remote_events.go`(560행): 이벤트 `knowslink.text.arrived`, payload `{arrival:true}`만. webhook(Standard Webhooks 서명, challenge, seal 키 없으면 `events_webhook_unavailable`, TTL ≤1h, lease·재시도, pg LISTEN 루프 `RemoteEvents`) + Beta `events/poll`(상태 없음, cursor=대기 집합 digest, `nextPollMs:30000`). OpenAI 형식(`capabilities.events`)과 Beta 형식을 함께 광고, Beta 판정은 `_meta` 선언. **`events/stream`(push) 없음**(interface-design.md 263행에 '하지 않음' 결정, 유일 사용자 Dots가 webhook만 썼기 때문).
- Rust `mcp/src/shell.rs`: 공개 `POST /mcp` 셸. `events/list|poll|subscribe|unsubscribe`를 `/internal/mcp/{method}`로 전달(257행), 요청당 10s DEADLINE·단발 응답이라 SSE 스트림 불가. `catalog.rs:56-62` discover가 확장 광고(`listChanged` 없음).
- relay SSE `GET /v1/text/events`(`text_events.go`, `http.go:235`): 인증, `ready`·`arrival` 빈 payload 도어벨, 55s 수명, pg notify 기반. 소비자 `adapters/src/text.ts:72 listen()`(`core.ts:95 openEvents`) → `orca watch`·public-node 자동 수신.
- 로컬 stdio `adapters/src/mcp.ts:54`: 도착 시 `notifications/message`(logging, SEP-2577로 2026-07-28에서 deprecated)로 알림. Events 없음.
- Grok 도착 알림은 Events 대신 relay→Grok Bot routine webhook으로 이미 구현(SAR-GROK-WAKE-002, README 33·69행).

## 6. 추천
- 현실: Claude Code·Grok 모두 Events 클라이언트가 아님. 지금 구현해도 두 호스트에서 실제 알림은 확인 불가. 확인 가능한 기준 클라이언트는 fast-agent(poll·push)·OpenCode(push).
- 원격 `/mcp`(Rust): poll·webhook은 이미 있음. 추가할 것은 `events/stream` 하나. Rust가 SSE 응답을 열고 Go 내부 API의 도착 스트림(`/v1/text/events`와 같은 pg notify 경로를 remote 토큰용 내부 엔드포인트로)을 받아 `active`→`event`→`heartbeat`(30s 미만)로 변환. 10s DEADLINE·동시 요청 상한 예외 필요. rmcp #1489 릴리스 전엔 손으로(지금 구조 그대로), 릴리스 후 타입만 교체.
- 로컬 stdio(adapters): `events/list`+`events/stream`을 stdio에 직접 구현, 기존 `TextTransport.listen()` 도어벨을 `notifications/events/event`로 변환. SDK 2.4.0에 타입 없음 → 커스텀 메서드 핸들러 등록 가능 여부 미확인, 불가하면 #3209 릴리스 대기. `notifications/message`는 legacy 클라이언트용으로 유지.
- 폴백: 클라이언트 미선언 시 지금처럼 webhook(Dots/ChatGPT)·routine webhook(Grok)·Channels(Claude Code, legacy 협상)·`notifications/message`.
- 검증 계획: ① 단위·통합: stdio·HTTP에서 `events/stream` 왕복(active 첫 프레임, subscriptionId, heartbeat, 취소 시 해제, 미선언 클라이언트 무영향). ② 기준 클라이언트: fast-agent로 원격 `/mcp`(OAuth)·로컬 stdio에 push 구독, 메시지 1건 보내 `notifications/events/event` 수신 로그 저장. ③ Claude Code: 최신판 `claude --debug`로 연결 후 discover 요청 `_meta`에 events 선언이 있는지 캡처. 없으면 '미지원' 기록 후 Channels로 대조. ④ Grok Bot: 연결 시 relay 로그에서 `events/*` 호출·`_meta` 선언 유무 확인. 0건이면 xAI 'Not yet supported'와 일치로 기록, routine webhook 유지.

---
title: "SAR-MCP-RUST-API-001 스파이크: rmcp 3.12.0으로 Go `/mcp`와 같은 응답을 낼 수 있는가"
status: draft
updated: 2026-12-01
owner: dev
summary: "rmcp 3.12.0 스파이크: Go /mcp 응답 모양을 낼 수 있는지 항목별 가능/불가와 방법"
---

# SAR-MCP-RUST-API-001 스파이크: rmcp 3.12.0으로 Go `/mcp`와 같은 응답을 낼 수 있는가

**결론: 1번 과제(SAR-MCP-RUST-SVC)는 진행할 수 있다.** 다만 rmcp 기본 동작만으로는 Go 응답을 낼 수 없다. Go와 같은 모양을 만드는 일은 rmcp 앞에 두는 axum 레이어가 맡아야 한다(본문을 먼저 읽고, 검사하고, 직접 응답을 쓰고, rmcp 응답은 다시 인코딩한다). rmcp가 실제로 맡는 일은 `initialize`·`server/discover`·`tools/*` 디스패치와 `events/*`(`on_custom_request`)뿐이다.

측정일: 2026-12-01. rmcp `=3.12.0`, axum 0.8.9, cargo 1.99.1, go 1.27.1(바이트 대조용).

## 항목별 결과

| 항목 | 가능/불가 | 방법 | 근거 |
|---|---|---|---|
| A-1 legacy 도구 거절 200 `-32602` + `data.reason` | 가능 | axum 앞단 | rmcp 기본: `200 {"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"tools/call"}}`(코드·메시지가 다르고 data 없음). 앞단: `200 {"error":{"code":-32602,"data":{"reason":"unsupported_method"},"message":"Request refused"},"id":1,"jsonrpc":"2.0"}\n` |
| A-2 modern 없는 메서드 404 `-32601` | 가능 | 앞단(rmcp 기본은 메시지만 다름) | rmcp 기본: `404 {"jsonrpc":"2.0","id":9,"error":{"code":-32601,"message":"resources/list"}}`(message가 메서드 이름). 상태 매핑 위치: `tower.rs:789-805`. 앞단: `404 {"error":{"code":-32601,"message":"Method not found"},"id":9,"jsonrpc":"2.0"}\n`. modern `initialize`도 앞단에서 404로 막는다(rmcp는 `initialize`를 언제나 legacy로 보고 200 `protocolVersion:"2025-11-25"`로 답한다, `tower.rs:550-561`) |
| A-3 헤더 불일치 400 `-32020 "Header mismatch"` | 가능 | 앞단 | rmcp 기본은 코드·상태는 같고 message가 설명문이다: `Mcp-Method header \`tools/call\` does not match body method \`tools/list\``, `missing required Mcp-Method header`(`tower.rs:990-1059`, `671-723`). 앞단에서 Go처럼 Mcp-Method 필수, named 메서드는 Mcp-Name 필수로 검사해 `{"error":{"code":-32020,"message":"Header mismatch"},...}`를 낸다 |
| A-4 지원 외 버전 400 `-32022` + data | 가능 | 앞단 | 헤더로 온 `1900-01-01`에 대해 rmcp 기본은 **text/plain** `400 Bad Request: Unsupported MCP-Protocol-Version: 1900-01-01`을 낸다(`tower.rs:434-466`). `_meta`로 온 버전은 rmcp도 `-32022` + `{"requested","supported"}`를 낸다(`model.rs:692`). 앞단: `400 {"error":{"code":-32022,"data":{"requested":"1900-01-01","supported":["2026-07-28","2025-11-25","2025-06-18","2025-03-26"]},"message":"Unsupported protocol version"},"id":9,"jsonrpc":"2.0"}\n` |
| A-4b `2024-11-05` 막기 | 가능 | 앞단 | rmcp 기본은 헤더 `2024-11-05`를 **받는다**: `200 {"result":{"tools":[]}}`. 헤더 검사는 `supported_protocol_versions()`가 아니라 `ProtocolVersion::KNOWN_VERSIONS`를 본다(`tower.rs:450`). 앞단에서 같은 `-32022` 400을 낸다. initialize params의 `2024-11-05`는 rmcp가 `protocolVersion:"2025-11-25"`로 답한다(Go와 같음) |
| A-5 clientCapabilities 없음 400 `-32602` | 가능 | 앞단 | rmcp 기본은 400 `-32602 "request _meta is missing or has malformed required fields: io.modelcontextprotocol/clientCapabilities"`(메시지가 다름). 앞단: `400 {"error":{"code":-32602,"message":"Missing io.modelcontextprotocol/clientCapabilities"},"id":9,"jsonrpc":"2.0"}\n` |
| A-7 본문 32768 초과 422, 형식 오류 400 | 가능 | 앞단 | rmcp 기본은 초과 시 `413 Payload Too Large: request body exceeds 32768 bytes`(text), 파싱 실패 시 `400 -32700`, `jsonrpc:"1.0"`에 `400 -32600`, 알 수 없는 최상위 필드는 **통과**(`200 {"result":{}}`). 앞단에서 `axum::body::to_bytes(body, 32768)`를 쓰면 `422 {"error":"invalid_json"}\n`, 나머지 셋은 `400 {"error":"invalid_request"}\n` |
| A-8 GET/DELETE 405, 알림 202 | 가능 | rmcp 기본 / 앞단 | stateless rmcp도 GET·DELETE에 405, `notifications/initialized`에 202 빈 본문을 낸다. 앞단도 같다 |
| A-0 Accept 요구 | 다름 → 앞단에서 흡수 | 앞단 | rmcp는 `json_response=true`여도 Accept에 json과 SSE가 **둘 다** 없으면 `406 Not Acceptable: Client must accept both application/json and text/event-stream`(`tower.rs:2134-2146`). Go는 요구하지 않으므로 앞단이 rmcp로 넘기기 전에 Accept 헤더를 덮어쓴다 |
| A-0b modern `ping` | 다름 → 앞단에서 흡수 | 앞단 | rmcp는 2026-07-28 lifecycle에서 ping을 `404 -32601 "ping"`으로 거절한다(`handler/server.rs:143`). Go는 modern ping에 답한다. 앞단이 직접 답해야 한다(스파이크에서는 구현하지 않음) |
| A-0c Host 검사 | 설정 필요 | rmcp 설정 | 기본 `allowed_hosts`는 loopback뿐이라 공개 호스트는 403이 난다. `with_allowed_hosts([...])` 또는 `disable_allowed_hosts()`(Cloudflare 뒤라면 앞쪽에서 Host를 고정) |
| B `events/*` 사용자 정의 메서드 | 가능 | rmcp 기본 | `on_custom_request`가 네 메서드를 받는다. 임의 JSON 결과(`CustomResult::new(Value)`)와 임의 오류(`ErrorData::new(ErrorCode(-32015), msg, Some(json!({"reason":..})))`)를 모두 돌려줄 수 있다. modern에서 -32015·-32027·-32602(data.reason) 모두 HTTP 200으로 나오며 Go 블랙박스 테스트의 200과 같다. 다만 rmcp는 CustomResult에 `resultType`·`_meta`·`ttlMs`를 붙이지 않으므로(`model.rs:5268-5290`의 대상 아님) 앞단이 붙인다 |
| C legacy + modern 동시 수용 | 가능 | rmcp 기본(+앞단) | `legacy_session_mode=false`에서 initialize 없이 legacy 헤더만 보낸 요청(`MCP-Protocol-Version: 2025-11-25`의 ping → `200 {"result":{}}`)과 initialize 단독, `_meta` modern 요청을 모두 같은 경로에서 받는다. `2024-11-05` 차단은 A-4b처럼 앞단에서만 된다 |
| D 단일 `application/json` 응답 | 가능 | rmcp 설정 | `json_response=true`이면 terminal 응답이 `Content-Type: application/json` 한 번으로 나온다. 예외: 핸들러가 최종 응답 전에 notification·request를 내보내면 SSE로 바뀐다(`tower.rs:2485`, `1723`). events 핸들러가 progress를 보내지 않으면 문제없다 |
| E-1 원 요청 헤더 읽기 | 가능 | rmcp 기본 | `cx.extensions.get::<http::request::Parts>()`로 `authorization`·`cf-connecting-ip`를 읽었다: `"auth":"Bearer tok","cfip":"203.0.113.7"` |
| E-2 Go의 401 + `WWW-Authenticate` 그대로 전달 | 핸들러: 불가 / 앞단: 가능 | 앞단 | 핸들러는 `ErrorData`(JSON-RPC 오류)만 돌려줄 수 있어 HTTP 상태와 헤더를 정하지 못한다. 앞단에서는 `401 | www-authenticate: Bearer resource_metadata="..."` + 본문을 그대로 냈다 |
| F 바이트 단위 동일성 | 가능(조건부) | 앞단 재인코딩 | rmcp 직렬화는 **구조체 필드 순서**(`jsonrpc,id,error`, `code,message,data`, 결과는 `resultType,...`)이고 끝에 `\n`이 없다. 앞단에서 `serde_json::Value`(BTreeMap이라 키가 정렬됨) + `\n`으로 다시 쓰면 키 순서가 Go와 같아진다. Go의 `json.Encoder`는 기본으로 `< > &`와 U+2028/2029를 `\u003c` 꼴로 이스케이프하는데 serde_json은 하지 않으므로 사용자 정의 `Formatter::write_string_fragment`가 필요하다. 이 Formatter의 출력이 go1.27.1 `json.NewEncoder(os.Stdout).Encode(...)` 출력과 바이트 단위로 같음을 확인했다: `{"a":{"b":[2,1],"y":"\u003cb\u003e\u0026\u2028"},"m":"한\n\"t\"","z":1}\n` |

## 바이트 동일성 주의점 (F)
- 이 방식은 Go가 **map**을 인코딩할 때만 같다. Go가 **struct**를 쓰는 곳(예: `remote_events.go`의 구조체)은 필드 선언 순서로 나오므로 Value로 정렬하면 달라진다. Go 내부 API가 만든 결과를 그대로 전달하려면 `serde_json::value::RawValue`로 감싸 다시 인코딩하지 않고 그 바이트를 그대로 넣어야 한다.
- 키 정렬은 serde_json `preserve_order` feature가 꺼져 있을 때만 된다. 지금 의존성 트리에서는 아무도 켜지 않는다(`cargo tree -e features -i serde_json`). 의존성 하나가 켜기만 해도 모든 정렬이 깨지므로 1번 과제에 골든 바이트 테스트를 둔다.
- `id`: Go는 `json.RawMessage`를 압축만 하고 그대로 쓴다. Value를 거치면 `1e3` 같은 숫자 표기가 달라질 수 있다(`arbitrary_precision` 또는 RawValue로 피함). 스파이크에서는 정수 id만 확인했다.

## 사용한 rmcp 3.12.0 API와 설정
- Cargo: `rmcp = { version = "=3.12.0", default-features = false, features = ["server", "transport-streamable-http-server"] }`. 별도 axum 연동 feature는 없다. `StreamableHttpService`가 tower `Service`이므로 `Router::route_service`로 붙이거나 `svc.handle(request).await`(pub async)로 직접 부른다. 스파이크의 추가 의존성: `axum = "0.8"`, `tokio`, `serde`, `serde_json`, `http`, `http-body-util`.
- 서비스: `StreamableHttpService::new(|| Ok(handler), Arc::new(NeverSessionManager::default()), config)` (`rmcp::transport::streamable_http_server::{StreamableHttpService, StreamableHttpServerConfig, session::never::NeverSessionManager}`).
- `StreamableHttpServerConfig` 필드(`tower.rs:219-327`): `sse_keep_alive`, `sse_retry`, `legacy_session_mode`(기본 **true**), `json_response`(기본 false), `cancellation_token`, `allowed_hosts`(기본 loopback), `allowed_origins`, `session_store`, `max_request_body_bytes`, `stateless_protocol_metadata_required`(기본 false).
- 스파이크 설정: `.with_legacy_session_mode(false).with_json_response(true).with_sse_keep_alive(None).with_sse_retry(None).with_max_request_body_bytes(32768).disable_allowed_hosts()`.
- `ServerHandler`: `get_info() -> ServerConfig`(`ServerInfo`는 deprecated alias), `supported_protocol_versions() -> Cow<[ProtocolVersion]>`(`ProtocolVersion::V_2026_07_28` 등 상수), `on_custom_request(CustomRequest, RequestContext<RoleServer>) -> Result<CustomResult, ErrorData>`, `RequestContext.extensions`에 `http::request::Parts`가 들어 있다.
- `stateless_protocol_metadata_required`는 켜지 않았다. 켜면 legacy 요청을 rmcp가 거절하므로 Go의 legacy 수용과 맞지 않는다.

## rmcp가 기본으로 다르게 내는 것 (앞단이 흡수할 목록)
406(Accept 요구), 413(본문 초과), text/plain 400(헤더 버전 오류), `-32601`·`-32020`·`-32602` 오류의 message 문구, legacy 미지원 메서드에 `-32601`(Go는 `-32602` + reason), 알 수 없는 최상위 필드 통과, 헤더 `2024-11-05` 수용, modern ping 404, modern `initialize`에 200, 결과의 `ttlMs:0,cacheScope:"private"` 기본값과 `_meta.serverInfo` 없음, discover의 `supportedVersions`가 지원 버전 4개 전부(Go는 `2026-07-28`만, `instructions`·`events` 능력 포함), 키 순서와 끝 `\n`.

## 판단 메모
앞단이 Go 오류 모양을 거의 다 직접 만들기 때문에 rmcp transport가 실제로 덜어 주는 일은 적다(디스패치, initialize 협상, `Parts` 주입 정도). 같은 앞단에서 rmcp `model` 타입만 쓰고 transport는 쓰지 않는 선택지도 1번 과제 설계에서 비교할 만하다. 이번 스파이크에서는 측정하지 않았다.

## 확인 못 한 것
- discover 결과를 handler의 `discover()` override로 Go와 똑같이 만들 수 있는지(`events` 능력, `extensions` 키를 rmcp `ServerCapabilities`가 담을 수 있는지). 스파이크에서는 앞단이 결과를 덧붙이는 방식만 확인했다.
- `tools/call` 실제 경로(`Mcp-Param-*` 검증, `#[tool_handler]`), 진행 알림 때문에 SSE로 바뀌는 경우.
- Go의 legacy 허용 메서드 목록과 modern 허용 목록을 정확히 옮기는 일(스파이크의 목록은 예시다. Go 통합 테스트에는 legacy `events/list` 200 사례가 있다).
- 부하·지연, 본문을 두 번 파싱(앞단 Value + rmcp)하는 비용.
- Go relay와 나란히 띄운 응답 diff. 비교는 과제 설명에 적힌 Go 응답 원문과 `remote_era.go` 읽기로 했다.

## 스파이크 코드 위치 (커밋하지 않음)
- 크레이트: `D:/workspace/KnowsLink/.devtools/sar-mcp-rust-api-001/spike/` (`src/main.rs`: 핸들러, Go 모양 앞단 `/mcp`, rmcp 원형 `/raw`, Formatter 테스트)
- target: `D:/workspace/KnowsLink/.devtools/sar-mcp-rust-api-001/target/`
- 요청 도구: `D:/workspace/KnowsLink/.devtools/sar-mcp-rust-api-001/req.sh`, 본문 초과 fixture `big.json`, Go 바이트 대조 `gocheck/main.go`
- 재현: `cargo build` 후 `target/debug/spike.exe`(127.0.0.1:18731), `./req.sh /mcp '<json>' -H 'authorization: Bearer t' ...`, `cargo test`

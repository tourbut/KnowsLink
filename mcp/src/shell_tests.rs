//! Shell unit tests: Go byte shapes, path safety, and what reaches the internal API.

use super::*;

fn raw(s: &str) -> Box<RawValue> {
    RawValue::from_string(s.into()).unwrap()
}

async fn text(r: Response<Body>) -> (u16, String) {
    let s = r.status().as_u16();
    (s, String::from_utf8(axum::body::to_bytes(r.into_body(), usize::MAX).await.unwrap().to_vec()).unwrap())
}

fn headers(pairs: &[(&'static str, &str)]) -> HeaderMap {
    pairs.iter().map(|(k, v)| (HeaderName::from_static(k), HeaderValue::from_str(v).unwrap())).collect()
}

#[tokio::test]
async fn era_refusals_match_go_bytes() {
    let modern = raw(r#"{"name":"knowslink_status","_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}"#);
    let id = raw("9");
    let ok = headers(&[("mcp-protocol-version", "2026-07-28"), ("mcp-method", "tools/call"), ("mcp-name", "=?base64?a25vd3NsaW5rX3N0YXR1cw==?=")]);
    assert_eq!(era(&ok, "tools/call", Some(&id), Some(&modern)).unwrap(), (true, false));
    let mismatch = headers(&[("mcp-method", "tools/call"), ("mcp-name", "knowslink_send")]);
    let (s, b) = text(era(&mismatch, "tools/call", Some(&id), Some(&modern)).unwrap_err()).await;
    assert_eq!((s, b.as_str()), (400, "{\"error\":{\"code\":-32020,\"message\":\"Header mismatch\"},\"id\":9,\"jsonrpc\":\"2.0\"}\n"));
    let (s, b) = text(era(&headers(&[("mcp-protocol-version", "2024-11-05")]), "tools/list", None, None).unwrap_err()).await;
    assert_eq!((s, b.as_str()), (400, "{\"error\":{\"code\":-32022,\"data\":{\"requested\":\"2024-11-05\",\"supported\":[\"2026-07-28\",\"2025-11-25\",\"2025-06-18\",\"2025-03-26\"]},\"message\":\"Unsupported protocol version\"},\"id\":null,\"jsonrpc\":\"2.0\"}\n"));
    let no_caps = raw(r#"{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}"#);
    let (s, b) = text(era(&headers(&[("mcp-method", "tools/list")]), "tools/list", Some(&id), Some(&no_caps)).unwrap_err()).await;
    assert_eq!((s, b.as_str()), (400, "{\"error\":{\"code\":-32602,\"message\":\"Missing io.modelcontextprotocol/clientCapabilities\"},\"id\":9,\"jsonrpc\":\"2.0\"}\n"));
    // A header alone keeps the legacy era; Mcp-Name is not compared for an unnamed method.
    assert_eq!(era(&headers(&[("mcp-protocol-version", "2025-06-18"), ("mcp-name", "x")]), "tools/list", Some(&id), None).unwrap(), (false, false));
}

#[tokio::test]
async fn skills_declaration_and_read_header() {
    let meta = |caps: &str| format!(r#""_meta":{{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{caps}}}"#);
    let declared = meta(r#"{"extensions":{"io.modelcontextprotocol/skills":{}}}"#);
    let read = raw(&format!(r#"{{"uri":"skill://knowslink/SKILL.md",{declared}}}"#));
    let h = |name: &str| headers(&[("mcp-method", "resources/read"), ("mcp-name", name)]);
    assert_eq!(era(&h("skill://knowslink/SKILL.md"), "resources/read", None, Some(&read)).unwrap(), (true, true));
    // Declared: Mcp-Name is required and must equal params.uri.
    for bad in [h("skill://other/SKILL.md"), headers(&[("mcp-method", "resources/read")])] {
        let (s, b) = text(era(&bad, "resources/read", None, Some(&read)).unwrap_err()).await;
        assert_eq!((s, b.contains("-32020")), (400, true), "{b}");
    }
    // Undeclared (or not an object, or legacy): Go's checks only, so an unserved resources/read is not compared.
    for caps in ["{}", r#"{"extensions":{"io.modelcontextprotocol/skills":true}}"#] {
        let p = raw(&format!(r#"{{"uri":"skill://knowslink/SKILL.md",{}}}"#, meta(caps)));
        assert_eq!(era(&h("other"), "resources/read", None, Some(&p)).unwrap(), (true, false), "{caps}");
    }
}

#[test]
fn skill_calls_are_strict() {
    let call = |m: &str, p: &str| match skill_call(m, Some(&raw(p))) {
        Outcome::Result(r) => json::encode(&r),
        Outcome::Error(e) => e.get().as_bytes().to_vec(),
    };
    let s = |b: Vec<u8>| String::from_utf8(b).unwrap();
    let list = s(call("skills/list", r#"{"_meta":{},"cursor":null}"#));
    assert!(list.starts_with(r#"{"skills":[{"frontmatter":{"description":"#) && list.contains(r#""uri":"skill://knowslink/SKILL.md""#), "{list}");
    assert!(s(call("resources/read", r#"{"uri":"skill://knowslink/SKILL.md"}"#)).contains(r#""mimeType":"text/markdown","text":"---\nname: knowslink"#));
    assert_eq!(s(call("resources/list", "{}")), "{\"resources\":[]}\n");
    assert_eq!(s(call("resources/templates/list", "{}")), "{\"resourceTemplates\":[]}\n");
    // Unknown skill or resource: -32602 with the URI, as the base resources/read answers.
    for m in ["skills/get", "resources/read"] {
        assert_eq!(s(call(m, r#"{"uri":"skill://knowslink/x.md"}"#)), r#"{"code":-32602,"data":{"uri":"skill://knowslink/x.md"},"message":"Resource not found"}"#);
    }
    let refused = r#"{"code":-32602,"data":{"reason":"invalid_schema"},"message":"Request refused"}"#;
    for (m, p) in [
        ("skills/list", r#"{"cursor":"c1"}"#),          // this server never issues a cursor
        ("skills/list", r#"{"uri":"skill://knowslink/SKILL.md"}"#),
        ("skills/get", "{}"),                          // uri required
        ("skills/get", r#"{"uri":5}"#),
        ("resources/read", r#"{"uri":"skill://knowslink/SKILL.md","name":"x"}"#),
        ("skills/get", "[]"),
    ] {
        assert_eq!(s(call(m, p)), refused, "{m} {p}");
    }
    assert!(matches!(skill_call("skills/list", None), Outcome::Error(_)));
}

#[tokio::test]
async fn modern_result_decoration_keeps_relay_bytes() {
    // A relay result with a struct member (field order, not sorted) passes through unchanged.
    let mut r: Object = serde_json::from_str(r#"{"events":[{"z":1,"a":2}],"cursor":"cur_x"}"#).unwrap();
    modern_result("events/poll", &mut r);
    let (_, b) = text(envelope(StatusCode::OK, Some(&raw(" \"<id>\" ")), Outcome::Result(r))).await;
    assert_eq!(b, "{\"id\":\"\\u003cid\\u003e\",\"jsonrpc\":\"2.0\",\"result\":{\"_meta\":{\"io.modelcontextprotocol/serverInfo\":{\"name\":\"knowslink\",\"version\":\"1.0.0\"}},\"cursor\":\"cur_x\",\"events\":[{\"z\":1,\"a\":2}],\"resultType\":\"complete\"}}\n");
    let mut r = Object::new();
    modern_result("tools/list", &mut r);
    assert!(r.contains_key("ttlMs") && r.contains_key("cacheScope"));
    let (_, b) = text(envelope(StatusCode::OK, Some(&raw("3")), refused("unsupported_method"))).await;
    assert_eq!(b, "{\"error\":{\"code\":-32602,\"data\":{\"reason\":\"unsupported_method\"},\"message\":\"Request refused\"},\"id\":3,\"jsonrpc\":\"2.0\"}\n");
}

#[test]
fn tool_paths_stay_one_segment() {
    let p = |s: &str| tool_path(Some(&raw(s)));
    assert_eq!(p(r#"{"name":"knowslink_status"}"#), "/internal/mcp/tools/knowslink_status");
    for bad in [r#"{"name":"../auth"}"#, r#"{"name":".."}"#, r#"{"name":""}"#, r#"{"name":5}"#, r#"{"name":"a b"}"#, "[]"] {
        assert_eq!(p(bad), "/internal/mcp/tools/-", "{bad}");
    }
}

/// A fake internal listener: echoes the forwarded headers, challenges /auth unless the token is "live", refuses a wrong
/// secret like the relay.
async fn fake_relay() -> String {
    use axum::extract::Request as Req;
    let app = axum::Router::new().fallback(|r: Req| async move {
        if r.uri().path() == "/internal/mcp/events/stream" {
            // Admitted: the relay's own SSE frames; a body naming "refuse" is a JSON-RPC refusal instead.
            let body = String::from_utf8(axum::body::to_bytes(r.into_body(), usize::MAX).await.unwrap().to_vec()).unwrap();
            if body.contains("refuse") {
                return Response::new(Body::from("{\"error\":{\"code\":-32602,\"data\":{\"reason\":\"invalid_schema\"},\"message\":\"Request refused\"}}
"));
            }
            let mut res = Response::new(Body::from(format!("data: {body}

")));
            res.headers_mut().insert(header::CONTENT_TYPE, HeaderValue::from_static("text/event-stream"));
            return res;
        }
        let h = r.headers();
        let seen = json!({
            "auth": h.get("authorization").map(|v| v.to_str().unwrap()),
            "ip": h.get(CLIENT_IP).map(|v| v.to_str().unwrap()),
            "path": r.uri().path(),
        });
        let mut res = Response::new(Body::empty());
        if h.get(SECRET_HEADER).map(HeaderValue::as_bytes) != Some(&[b's'; 32][..]) {
            *res.status_mut() = StatusCode::FORBIDDEN;
        } else if r.uri().path() == "/internal/mcp/auth" && seen["auth"] == "Bearer live" {
            *res.body_mut() = Body::from("{\"result\":{}}\n");
        } else if r.uri().path() == "/internal/mcp/auth" {
            *res.status_mut() = StatusCode::UNAUTHORIZED;
            res.headers_mut().insert(header::WWW_AUTHENTICATE, HeaderValue::from_static("Bearer error=\"invalid_token\""));
            *res.body_mut() = Body::from("{\"error\":\"invalid_token\"}\n");
        } else {
            *res.body_mut() = Body::from(json::encode(&json!({"result": seen})));
        }
        res
    });
    let l = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
    let url = format!("http://{}", l.local_addr().unwrap());
    tokio::spawn(async move { axum::serve(l, app).await.unwrap() });
    url
}

fn shell(internal: String, secret: &[u8]) -> Shell {
    let client = Client::builder(hyper_util::rt::TokioExecutor::new()).build_http();
    Shell { client, internal, secret: HeaderValue::from_bytes(secret).unwrap(), file_limit: 4096, large: Semaphore::new(1) }
}

fn post(body: &str, h: &[(&'static str, &str)]) -> Request<Body> {
    let mut r = Request::post("/mcp").body(Body::from(body.to_string())).unwrap();
    r.headers_mut().extend(headers(h));
    r
}

#[tokio::test]
async fn forwards_token_and_client_address_and_relays_refusals() {
    let s = shell(fake_relay().await, &[b's'; 32]);
    let peer: IpAddr = "10.0.0.7".parse().unwrap();
    let call = r#"{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"knowslink_status","arguments":{}}}"#;
    let (st, b) = text(s.mcp(post(call, &[("authorization", "Bearer tok"), (CLIENT_IP, "203.0.113.9")]), peer).await).await;
    assert_eq!((st, b.as_str()), (200, "{\"id\":1,\"jsonrpc\":\"2.0\",\"result\":{\"auth\":\"Bearer tok\",\"ip\":\"203.0.113.9\",\"path\":\"/internal/mcp/tools/knowslink_status\"}}\n"));
    // Without CF-Connecting-IP the peer address is sent, never nothing (review F-01).
    let (_, b) = text(s.mcp(post(call, &[]), peer).await).await;
    assert!(b.contains("\"auth\":null,\"ip\":\"10.0.0.7\""), "{b}");
    // The relay's 401 challenge reaches the client unchanged.
    let r = s.mcp(post(r#"{"jsonrpc":"2.0","id":2,"method":"ping"}"#, &[]), peer).await;
    assert_eq!(r.headers()[header::WWW_AUTHENTICATE], "Bearer error=\"invalid_token\"");
    assert_eq!(text(r).await, (401, "{\"error\":\"invalid_token\"}\n".to_string()));
    // A secret the relay refuses is this deployment's fault: 503, not the relay's 403.
    let wrong = shell(s.internal.clone(), &[b'x'; 32]);
    assert_eq!(text(wrong.mcp(post(call, &[]), peer).await).await, (503, "{\"error\":\"unavailable\"}\n".to_string()));
    // Too long a body is refused before any internal call.
    let long = format!("{{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"ping\",\"params\":{{\"p\":\"{}\"}}}}", "x".repeat(BODY_LIMIT));
    assert_eq!(text(s.mcp(post(&long, &[]), peer).await).await, (422, "{\"error\":\"invalid_json\"}\n".to_string()));
}

#[tokio::test]
async fn only_a_file_passes_the_body_limit() {
    let s = shell(fake_relay().await, &[b's'; 32]);
    let peer: IpAddr = "10.0.0.7".parse().unwrap();
    let call = |name: &str, n: usize| format!(r#"{{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{{"name":"{name}","arguments":{{"x":"{}"}}}}}}"#, "x".repeat(n));
    let send = async |body: String| text(s.mcp(post(&body, &[("authorization", "Bearer live"), ("content-length", &body.len().to_string())]), peer).await).await.0;
    assert_eq!(send(call("knowslink_file_send", BODY_LIMIT)).await, 200);
    assert_eq!(send(call("knowslink_send", BODY_LIMIT)).await, 422);
    assert_eq!(send(call("knowslink_file_send", BODY_LIMIT + s.file_limit)).await, 422);
    let busy = s.large.try_acquire().unwrap();
    assert_eq!(send(call("knowslink_file_send", BODY_LIMIT)).await, 503);
    std::mem::forget(busy);
}

#[tokio::test]
async fn an_unauthorized_large_body_takes_no_permit() {
    let s = std::sync::Arc::new(shell(fake_relay().await, &[b's'; 32]));
    let peer: IpAddr = "10.0.0.7".parse().unwrap();
    let body = format!(r#"{{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{{"name":"knowslink_file_send","arguments":{{"x":"{}"}}}}}}"#, "x".repeat(BODY_LIMIT));
    let large = || post(&body, &[("content-length", &body.len().to_string())]);
    // With every permit taken the caller still gets the relay's challenge, not 503.
    let busy = s.large.try_acquire().unwrap();
    let r = s.mcp(large(), peer).await;
    assert_eq!(r.status(), 401);
    assert_eq!(r.headers()[header::WWW_AUTHENTICATE], "Bearer error=\"invalid_token\"");
    drop(busy);
    // The body is read off the connection before the answer, with the permit still free.
    let (tx, rx) = std::sync::mpsc::channel();
    let seen = s.clone();
    let watched = large().map(|b| {
        Body::new(b.map_frame(move |f| {
            tx.send(seen.large.available_permits()).unwrap();
            f
        }))
    });
    assert_eq!(s.mcp(watched, peer).await.status(), 401);
    assert_eq!(rx.try_iter().collect::<Vec<_>>(), [1]);
}

#[test]
fn envelope_is_go_strict() {
    let e = json::strict::<Envelope>(br#"{"jsonrpc":"2.0","id":null,"method":"ping"}"#).unwrap();
    assert_eq!(e.id.0.unwrap().get(), "null");
    assert!(json::strict::<Envelope>(br#"{"jsonrpc":"2.0","id":1,"method":"ping","extra":1}"#).is_none());
    assert!(json::strict::<Envelope>(br#"{"jsonrpc":"2.0","id":1,"method":"ping","params":{"a":1,"a":2}}"#).is_none());
}

#[tokio::test]
async fn events_stream_passes_through_only_for_declaring_clients() {
    let s = shell(fake_relay().await, &[b's'; 32]);
    let peer: IpAddr = "10.0.0.7".parse().unwrap();
    let call = |name: &str, caps: &str| {
        let body = format!(
            r#"{{"jsonrpc":"2.0","id":"s1","method":"events/stream","params":{{"name":"{name}","cursor":null,"_meta":{{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{caps}}}}}}}"#
        );
        post(&body, &[("mcp-protocol-version", "2026-07-28"), ("mcp-method", "events/stream")])
    };
    let beta = r#"{"extensions":{"io.modelcontextprotocol/events":{}}}"#;
    let r = s.mcp(call("knowslink.text.arrived", beta), peer).await;
    assert_eq!((r.headers()[header::CONTENT_TYPE].as_bytes(), r.headers()[header::CACHE_CONTROL].as_bytes()), (&b"text/event-stream"[..], &b"no-store"[..]));
    let (st, b) = text(r).await;
    // The relay gets the request id beside params, and its frames reach the client unchanged.
    assert!(st == 200 && b.starts_with(r#"data: {"id":"s1","params":{"name":"knowslink.text.arrived","#), "{st} {b}");
    // A refusal is an ordinary JSON-RPC error with the stream's id.
    let (st, b) = text(s.mcp(call("refuse", beta), peer).await).await;
    assert_eq!((st, b.as_str()), (200, "{\"error\":{\"code\":-32602,\"data\":{\"reason\":\"invalid_schema\"},\"message\":\"Request refused\"},\"id\":\"s1\",\"jsonrpc\":\"2.0\"}
"));
    // Undeclared: today's answer, never the stream (the fake relay's /auth challenge comes first, as the relay's would).
    let (st, b) = text(s.mcp(call("knowslink.text.arrived", "{}"), peer).await).await;
    assert_eq!((st, b.as_str()), (401, "{\"error\":\"invalid_token\"}
"));
}

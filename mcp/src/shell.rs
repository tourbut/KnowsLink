//! POST /mcp: the Go relay's /mcp answers byte for byte, with every token check, tool run and Events operation done by
//! the relay's internal API (SAR-MCP-RUST-001 structure 1-11). This side never reads or caches the Bearer token.

use crate::catalog;
use crate::json::{self, Object, Raw};
use axum::body::{Body, Bytes};
use axum::http::{HeaderMap, HeaderName, HeaderValue, Request, Response, StatusCode, header};
use base64::Engine;
use base64::engine::{GeneralPurpose, GeneralPurposeConfig};
use http_body_util::{BodyExt, Full, Limited};
use hyper_util::client::legacy::{Client, connect::HttpConnector};
use rmcp::model::ErrorCode;
use serde::Deserialize;
use serde_json::value::RawValue;
use serde_json::{Value, json};
use std::net::IpAddr;
use std::time::Duration;

/// Go rawEnvelopeLimit: the largest /mcp body (a 4096-byte text JSON-escaped as \uXXXX still fits).
pub const BODY_LIMIT: usize = 32768;
/// The relay gives each request 10 seconds; an internal answer is never larger than this.
pub const DEADLINE: Duration = Duration::from_secs(10);
const ANSWER_LIMIT: usize = 4 << 20;

pub const SECRET_HEADER: &str = "x-knowslink-internal-secret";
const CLIENT_IP: &str = "cf-connecting-ip";

const MODERN_METHODS: [&str; 8] = ["server/discover", "ping", "tools/list", "tools/call", "events/list", "events/poll", "events/subscribe", "events/unsubscribe"];
/// Methods whose params.name the Mcp-Name header mirrors.
const NAMED_METHODS: [&str; 5] = ["tools/call", "prompts/get", "events/poll", "events/subscribe", "events/unsubscribe"];
const CAPABILITIES: &str = "io.modelcontextprotocol/clientCapabilities";
const VERSION: &str = "io.modelcontextprotocol/protocolVersion";
/// Discovery and tool lists are the same for every installation; a deploy can change them, so caches stay short.
const CACHE_TTL_MS: u64 = 300000;

pub struct Shell {
    pub client: Client<HttpConnector, Full<Bytes>>,
    /// Base URL of the relay's internal listener, e.g. http://relay-internal:8081.
    pub internal: String,
    pub secret: HeaderValue,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Envelope<'a> {
    #[serde(default)]
    jsonrpc: Option<String>,
    #[serde(default, borrow)]
    id: Raw<'a>,
    #[serde(default)]
    method: Option<String>,
    #[serde(default, borrow)]
    params: Raw<'a>,
}

/// A JSON-RPC answer before it is wrapped: a result object, or the error object as the relay encoded it.
enum Outcome {
    Result(Object),
    Error(Box<RawValue>),
}

/// The answer as the relay's boundedHTTP + writeJSON send it.
fn answer(status: StatusCode, body: Vec<u8>) -> Response<Body> {
    let mut r = Response::new(Body::from(body));
    *r.status_mut() = status;
    let h = r.headers_mut();
    h.insert(header::CONTENT_TYPE, HeaderValue::from_static("application/json"));
    secure(h);
    r
}

pub fn secure(h: &mut HeaderMap) {
    h.insert(header::CACHE_CONTROL, HeaderValue::from_static("no-store"));
    h.insert(header::CONTENT_SECURITY_POLICY, HeaderValue::from_static("default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"));
    h.insert(header::REFERRER_POLICY, HeaderValue::from_static("no-referrer"));
    h.insert(header::X_CONTENT_TYPE_OPTIONS, HeaderValue::from_static("nosniff"));
}

fn plain(status: StatusCode, error: &str) -> Response<Body> {
    answer(status, json::encode(&json!({"error": error})))
}

fn invalid_request() -> Response<Body> {
    plain(StatusCode::BAD_REQUEST, "invalid_request")
}

fn invalid_json() -> Response<Body> {
    plain(StatusCode::UNPROCESSABLE_ENTITY, "invalid_json")
}

fn unavailable() -> Response<Body> {
    plain(StatusCode::SERVICE_UNAVAILABLE, "unavailable")
}

fn envelope(status: StatusCode, id: Option<&RawValue>, outcome: Outcome) -> Response<Body> {
    let mut o = Object::new();
    o.insert("jsonrpc".into(), json::raw("2.0"));
    o.insert("id".into(), id.map_or_else(|| json::raw(&Value::Null), json::compact));
    match outcome {
        Outcome::Result(r) => o.insert("result".into(), json::raw(&r)),
        Outcome::Error(e) => o.insert("error".into(), e),
    };
    answer(status, json::encode(&o))
}

fn rpc_error(status: StatusCode, id: Option<&RawValue>, code: ErrorCode, message: &str, data: Option<Value>) -> Response<Body> {
    let mut e = json!({"code": code.0, "message": message});
    if let Some(d) = data {
        e["data"] = d;
    }
    envelope(status, id, Outcome::Error(json::raw(&e)))
}

/// A refusal the relay would send as -32602 "Request refused" with data.reason.
fn refused(reason: &str) -> Outcome {
    Outcome::Error(json::raw(&json!({"code": ErrorCode::INVALID_PARAMS.0, "message": "Request refused", "data": {"reason": reason}})))
}

fn result(v: &Value) -> Outcome {
    Outcome::Result(serde_json::from_str(json::raw(v).get()).expect("an object"))
}

/// The 2026-07-28 Base64 sentinel form (=?base64?...?=) of an Mcp-Name header value; anything else is literal.
fn header_name(v: &[u8]) -> Vec<u8> {
    const GO_STD: GeneralPurpose = GeneralPurpose::new(&base64::alphabet::STANDARD, GeneralPurposeConfig::new().with_decode_allow_trailing_bits(true));
    v.strip_prefix(b"=?base64?")
        .and_then(|s| s.strip_suffix(b"?="))
        .and_then(|s| GO_STD.decode(s).ok())
        .unwrap_or_else(|| v.to_vec())
}

/// Go remoteEra: header and body metadata checks before any token check; Ok(true) is a modern (per-request _meta) call.
fn era(h: &HeaderMap, method: &str, id: Option<&RawValue>, params: Option<&RawValue>) -> Result<bool, Response<Body>> {
    // Like Go's lenient json.Unmarshal into a struct: a member of the wrong type reads as absent.
    let p: Value = params.and_then(|r| serde_json::from_str(r.get()).ok()).unwrap_or(Value::Null);
    let name = p.get("name").and_then(Value::as_str).unwrap_or("");
    let meta = p.get("_meta").and_then(Value::as_object);
    let body = meta.and_then(|m| m.get(VERSION)).and_then(Value::as_str).unwrap_or("");
    let get = |k: &str| h.get(k).map_or(&b""[..], HeaderValue::as_bytes);
    let (header, h_method, h_name) = (get("mcp-protocol-version"), get("mcp-method"), get("mcp-name"));
    let missing = !body.is_empty() && (h_method.is_empty() || (method == "tools/call" && h_name.is_empty()));
    if missing
        || (!header.is_empty() && !body.is_empty() && header != body.as_bytes())
        || (!h_method.is_empty() && h_method != method.as_bytes())
        || (!h_name.is_empty() && NAMED_METHODS.contains(&method) && header_name(h_name) != name.as_bytes())
    {
        return Err(rpc_error(StatusCode::BAD_REQUEST, id, ErrorCode::HEADER_MISMATCH, "Header mismatch", None));
    }
    let requested = if body.is_empty() { header } else { body.as_bytes() };
    // Per-request _meta is the modern era, so it must name the modern revision; a header alone keeps the legacy shape.
    if (!requested.is_empty() && !catalog::served(requested)) || (!body.is_empty() && body != catalog::MODERN.as_str()) {
        let data = json!({"supported": catalog::versions(), "requested": String::from_utf8_lossy(requested)});
        return Err(rpc_error(StatusCode::BAD_REQUEST, id, ErrorCode::UNSUPPORTED_PROTOCOL_VERSION, "Unsupported protocol version", Some(data)));
    }
    if !body.is_empty() && !meta.is_some_and(|m| m.contains_key(CAPABILITIES)) {
        return Err(rpc_error(StatusCode::BAD_REQUEST, id, ErrorCode::INVALID_PARAMS, "Missing io.modelcontextprotocol/clientCapabilities", None));
    }
    Ok(!body.is_empty())
}

/// What a modern success carries: its kind, the server, and on discovery and lists how long a client may cache it.
fn modern_result(method: &str, r: &mut Object) {
    r.insert("resultType".into(), json::raw("complete"));
    r.insert("_meta".into(), json::raw(&json!({"io.modelcontextprotocol/serverInfo": catalog::server_info()})));
    if method == "server/discover" || method.ends_with("/list") {
        r.insert("ttlMs".into(), json::raw(&CACHE_TTL_MS));
        r.insert("cacheScope".into(), json::raw("public"));
    }
}

/// The internal API path for params.name. A name that is not a plain path segment cannot match the path, so the relay
/// refuses it as invalid_schema (its own /mcp says unsupported_method for such a name; both are -32602 refusals).
fn tool_path(params: Option<&RawValue>) -> String {
    let p: Value = params.and_then(|r| serde_json::from_str(r.get()).ok()).unwrap_or(Value::Null);
    let name = p.get("name").and_then(Value::as_str).unwrap_or("");
    let plain = !name.is_empty() && name != "." && name != ".." && name.bytes().all(|b| b.is_ascii_alphanumeric() || b"-._".contains(&b));
    format!("/internal/mcp/tools/{}", if plain { name } else { "-" })
}

/// Initialize params as the relay's Strict struct reads them.
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
#[allow(dead_code)]
struct Initialize<'a> {
    #[serde(default, rename = "protocolVersion")]
    protocol: Option<String>,
    #[serde(default, borrow)]
    capabilities: Raw<'a>,
    #[serde(default, borrow, rename = "clientInfo")]
    client: Raw<'a>,
}

impl Shell {
    pub async fn mcp(&self, request: Request<Body>, peer: IpAddr) -> Response<Body> {
        let (parts, body) = request.into_parts();
        // Too long, or not arrived in time: the relay answers a failed body read as invalid_json.
        let body = match tokio::time::timeout(DEADLINE, axum::body::to_bytes(body, BODY_LIMIT)).await {
            Ok(Ok(b)) => b,
            _ => return invalid_json(),
        };
        let Some(env) = json::strict::<Envelope>(&body) else {
            return invalid_request();
        };
        let method = env.method.unwrap_or_default();
        if env.jsonrpc.as_deref() != Some("2.0") || method.len() > 128 {
            return invalid_request();
        }
        let (id, params) = (env.id.0, env.params.0);
        let modern = match era(&parts.headers, &method, id, params) {
            Ok(m) => m,
            Err(r) => return r,
        };
        // The relay checks the token before telling a notification or an absent method apart.
        let op = match method.as_str() {
            _ if id.is_none() => None,
            "tools/call" => Some(tool_path(params)),
            "events/list" | "events/poll" | "events/subscribe" | "events/unsubscribe" => Some(format!("/internal/mcp/{method}")),
            _ => None,
        };
        let outcome = match op {
            Some(path) => match self.internal(path, &parts.headers, peer, params).await {
                Ok(o) => o,
                Err(r) => return r,
            },
            None => {
                if let Err(r) = self.internal("/internal/mcp/auth".into(), &parts.headers, peer, None).await {
                    return r;
                }
                if id.is_none() {
                    return if method == "notifications/initialized" { answer(StatusCode::ACCEPTED, Vec::new()) } else { invalid_request() };
                }
                if modern && !MODERN_METHODS.contains(&method.as_str()) {
                    return rpc_error(StatusCode::NOT_FOUND, id, ErrorCode::METHOD_NOT_FOUND, "Method not found", None);
                }
                match method.as_str() {
                    "initialize" => match params.and_then(|p| json::strict::<Initialize>(p.get().as_bytes())) {
                        Some(i) => result(&catalog::initialize(&i.protocol.unwrap_or_default())),
                        None => refused("invalid_schema"),
                    },
                    "server/discover" => result(&catalog::discover()),
                    "ping" => result(&json!({})),
                    "tools/list" => result(&json!({"tools": catalog::tools()})),
                    _ => refused("unsupported_method"),
                }
            }
        };
        let outcome = match outcome {
            Outcome::Result(mut r) if modern => {
                modern_result(&method, &mut r);
                Outcome::Result(r)
            }
            o => o,
        };
        envelope(StatusCode::OK, id, outcome)
    }

    /// Calls the internal API with the caller's own Authorization and client address. A 200 is {result} or {error}; any
    /// other answer (401 challenge, 429, 503) goes back to the client as the relay sent it.
    async fn internal(&self, path: String, h: &HeaderMap, peer: IpAddr, params: Option<&RawValue>) -> Result<Outcome, Response<Body>> {
        let mut req = Request::post(format!("{}{path}", self.internal))
            .body(Full::new(Bytes::from(params.map_or(String::new(), |p| p.get().to_string()))))
            .expect("static request parts");
        let out = req.headers_mut();
        out.insert(header::CONTENT_TYPE, HeaderValue::from_static("application/json"));
        out.insert(HeaderName::from_static(SECRET_HEADER), self.secret.clone());
        if let Some(a) = h.get(header::AUTHORIZATION) {
            out.insert(header::AUTHORIZATION, a.clone());
        }
        // Always set: without it every anonymous caller would share the shell's own address bucket (review F-01).
        let ip = h.get(CLIENT_IP).cloned().unwrap_or_else(|| HeaderValue::from_str(&peer.to_string()).expect("an IP is a header value"));
        out.insert(HeaderName::from_static(CLIENT_IP), ip);
        let res = match tokio::time::timeout(DEADLINE, self.client.request(req)).await {
            Ok(Ok(r)) => r,
            Ok(Err(e)) => return Err(failed(&path, &e.to_string())),
            Err(_) => return Err(failed(&path, "timeout")),
        };
        let (parts, body) = res.into_parts();
        let body = match tokio::time::timeout(DEADLINE, Limited::new(body, ANSWER_LIMIT).collect()).await {
            Ok(Ok(b)) => b.to_bytes(),
            _ => return Err(failed(&path, "reading the answer")),
        };
        if parts.status == StatusCode::FORBIDDEN {
            // internal_auth: the two services hold different secrets. The caller cannot fix that.
            return Err(failed(&path, "shared secret refused"));
        }
        if parts.status != StatusCode::OK {
            let mut r = Response::new(Body::from(body));
            *r.status_mut() = parts.status;
            for (k, v) in &parts.headers {
                if !matches!(k.as_str(), "connection" | "keep-alive" | "transfer-encoding" | "content-length" | "date") {
                    r.headers_mut().append(k, v.clone());
                }
            }
            return Err(r);
        }
        #[derive(Deserialize)]
        #[serde(deny_unknown_fields)]
        struct Reply {
            result: Option<Object>,
            error: Option<Box<RawValue>>,
        }
        match serde_json::from_slice::<Reply>(&body) {
            Ok(Reply { result: Some(r), error: None }) => Ok(Outcome::Result(r)),
            Ok(Reply { result: None, error: Some(e) }) => Ok(Outcome::Error(e)),
            _ => Err(failed(&path, "unexpected answer")),
        }
    }
}

fn failed(path: &str, why: &str) -> Response<Body> {
    eprintln!("internal API {path}: {why}");
    unavailable()
}

#[cfg(test)]
mod tests {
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
        assert!(era(&ok, "tools/call", Some(&id), Some(&modern)).unwrap());
        let mismatch = headers(&[("mcp-method", "tools/call"), ("mcp-name", "knowslink_send")]);
        let (s, b) = text(era(&mismatch, "tools/call", Some(&id), Some(&modern)).unwrap_err()).await;
        assert_eq!((s, b.as_str()), (400, "{\"error\":{\"code\":-32020,\"message\":\"Header mismatch\"},\"id\":9,\"jsonrpc\":\"2.0\"}\n"));
        let (s, b) = text(era(&headers(&[("mcp-protocol-version", "2024-11-05")]), "tools/list", None, None).unwrap_err()).await;
        assert_eq!((s, b.as_str()), (400, "{\"error\":{\"code\":-32022,\"data\":{\"requested\":\"2024-11-05\",\"supported\":[\"2026-07-28\",\"2025-11-25\",\"2025-06-18\",\"2025-03-26\"]},\"message\":\"Unsupported protocol version\"},\"id\":null,\"jsonrpc\":\"2.0\"}\n"));
        let no_caps = raw(r#"{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}"#);
        let (s, b) = text(era(&headers(&[("mcp-method", "tools/list")]), "tools/list", Some(&id), Some(&no_caps)).unwrap_err()).await;
        assert_eq!((s, b.as_str()), (400, "{\"error\":{\"code\":-32602,\"message\":\"Missing io.modelcontextprotocol/clientCapabilities\"},\"id\":9,\"jsonrpc\":\"2.0\"}\n"));
        // A header alone keeps the legacy era; Mcp-Name is not compared for an unnamed method.
        assert!(!era(&headers(&[("mcp-protocol-version", "2025-06-18"), ("mcp-name", "x")]), "tools/list", Some(&id), None).unwrap());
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

    /// A fake internal listener: echoes the forwarded headers, challenges /auth, refuses a wrong secret like the relay.
    async fn fake_relay() -> String {
        use axum::extract::Request as Req;
        let app = axum::Router::new().fallback(|r: Req| async move {
            let h = r.headers();
            let seen = json!({
                "auth": h.get("authorization").map(|v| v.to_str().unwrap()),
                "ip": h.get(CLIENT_IP).map(|v| v.to_str().unwrap()),
                "path": r.uri().path(),
            });
            let mut res = Response::new(Body::empty());
            if h.get(SECRET_HEADER).map(HeaderValue::as_bytes) != Some(&[b's'; 32][..]) {
                *res.status_mut() = StatusCode::FORBIDDEN;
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
        Shell { client, internal, secret: HeaderValue::from_bytes(secret).unwrap() }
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

    #[test]
    fn envelope_is_go_strict() {
        let e = json::strict::<Envelope>(br#"{"jsonrpc":"2.0","id":null,"method":"ping"}"#).unwrap();
        assert_eq!(e.id.0.unwrap().get(), "null");
        assert!(json::strict::<Envelope>(br#"{"jsonrpc":"2.0","id":1,"method":"ping","extra":1}"#).is_none());
        assert!(json::strict::<Envelope>(br#"{"jsonrpc":"2.0","id":1,"method":"ping","params":{"a":1,"a":2}}"#).is_none());
    }
}

//! POST /mcp: the Go relay's /mcp answers byte for byte, with every token check, tool run and Events operation done by
//! the relay's internal API (SAR-MCP-RUST-001 structure 1-11). This side never reads or caches the Bearer token.

use crate::catalog;
use crate::skills;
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
use tokio::sync::Semaphore;

/// Go rawEnvelopeLimit: the largest /mcp body (a 4096-byte text JSON-escaped as \uXXXX still fits).
pub const BODY_LIMIT: usize = 32768;
/// Larger bodies, which only knowslink_file_send may have, read at once; they bound this process's memory.
pub const LARGE_BODIES: usize = 8;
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
    /// What a file argument adds to BODY_LIMIT (the relay's KNOWSLINK_FILE_INLINE_BYTES as base64).
    pub file_limit: usize,
    pub large: Semaphore,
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

/// Go remoteEra: header and body metadata checks before any token check. Ok((modern, skills)): a modern (per-request
/// _meta) call, and whether it declared the Skills extension. Without that declaration every check is Go's.
fn era(h: &HeaderMap, method: &str, id: Option<&RawValue>, params: Option<&RawValue>) -> Result<(bool, bool), Response<Body>> {
    // Like Go's lenient json.Unmarshal into a struct: a member of the wrong type reads as absent.
    let p: Value = params.and_then(|r| serde_json::from_str(r.get()).ok()).unwrap_or(Value::Null);
    let name = p.get("name").and_then(Value::as_str).unwrap_or("");
    let meta = p.get("_meta").and_then(Value::as_object);
    let body = meta.and_then(|m| m.get(VERSION)).and_then(Value::as_str).unwrap_or("");
    let declared = meta.and_then(|m| m.get(CAPABILITIES)).and_then(|c| c.get("extensions")).and_then(|e| e.get(skills::EXTENSION));
    let skills = !body.is_empty() && declared.is_some_and(Value::is_object);
    // A served resources/read names its resource in Mcp-Name like tools/call names its tool (REQUIRED header).
    let read = skills && method == "resources/read";
    let name = if read { p.get("uri").and_then(Value::as_str).unwrap_or("") } else { name };
    let get = |k: &str| h.get(k).map_or(&b""[..], HeaderValue::as_bytes);
    let (header, h_method, h_name) = (get("mcp-protocol-version"), get("mcp-method"), get("mcp-name"));
    let missing = !body.is_empty() && (h_method.is_empty() || ((method == "tools/call" || read) && h_name.is_empty()));
    if missing
        || (!header.is_empty() && !body.is_empty() && header != body.as_bytes())
        || (!h_method.is_empty() && h_method != method.as_bytes())
        || (!h_name.is_empty() && (read || NAMED_METHODS.contains(&method)) && header_name(h_name) != name.as_bytes())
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
    Ok((!body.is_empty(), skills))
}

/// Whether a modern call's per-request capabilities name the extension (present under any value, as Go reads it).
fn declares(params: Option<&RawValue>, extension: &str) -> bool {
    let p: Value = params.and_then(|r| serde_json::from_str(r.get()).ok()).unwrap_or(Value::Null);
    p.pointer("/_meta").and_then(|m| m.get(CAPABILITIES)).and_then(|c| c.get("extensions")).and_then(|e| e.get(extension)).is_some()
}

/// What a modern success carries: its kind, the server, and on discovery and lists how long a client may cache it.
fn modern_result(method: &str, r: &mut Object) {
    r.insert("resultType".into(), json::raw("complete"));
    r.insert("_meta".into(), json::raw(&json!({"io.modelcontextprotocol/serverInfo": catalog::server_info()})));
    if matches!(method, "server/discover" | "skills/get" | "resources/read") || method.ends_with("/list") {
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

/// skills/*, resources/* params: only the members each method defines, the way the relay reads tool arguments.
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
#[allow(dead_code)]
struct SkillParams<'a> {
    #[serde(default, borrow, rename = "_meta")]
    meta: Raw<'a>,
    #[serde(default)]
    uri: Option<String>,
    #[serde(default, borrow)]
    cursor: Raw<'a>,
}

/// A declaring client's skills/* or resources/* call. This server never pages, so no cursor is valid.
fn skill_call(method: &str, params: Option<&RawValue>) -> Outcome {
    let Some(p) = params.and_then(|p| json::strict::<SkillParams>(p.get().as_bytes())) else {
        return refused("invalid_schema");
    };
    let by_uri = matches!(method, "skills/get" | "resources/read");
    if p.cursor.0.is_some_and(|c| c.get() != "null") || by_uri != p.uri.is_some() {
        return refused("invalid_schema");
    }
    let uri = p.uri.unwrap_or_default();
    let found = match method {
        "skills/list" => Some(skills::list()),
        "skills/get" => skills::get(&uri),
        "resources/read" => skills::read(&uri),
        "resources/list" => Some(json!({"resources": []})),
        _ => Some(json!({"resourceTemplates": []})),
    };
    found.map_or_else(|| Outcome::Error(json::raw(&skills::not_found(&uri))), |v| result(&v))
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
        let length = parts.headers.get(header::CONTENT_LENGTH).and_then(|v| v.to_str().ok()).and_then(|v| v.parse().ok());
        let (_permit, limit) = match length {
            Some(n) if n > BODY_LIMIT && n <= BODY_LIMIT + self.file_limit => {
                // The token comes first: a permit is held until the whole body arrives.
                if let Err(r) = self.internal("/internal/mcp/auth".into(), &parts.headers, peer, None).await {
                    discard(body, n).await;
                    return r;
                }
                match self.large.try_acquire() {
                    Ok(p) => (Some(p), n),
                    Err(_) => return unavailable(),
                }
            }
            _ => (None, BODY_LIMIT),
        };
        // Too long, or not arrived in time: the relay answers a failed body read as invalid_json.
        let body = match tokio::time::timeout(DEADLINE, axum::body::to_bytes(body, limit)).await {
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
        if body.len() > BODY_LIMIT && (method != "tools/call" || tool_path(params) != "/internal/mcp/tools/knowslink_file_send") {
            return invalid_json();
        }
        let (modern, skills) = match era(&parts.headers, &method, id, params) {
            Ok(m) => m,
            Err(r) => return r,
        };
        // Push is served only to a modern client that declared Events; anyone else gets today's answers below.
        if method == "events/stream" && modern && declares(params, catalog::EVENTS_EXTENSION) {
            if let Some(id) = id {
                return self.stream(&parts.headers, peer, id, params).await;
            }
        }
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
                let skill_method = skills && skills::METHODS.contains(&method.as_str());
                if modern && !skill_method && !MODERN_METHODS.contains(&method.as_str()) {
                    return rpc_error(StatusCode::NOT_FOUND, id, ErrorCode::METHOD_NOT_FOUND, "Method not found", None);
                }
                match method.as_str() {
                    _ if skill_method => skill_call(&method, params),
                    "initialize" => match params.and_then(|p| json::strict::<Initialize>(p.get().as_bytes())) {
                        Some(i) => result(&catalog::initialize(&i.protocol.unwrap_or_default())),
                        None => refused("invalid_schema"),
                    },
                    "server/discover" => result(&catalog::discover(skills)),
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

    /// events/stream: the relay admits the subscription and streams whole JSON-RPC SSE frames (active, event, heartbeat,
    /// terminated, the final result), which pass through unchanged and without the 10s deadline once headers arrive. A
    /// refusal is answered like any other internal call. Closing the client's request drops the relay stream with it.
    async fn stream(&self, h: &HeaderMap, peer: IpAddr, id: &RawValue, params: Option<&RawValue>) -> Response<Body> {
        let body = format!(r#"{{"id":{},"params":{}}}"#, id.get(), params.map_or("null", |p| p.get()));
        let path = "/internal/mcp/events/stream";
        let res = match self.send(path, h, peer, body).await {
            Ok(r) => r,
            Err(r) => return r,
        };
        if res.status() == StatusCode::OK && res.headers().get(header::CONTENT_TYPE).is_some_and(|v| v.as_bytes() == b"text/event-stream") {
            let mut r = Response::new(res.into_body());
            let out = r.headers_mut();
            out.insert(header::CONTENT_TYPE, HeaderValue::from_static("text/event-stream"));
            out.insert(HeaderName::from_static("x-accel-buffering"), HeaderValue::from_static("no"));
            secure(out);
            return r;
        }
        match Self::reply(path, res).await {
            Ok(o) => envelope(StatusCode::OK, Some(id), o),
            Err(r) => r,
        }
    }

    /// Calls the internal API with the caller's own Authorization and client address. A 200 is {result} or {error}; any
    /// other answer (401 challenge, 429, 503) goes back to the client as the relay sent it.
    async fn internal(&self, path: String, h: &HeaderMap, peer: IpAddr, params: Option<&RawValue>) -> Result<Outcome, Response<Body>> {
        let res = self.send(&path, h, peer, params.map_or(String::new(), |p| p.get().to_string())).await?;
        Self::reply(&path, res).await
    }

    /// Sends one internal request; the answer's headers must arrive within the deadline, its body is the caller's.
    async fn send(&self, path: &str, h: &HeaderMap, peer: IpAddr, body: String) -> Result<Response<Body>, Response<Body>> {
        let mut req = Request::post(format!("{}{path}", self.internal)).body(Full::new(Bytes::from(body))).expect("static request parts");
        let out = req.headers_mut();
        out.insert(header::CONTENT_TYPE, HeaderValue::from_static("application/json"));
        out.insert(HeaderName::from_static(SECRET_HEADER), self.secret.clone());
        if let Some(a) = h.get(header::AUTHORIZATION) {
            out.insert(header::AUTHORIZATION, a.clone());
        }
        // Always set: without it every anonymous caller would share the shell's own address bucket (review F-01).
        let ip = h.get(CLIENT_IP).cloned().unwrap_or_else(|| HeaderValue::from_str(&peer.to_string()).expect("an IP is a header value"));
        out.insert(HeaderName::from_static(CLIENT_IP), ip);
        match tokio::time::timeout(DEADLINE, self.client.request(req)).await {
            Ok(Ok(r)) => Ok(r.map(Body::new)),
            Ok(Err(e)) => Err(failed(path, &e.to_string())),
            Err(_) => Err(failed(path, "timeout")),
        }
    }

    /// Reads a non-stream internal answer.
    async fn reply(path: &str, res: Response<Body>) -> Result<Outcome, Response<Body>> {
        let (parts, body) = res.into_parts();
        let body = match tokio::time::timeout(DEADLINE, Limited::new(body, ANSWER_LIMIT).collect()).await {
            Ok(Ok(b)) => b.to_bytes(),
            _ => return Err(failed(path, "reading the answer")),
        };
        if parts.status == StatusCode::FORBIDDEN {
            // internal_auth: the two services hold different secrets. The caller cannot fix that.
            return Err(failed(path, "shared secret refused"));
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
            _ => Err(failed(path, "unexpected answer")),
        }
    }
}

/// Reads a refused body off the connection without keeping it: closing on unread data resets it before the client sees
/// the answer.
async fn discard(body: Body, limit: usize) {
    let mut body = Limited::new(body, limit);
    let _ = tokio::time::timeout(DEADLINE, async { while let Some(Ok(_)) = body.frame().await {} }).await;
}

fn failed(path: &str, why: &str) -> Response<Body> {
    eprintln!("internal API {path}: {why}");
    unavailable()
}

#[cfg(test)]
#[path = "shell_tests.rs"]
mod tests;

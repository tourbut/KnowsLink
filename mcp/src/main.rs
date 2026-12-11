// knowslink-mcp: the public POST /mcp in front of the Go relay's internal MCP API (SAR-MCP-RUST-001).
// `knowslink-mcp health` is the container healthcheck (the runtime image has no shell).

mod catalog;
mod json;
mod shell;
mod skills;

use axum::Router;
use axum::body::{Body, Bytes};
use axum::extract::{ConnectInfo, Request, State};
use axum::http::{HeaderValue, Response, StatusCode};
use axum::routing::{get, post};
use http_body_util::Full;
use hyper_util::client::legacy::Client;
use hyper_util::rt::TokioExecutor;
use shell::Shell;
use std::net::SocketAddr;
use std::process::ExitCode;
use std::sync::Arc;
use tokio::sync::Semaphore;

fn env(key: &str) -> String {
    std::env::var(key).unwrap_or_default()
}

#[tokio::main]
async fn main() -> ExitCode {
    let addr = match env("KNOWSLINK_MCP_ADDR").as_str() {
        "" => "0.0.0.0:8090".to_string(),
        a => a.to_string(),
    };
    let Ok(addr) = addr.parse::<SocketAddr>() else {
        eprintln!("KNOWSLINK_MCP_ADDR must be ip:port");
        return ExitCode::FAILURE;
    };
    if std::env::args().nth(1).as_deref() == Some("health") {
        return health(addr.port()).await;
    }
    let secret = env("KNOWSLINK_MCP_INTERNAL_SECRET");
    // Same rule as the relay; the value itself is never printed.
    let Some(mut secret) = HeaderValue::from_str(&secret).ok().filter(|_| secret.len() >= 32) else {
        eprintln!("KNOWSLINK_MCP_INTERNAL_SECRET must be at least 32 visible ASCII characters");
        return ExitCode::FAILURE;
    };
    secret.set_sensitive(true);
    let internal = env("KNOWSLINK_MCP_INTERNAL_URL").trim_end_matches('/').to_string();
    if !internal.starts_with("http://") || internal.len() <= "http://".len() {
        eprintln!("KNOWSLINK_MCP_INTERNAL_URL must be http://host:port of the relay's internal listener");
        return ExitCode::FAILURE;
    }
    let file_bytes = match env("KNOWSLINK_FILE_INLINE_BYTES").as_str() {
        "" => Some(256 << 10),
        v => v.parse::<usize>().ok().filter(|n| *n > 0 && *n <= 1 << 20),
    };
    let Some(file_bytes) = file_bytes else {
        eprintln!("KNOWSLINK_FILE_INLINE_BYTES must be from 1 to 1048576");
        return ExitCode::FAILURE;
    };
    let shell = Arc::new(Shell {
        client: Client::builder(TokioExecutor::new()).build_http(),
        internal,
        secret,
        file_limit: file_bytes.div_ceil(3) * 4,
        large: Semaphore::new(shell::LARGE_BODIES),
    });
    let app = Router::new()
        .route("/mcp", post(mcp))
        .route("/healthz", get(|| async { "ok\n" }))
        .fallback(|| async { (StatusCode::NOT_FOUND, "404 page not found\n") })
        .with_state(shell);
    let listener = match tokio::net::TcpListener::bind(addr).await {
        Ok(l) => l,
        Err(e) => {
            eprintln!("listen {addr}: {e}");
            return ExitCode::FAILURE;
        }
    };
    eprintln!("knowslink-mcp listening on {addr}");
    let served = axum::serve(listener, app.into_make_service_with_connect_info::<SocketAddr>()).with_graceful_shutdown(stopped()).await;
    if let Err(e) = served {
        eprintln!("serve: {e}");
        return ExitCode::FAILURE;
    }
    ExitCode::SUCCESS
}

async fn mcp(State(shell): State<Arc<Shell>>, ConnectInfo(peer): ConnectInfo<SocketAddr>, request: Request) -> Response<Body> {
    shell.mcp(request, peer.ip()).await
}

async fn stopped() {
    #[cfg(unix)]
    {
        let mut term = tokio::signal::unix::signal(tokio::signal::unix::SignalKind::terminate()).expect("SIGTERM handler");
        tokio::select! {
            _ = term.recv() => {}
            _ = tokio::signal::ctrl_c() => {}
        }
    }
    #[cfg(not(unix))]
    let _ = tokio::signal::ctrl_c().await;
}

async fn health(port: u16) -> ExitCode {
    let client = Client::builder(TokioExecutor::new()).build_http::<Full<Bytes>>();
    let request = axum::http::Request::get(format!("http://127.0.0.1:{port}/healthz")).body(Full::default()).expect("static request");
    match tokio::time::timeout(std::time::Duration::from_secs(3), client.request(request)).await {
        Ok(Ok(r)) if r.status() == StatusCode::OK => ExitCode::SUCCESS,
        _ => ExitCode::FAILURE,
    }
}

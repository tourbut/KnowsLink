"""Beta checks: baseline/regression of shared services, local relay hardening, and public 404 negatives."""
import http.client
import json
import os
import re
import subprocess
import sys

STATE = os.environ.get("KNOWSLINK_STATE_DIR", "/home/shin/deploy/knowslink-state")
HOST = "link.knowslog.com"
POSTGRES_IMAGE = "postgres:17-alpine@sha256:b0f9560a2de083e2cc7382e75f808c7381a32852a7ec49117deedb300e552b24"  # same pin as beta.sh; busybox wget for network probes
SHARED = ["orca.knowslog.com", "s8.knowslog.com", "mcp.knowslog.com"]


def run(*command):
    return subprocess.run(command, capture_output=True, text=True, check=True).stdout


def need(condition, message):
    """Explicit gate: unlike assert it still fails under PYTHONOPTIMIZE."""
    if not condition:
        raise SystemExit("verify failed: " + message)


def fetch(scheme, host, path, headers=None, port=None):
    connection = (http.client.HTTPSConnection if scheme == "https" else http.client.HTTPConnection)(host, port, timeout=15)
    connection.request("GET", path, headers=headers or {})
    response = connection.getresponse()
    return response.status, response.getheader("Location") or "", response.read(200)


def shared_state():
    pids = re.findall(r"^[0-9]+(?= /home/shin/.local/bin/cloudflared tunnel --config /home/shin/\.cloudflared)",
                      run("pgrep", "-af", "cloudflared"), re.M)
    containers = sorted(run("docker", "ps", "-a", "--filter", "name=myportfolio", "--format", "{{.Names}} {{.Status}}").splitlines())
    return {"codes": {h: fetch("https", h, "/")[0] for h in SHARED}, "host_cloudflared_pids": pids,
            "containers": [" ".join(c.split()[:2]) for c in containers],
            "projects": sorted(l.split()[0] for l in run("docker", "compose", "ls").splitlines()[1:])}


def baseline():
    with open(os.path.join(STATE, "shared-baseline.json"), "w") as out:
        json.dump(shared_state(), out)
    print("baseline stored")


def regression():
    saved = json.load(open(os.path.join(STATE, "shared-baseline.json")))
    now = shared_state()
    for state in (now, saved):
        state["projects"] = [p for p in state["projects"] if p != "knowslink"]
    need(now == saved, f"shared services changed: {now} != {saved}")
    print("shared services unchanged:", saved["codes"], "pids", saved["host_cloudflared_pids"])


def local():
    need(fetch("http", "127.0.0.1", "/healthz", port=8080)[0] == 200, "healthz != 200")
    need(fetch("http", "127.0.0.1", "/_probe", port=8080)[0] == 404, "/_probe != 404")
    for path in ("/owner", "/v1/contacts", "/v1/receipts/x"):
        need(fetch("http", "127.0.0.1", path, port=8080)[0] == 401, f"{path} != 401")
    listeners = run("ss", "-ltnH")
    need(re.search(r"127\.0\.0\.1:8080\b", listeners) and not re.search(r"(0\.0\.0\.0|\[::\]|\*):8080\b", listeners),
         "relay must listen on 127.0.0.1:8080 only")
    ports = run("docker", "ps", "--filter", "label=com.docker.compose.project=knowslink", "--format", "{{.Names}} {{.Ports}}")
    mcp_up = "knowslink-mcp-1 " in ports  # the Rust /mcp service (SAR-MCP-RUST-001) publishes 127.0.0.1:8090 once deployed
    need("5432->" not in ports and ports.count("->") == 1 + mcp_up and ports.count("127.0.0.1:") == 1 + mcp_up, ports)
    for name in ("postgres", "relay") + ("mcp",) * mcp_up:
        inspect = json.loads(run("docker", "inspect", f"knowslink-{name}-1"))[0]
        need(inspect["HostConfig"]["RestartPolicy"]["Name"] == "unless-stopped" and inspect["HostConfig"]["Memory"] > 0,
             f"{name} restart policy/memory limit")
    for path in (".env", "tunnel"):
        need(os.stat(os.path.join(STATE, path)).st_mode & 0o077 == 0, f"{path} not private")
    print("local checks ok: health 200, unknown 404, owner/api 401, loopback-only relay, private Postgres, limits, 0600/0700")
    redis()


def post_mcp(scheme, host, port, headers):
    """POST /mcp tools/list without a token; returns status, WWW-Authenticate and body."""
    connection = (http.client.HTTPSConnection if scheme == "https" else http.client.HTTPConnection)(host, port, timeout=15)
    connection.request("POST", "/mcp", body='{"jsonrpc":"2.0","id":1,"method":"tools/list"}',
                       headers={"Content-Type": "application/json", "Accept": "application/json, text/event-stream", **headers})
    response = connection.getresponse()
    return response.status, response.getheader("WWW-Authenticate") or "", response.read(65536)


def mcp_blackbox(scheme, host, port):
    """Answers the Go /mcp and the Rust /mcp both give: no token is 401 with a Bearer challenge, an unsupported version is -32022."""
    status, challenge, body = post_mcp(scheme, host, port, {})
    need(status == 401 and challenge.startswith("Bearer ") and b"invalid_token" in body, f"/mcp without token: {status}")
    status, _, body = post_mcp(scheme, host, port, {"MCP-Protocol-Version": "1900-01-01"})
    need(status == 400 and json.loads(body)["error"]["code"] == -32022, f"/mcp unsupported version: {status}")
    print(f"mcp {scheme}://{host}:{port or ''} no token -> 401 + Bearer challenge, unsupported version -> 400 -32022")


def mcp(port="8090"):
    """/mcp on a local port: 8090 is the Rust service, 8080 is the relay's own Go /mcp (the rollback target)."""
    mcp_blackbox("http", "127.0.0.1", int(port))


def skills(where="local", mode="on", port="8090"):
    """Skills extension (SAR-MCP-SKILLS-001-DEV) without a token. A 2026-07-28 request that declares it must be refused by
    the era check, before any token check, when resources/read lacks Mcp-Name: 400 -32020 on the Skills build, 401 on one without it
    (the Go /mcp, the previous mcp image). The same request without the declaration, and skills/list, stay 401 either way."""
    off = mode == "off"
    scheme, host, port = ("https", HOST, None) if where == "public" else ("http", "127.0.0.1", int(port))

    def call(method, declare, name=None):
        meta = {"io.modelcontextprotocol/protocolVersion": "2026-07-28", "io.modelcontextprotocol/clientCapabilities": {"extensions": {"io.modelcontextprotocol/skills": {}} if declare else {}}}
        params = {"_meta": meta, **({"uri": "skill://knowslink/SKILL.md"} if method == "resources/read" else {})}
        headers = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream", "MCP-Protocol-Version": "2026-07-28", "Mcp-Method": method}
        connection = (http.client.HTTPSConnection if scheme == "https" else http.client.HTTPConnection)(host, port, timeout=15)
        connection.request("POST", "/mcp", body=json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params}), headers=headers)
        response = connection.getresponse()
        return response.status, response.getheader("WWW-Authenticate") or "", response.read(65536)

    for method, declare in (("skills/list", True), ("resources/read", False)):
        status, challenge, _ = call(method, declare)
        need(status == 401 and challenge.startswith("Bearer "), f"{method} declared={declare} without token: {status}")
    status, _, body = call("resources/read", True)
    if off:
        need(status == 401, f"declared resources/read without Mcp-Name must be 401 (no Skills), got {status}")
    else:
        need(status == 400 and json.loads(body)["error"]["code"] == -32020, f"declared resources/read without Mcp-Name must be 400 -32020 (Skills), got {status}")
    print(f"skills {where} {'off' if off else 'on'}: no token -> 401 for skills/list and undeclared resources/read; declared resources/read without Mcp-Name -> {status}")


def mcp_public():
    mcp_blackbox("https", HOST, None)


def mcp_network():
    """Rust service state and F-02: the relay's internal listener answers on mcp-internal only, never on the ingress network."""
    inspect = json.loads(run("docker", "inspect", "knowslink-mcp-1"))[0]
    need(inspect["State"]["Health"]["Status"] == "healthy" and inspect["HostConfig"]["RestartPolicy"]["Name"] == "unless-stopped"
         and inspect["HostConfig"]["Memory"] > 0 and inspect["Config"]["User"] == "65532:65532", "mcp health/restart/memory/user")

    def wget(network, url):
        done = subprocess.run(["docker", "run", "--rm", "--network", network, "--entrypoint", "wget", POSTGRES_IMAGE, "-T", "3", "-q", "-O", "/dev/null", url],
                              capture_output=True, text=True)
        return done.returncode, done.stderr
    need(wget("knowslink_ingress", "http://relay:8080/healthz")[0] == 0, "ingress network must reach relay:8080")
    need("HTTP/" in wget("knowslink_mcp-internal", "http://relay-internal:8081/")[1], "mcp-internal network must reach the internal listener")
    for url in ("http://relay:8081/", "http://relay-internal:8081/"):
        code, error = wget("knowslink_ingress", url)  # refused or unresolvable; any HTTP answer means it was reached
        need(code != 0 and error.strip() and "HTTP/" not in error, f"ingress network reached {url}")
    print("mcp network ok: healthy, nonroot, limits; internal listener reachable on mcp-internal only")


ASSET_NAME = re.compile(r"(?:assets/|\./)([A-Za-z0-9_.-]+\.(?:js|css|svg|png|woff2?))")  # wider than the ingress rule on purpose: a name it misses must show up here as a 404
ASSET_TYPE = {"js": "javascript", "css": "text/css"}


def crawl_assets(get, body):
    """Every /assets name reachable from the shell: the shell's names, then the names each fetched js/css names, until none is new.
    The running image is not used because public runs have no server access; what the browser can reach is what must load."""
    from concurrent.futures import ThreadPoolExecutor
    seen, wave, failures = set(), set(ASSET_NAME.findall(body)), []
    with ThreadPoolExecutor(8) as pool:
        while wave:
            seen |= wave
            for name, (code, response, text) in zip(sorted(wave), pool.map(lambda n: get("/assets/" + n, read=None), sorted(wave))):
                want = ASSET_TYPE.get(name.rsplit(".", 1)[1])
                if code != 200 or (want and want not in (response.getheader("Content-Type") or "")):
                    failures.append(f"{name} {code} {response.getheader('Content-Type')}")
                elif want:
                    wave |= set(ASSET_NAME.findall(text))
            wave -= seen
    return seen, failures


def webui(where="local", mode="on", port="8080"):
    """Web app (SAR-WEB-ASTRYX-001). on: / is the app shell with script-src 'self', every /assets file it reaches loads, and /web/api/ answers JSON.
    off: the server-rendered pages (no shell, no script-src) and no /assets. `public` goes through the Tunnel, so it also proves ingress."""
    scheme, host, port = ("https", HOST, None) if where == "public" else ("http", "127.0.0.1", int(port))

    def get(path, headers=None, read=1 << 20):
        connection = (http.client.HTTPSConnection if scheme == "https" else http.client.HTTPConnection)(host, port, timeout=15)
        connection.request("GET", path, headers=headers or {})
        response = connection.getresponse()
        return response.status, response, response.read(read).decode("utf-8", "replace")
    status, response, body = get("/")
    csp = response.getheader("Content-Security-Policy") or ""
    need(status == 200 and "text/html" in (response.getheader("Content-Type") or ""), f"/ {status}")
    script = re.search(r'<script type="module"[^>]* src="(/assets/[A-Za-z0-9_-]+-[A-Za-z0-9_-]{8}\.js)"', body)
    missing, _, _ = get("/assets/missing-AAAAAAAA.js")
    if mode == "off":
        need(not script and 'id="root"' not in body and "script-src" not in csp, "template mode must not serve the app shell")
        need(missing == 404, f"/assets without the app {missing}")
        print(f"webui {where} off: / is the server-rendered page, no script-src, /assets 404")
        return
    need(script and 'id="root"' in body, "/ is not the app shell")
    need("script-src 'self'" in csp and "unsafe-inline" not in csp.split("style-src")[0] and "unsafe-eval" not in csp, "CSP script-src")
    code, asset, _ = get(script.group(1))
    need(code == 200 and "javascript" in (asset.getheader("Content-Type") or ""), f"app script {code}")
    names, failures = crawl_assets(get, body)
    need(script.group(1)[len("/assets/"):] in names, f"app script missing from the asset list {sorted(names)}")
    need(not failures, f"{len(failures)} of {len(names)} /assets files failed: " + "; ".join(failures))
    code, api, text = get("/web/api/", {"Accept": "application/json"})
    need(code == 200 and "application/json" in (api.getheader("Content-Type") or "") and json.loads(text)["page"] == "start", f"/web/api/ {code}")
    need(missing == 404 and get("/web/api/unknown")[0] == 404 and get("/assets/x.html")[0] == 404, "unknown /assets and /web/api paths must be 404")
    print(f"webui {where} on: shell + script-src 'self' + {len(names)} /assets files 200 with js/css types + /web/api/ page=start + unknown paths 404")


def redis_memory(info):
    """used_memory, maxmemory and policy from `redis-cli INFO memory` (CRLF lines)."""
    fields = dict(line.split(":", 1) for line in info.splitlines() if ":" in line)
    return int(fields["used_memory"]), int(fields["maxmemory"]), fields["maxmemory_policy"].strip()


def redis():
    """Read-only Redis memory check (SAR-REDIS-CAP-001). The relay keeps one message copy within 8.5 MiB and holds two
    during a commit, so a 128 MiB Redis stays near 8% between commits and at most about 15% during one.
    Warn from 40% (above any steady state: stale copies or a full budget), fail from 75% (writes near refusal)."""
    used, limit, policy = redis_memory(run("docker", "exec", "knowslink-redis-1", "redis-cli", "INFO", "memory"))
    need(limit > 0 and policy == "noeviction", f"Redis maxmemory {limit} policy {policy}")
    ratio = used / limit
    print(f"redis used_memory {used / 2**20:.1f} MiB / maxmemory {limit / 2**20:.0f} MiB ({ratio:.0%})")
    if ratio >= 0.4:
        print(f"WARNING: Redis used_memory {ratio:.0%} >= 40% of maxmemory", file=sys.stderr)
    need(ratio < 0.75, f"Redis used_memory {ratio:.0%} >= 75% of maxmemory")


def public():
    probes = [("/healthz", {}), ("/owner", {}), ("/v1/registry", {}), ("/healthz", {"Cf-Access-Jwt-Assertion": "x.y.z"}),
              ("/healthz", {"CF-Access-Client-Id": "x.access", "CF-Access-Client-Secret": "x"})]
    for path, headers in probes:
        status, _, body = fetch("https", HOST, path, headers)
        need(status == 404 and b"relay" not in body.lower(), f"{path} {status}")  # D12: tunnel http_status:404 fallback
        print("unauthenticated", path, bool(headers), "->", status)


if __name__ == "__main__":
    {"baseline": baseline, "regression": regression, "local": local, "public": public, "redis": redis,
     "mcp": mcp, "mcp-public": mcp_public, "mcp-network": mcp_network, "webui": webui, "skills": skills}[sys.argv[1] if len(sys.argv) > 1 else ""](*sys.argv[2:])

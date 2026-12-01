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


def redis_memory(info):
    """used_memory, maxmemory and policy from `redis-cli INFO memory` (CRLF lines)."""
    fields = dict(line.split(":", 1) for line in info.splitlines() if ":" in line)
    return int(fields["used_memory"]), int(fields["maxmemory"]), fields["maxmemory_policy"].strip()


def redis():
    """Read-only Redis memory check (SAR-REDIS-CAP-001). The relay keeps one message copy within 32 MiB and holds two
    during a commit, so a 128 MiB Redis stays near 26% between commits and at most about 51% during one.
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
     "mcp": mcp, "mcp-public": mcp_public, "mcp-network": mcp_network}[sys.argv[1] if len(sys.argv) > 1 else ""](*sys.argv[2:])

"""Validate isolated example Compose settings and locked service boundaries."""

import json
import os
import subprocess

environment = dict(os.environ)
environment.update(
    POSTGRES_PASSWORD="example-local-only",
    DATABASE_URL="postgres://knowslink:example-local-only@postgres:5432/knowslink?sslmode=disable",
    TUNNEL_TOKEN="",
    RELAY_PORT="8080",
)
environment.pop("KNOWSLINK_SYNTHETIC_SIGNUP", None)
command = [
    "docker", "compose", "--env-file", ".env.example", "--profile", "tunnel",
    "config", "--format", "json",
]
result = subprocess.run(command, env=environment, text=True, capture_output=True)
if result.returncode:
    raise SystemExit("Compose example configuration failed")
services = json.loads(result.stdout)["services"]
assert set(services) == {"postgres", "redis", "migrate", "relay", "mcp", "cloudflared"}
assert not services["postgres"].get("ports"), "Postgres must not publish ports"
redis = services["redis"]
assert not redis.get("ports") and list(redis["networks"]) == ["database"], "Redis must stay on the internal network"
assert redis["command"][redis["command"].index("--save") + 1] == "" and redis["command"][redis["command"].index("--appendonly") + 1] == "no", "Redis must not persist to disk"
assert redis["command"][redis["command"].index("--maxmemory-policy") + 1] == "noeviction", "Redis must refuse writes, not evict messages"
assert services["relay"]["depends_on"]["redis"]["condition"] == "service_healthy"
assert services["migrate"]["command"] == ["/app/migrate"]
assert services["migrate"]["restart"] == "no"
assert services["migrate"]["depends_on"]["postgres"]["condition"] == "service_healthy"
assert services["relay"]["depends_on"]["migrate"]["condition"] == "service_completed_successfully"
assert services["relay"]["ports"][0]["host_ip"] == "127.0.0.1"
assert services["mcp"]["ports"][0]["host_ip"] == "127.0.0.1"
# The relay's internal MCP listener binds only its mcp-internal alias; cloudflared must not share that network (F-02).
config = json.loads(result.stdout)
assert config["networks"]["mcp-internal"].get("internal"), "mcp-internal must be an internal network"
assert services["relay"]["networks"]["mcp-internal"]["aliases"] == ["relay-internal"]
assert services["relay"]["environment"]["KNOWSLINK_MCP_INTERNAL_ADDR"] == "relay-internal:8081"
assert "mcp-internal" not in services["cloudflared"]["networks"], "cloudflared must not reach the internal listener"
assert services["cloudflared"]["profiles"] == ["tunnel"]
assert services["cloudflared"]["environment"]["TUNNEL_TOKEN"] == ""
assert services["relay"]["environment"]["KNOWSLINK_SYNTHETIC_SIGNUP"] == "", "Synthetic signup must be closed by default"
assert services["relay"]["environment"]["KNOWSLINK_WEB_UI"] == "", "Web UI must be off unless the environment sets it"
for variable in ("DATABASE_URL", "POSTGRES_PASSWORD"):
    missing = dict(environment)
    missing[variable] = ""
    failure = subprocess.run(command, env=missing, text=True, capture_output=True)
    assert failure.returncode != 0 and f"{variable} is required" in failure.stderr
ops = dict(environment, KNOWSLINK_STATE_DIR="/srv/knowslink-state", KNOWSLINK_UID="1000", KNOWSLINK_GID="1000")
result = subprocess.run(command[:2] + ["-f", "compose.yaml", "-f", "deploy/knowslink/compose.ops.yaml"] + command[2:], env=ops, text=True, capture_output=True)
if result.returncode:
    raise SystemExit("Compose OPS override configuration failed:\n" + result.stderr)
merged = json.loads(result.stdout)["services"]
assert set(merged) == set(services) | {"plugin-puller"} and not merged["postgres"].get("ports"), "OPS override adds only the plugin puller and keeps Postgres private"
assert all(merged[name]["read_only"] for name in ("redis", "migrate", "relay", "mcp", "cloudflared")), "OPS containers must be read-only"
assert not merged["redis"].get("ports") and merged["redis"]["mem_limit"], "OPS Redis must stay private and bounded"
assert any(volume["target"] == "/install" and volume.get("read_only") for volume in merged["relay"]["volumes"]), "relay /install must be read-only"
assert not (merged["cloudflared"].get("environment") or {}).get("TUNNEL_TOKEN"), "OPS cloudflared must use the config file, not a token"
print("Compose: six services, one-shot migrate, private Postgres, volatile private Redis, loopback relay and mcp, internal-only MCP listener, optional Tunnel, synthetic signup closed, web UI off by default, OPS override merges")
puller = merged["plugin-puller"]
assert puller["read_only"] and puller["mem_limit"] and puller["cap_drop"] == ["ALL"], "puller must be read-only and bounded"
assert not puller.get("ports") and not puller.get("environment") and list(puller["networks"]) == ["puller"], "puller: no port, no secret, own network"
assert [name for name, service in merged.items() if "puller" in service["networks"]] == ["plugin-puller"], "puller network is private to it"
assert [volume["target"] for volume in puller["volumes"] if not volume.get("read_only")] == ["/install"], "puller writes the install folder only"

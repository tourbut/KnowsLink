#!/usr/bin/env bash
# SAR-RELEASE-014-OPS: deploy the Linux-bundle allowlist on knowslink-relay-01 as shin: the relay serves `knowslink-setup.sh` and `knowslink-orca-linux.tar.gz`
# under /install/<semver>/ and the public ingress lets exactly the five release file names through (origin/main fbce56ac plus the ingress rule, 17 files outside .fullops/).
# Premise: production runs ea47db7c (D110, peer names). The script stops if HEAD is anything else.
# ONLY relay is rebuilt and replaced (install_files.go allowlist). The mcp image and container are not touched: mcp/ is identical in both commits and the script
# proves it (diff of mcp/ is empty, mcp container id and start time are the same afterwards). No db migration; postgres, redis, mcp and .env are not touched.
# The public ingress rule is replaced (D103/D106 r2 way: candidate checked offline with the tunnel image, live file backed up, cloudflared restarted, public checks,
# automatic rollback of file and image). relay restarts once (a few seconds, /mcp answers 502 then); the tunnel is down 1-2 s. install/0.1.4 is NOT published here.
# Usage: bash deploy-fbce56ac.sh deploy <sha>   <sha> = the full 40-hex origin/main commit that holds this change (later commits may differ only under .fullops/)
#        bash deploy-fbce56ac.sh rollback       put the previous relay image, the old checkout and the old ingress file back (also runs by itself if a check fails)
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times, hashes and booleans only: no URLs, keys, secrets, tokens or env values.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=${2:-}
if [ "${1:-deploy}" = deploy ]; then
  case $NEW in *[!0-9a-f]* | "") echo "ERROR: usage: $0 deploy <40-hex sha>" >&2; exit 1 ;; esac
  [ ${#NEW} = 40 ] || { echo "ERROR: usage: $0 deploy <40-hex sha>" >&2; exit 1; }
fi
OLD=ea47db7c4ec802485f0df46f73d22ca61bc5c08c
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
W=$STATE/rel014-ops-20261204
TAGS=knowslink-rollback
SERVICES="relay"
LIVE=$STATE/tunnel/config.yml
# No cloudflared binary on the host: candidate checks run the image of the running tunnel container, offline and read-only.
CF_IMAGE=
cf() { docker run --rm --network none --user "$(id -u):$(id -g)" -v "$W:/w:ro" "$CF_IMAGE" "$@"; }
CAND=$W/config.candidate.yml
BK=$W/config.yml.pre-rel014
FRAG=deploy/knowslink/tunnel/public-ingress.yml
BETA="bash $D/deploy/knowslink/beta.sh"
VERIFY="python3 $W/verify.py"
umask 077

# Same project, files and variables as beta.sh dc().
dc() { (cd "$D" && KNOWSLINK_STATE_DIR=$STATE KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g) docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$STATE/.env" "$@"); }
# containerd image store: `docker inspect <container> .Image` is the config digest, `docker image inspect <name> .Id` the manifest digest (different values).
# Each id is only compared with an id from the same command.
img_id() { docker image inspect -f '{{.Id}}' "$1"; }
cont_img() { docker inspect -f '{{.Image}}' "knowslink-$1-1"; }
# verify.py of the running commit (deploy/ is not in the change list), copied once so a checkout move cannot change it under a running check.
vfile() { [ -s "$W/verify.py" ] || git -C "$D" show "$OLD:deploy/knowslink/verify.py" >"$W/verify.py"; }
# compose records Config.Image without the tag (knowslink-relay), so a name with no tag counts as :latest. Any other name or tag is refused.
norm() { case ${1##*/} in *[:@]*) echo "$1" ;; *) echo "$1:latest" ;; esac; }

# Without a token the Events surface must refuse like the rest: /mcp events/stream (modern, Events declared) is 401 with a Bearer challenge and not a stream,
# also with a bad token. relay (8080) and public: GET /v1/contacts?names=1 stays 401. public: the internal paths are not routed (404). server/discover needs
# a token, so the extension advert and the stream itself are not checked here.
# $1 = local|public, $2 = local port of /mcp (8090 Rust shell, 8080 the relay's own Go /mcp)
events_unauth() {
  python3 - "$1" "${2:-}" <<'PY'
import http.client, json, sys
where, port = sys.argv[1], sys.argv[2]
public = where == "public"
def call(method, path, headers, data=None):
    c = http.client.HTTPSConnection("link.knowslog.com", timeout=15) if public else http.client.HTTPConnection("127.0.0.1", int(port), timeout=15)
    c.request(method, path, body=data, headers=headers)
    r = c.getresponse()
    return r.status, r.getheader("WWW-Authenticate") or "", r.getheader("Content-Type") or ""
meta = {"io.modelcontextprotocol/protocolVersion": "2026-07-28", "io.modelcontextprotocol/clientCapabilities": {"extensions": {"io.modelcontextprotocol/events": {}}}}
body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "events/stream", "params": {"name": "knowslink.text.arrived", "cursor": None, "_meta": meta}})
base = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream", "MCP-Protocol-Version": "2026-07-28", "Mcp-Method": "events/stream"}
for label, extra in (("no token", {}), ("bad token", {"Authorization": "Bearer not-a-token"})):
    status, challenge, ctype = call("POST", "/mcp", {**base, **extra}, body)
    if status != 401 or not challenge.startswith("Bearer ") or "event-stream" in ctype:
        raise SystemExit(f"verify failed: events/stream {where} {port} {label}: {status} {ctype}")
    print(f"events/stream {where} {port} {label} -> 401 + Bearer challenge, not a stream")
if public or port == "8080":
    status = call("GET", "/v1/contacts?names=1", {})[0]
    if status != 401:
        raise SystemExit(f"verify failed: /v1/contacts?names=1 {where} without token: {status}")
    print(f"contacts?names=1 {where} no token -> 401")
if public:
    for path in ("/internal/mcp/events/stream", "/internal/mcp/auth"):
        status = call("POST", path, {"Content-Type": "application/json"}, "{}")[0]
        if status != 404:
            raise SystemExit(f"verify failed: public {path} must not be routed (404), got {status}")
    print("public /internal/mcp/* -> 404 (not in the ingress)")
PY
}

state_check() { # $1 = label
  echo "--- state $1 $(date -u +%FT%TZ)"
  docker exec -i -e PGOPTIONS='-c default_transaction_read_only=on' knowslink-postgres-1 psql -U knowslink -At -F ' ' -v ON_ERROR_STOP=1 <<'SQL'
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r)
select 'agent', a.key, 'revoked=' || (a.value->>'Revoked'), 'used_recorded=' || (coalesce(a.value->>'Used','')<>'') from s, jsonb_each(s.j->'Agents') a
 where a.key in ('agent_5513ec51367fed3748903d','agent_2b73608560c8ba6e8c3d06') order by 2;
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r)
select 'agents total=' || count(*), 'revoked=' || count(*) filter (where a.value->>'Revoked'='true') from s, jsonb_each(s.j->'Agents') a;
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r)
select 'grant', g.value->>'From', g.value->>'To', g.value->>'Kind', g.value->>'Exp' from s, jsonb_each(s.j->'Grants') g order by 4;
-- Routine wake: URL and Key are only tested, never selected.
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r),
     w as (select e.value v from s, jsonb_each(case when jsonb_typeof(s.j->'Remote'->'Routines')='object'
                                                   then s.j->'Remote'->'Routines' else '{}'::jsonb end) e)
select 'routines total=' || count(*),
       'registered=' || count(*) filter (where coalesce(v->>'URL','')<>''),
       'sealed=' || count(*) filter (where v->>'Key' like 'sealed:v1:%'),
       'plain=' || count(*) filter (where coalesce(v->>'Key','')<>'' and v->>'Key' not like 'sealed:v1:%'),
       'broken=' || count(*) filter (where v->>'Broken'='true') from w;
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r),
     w as (select e.value v from s, jsonb_each(case when jsonb_typeof(s.j->'Remote'->'Routines')='object'
                                                   then s.j->'Remote'->'Routines' else '{}'::jsonb end) e)
select 'routine', 'last_ok=' || (v->>'LastOK'), 'count=' || (v->>'Count'), 'broken=' || (v->>'Broken') from w;
-- Events subscriptions: stored Secret/OldSecret by form. Values are never selected.
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r),
     subs as (select e.value v from s, jsonb_each(case when jsonb_typeof(s.j->'Remote'->'Subscriptions')='object'
                                                      then s.j->'Remote'->'Subscriptions' else '{}'::jsonb end) e)
select 'subscriptions total=' || count(*),
       'plain=' || count(*) filter (where v->>'Secret' like 'whsec\_%' or v->>'OldSecret' like 'whsec\_%') from subs;
select 'state_whsec_strings=' || count(*) from relay_state r, regexp_matches(coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data')::text, '"whsec_', 'g');
SQL
}

backup_stat() {
  dump=$(ls -t "$STATE"/backups/*.dump | sed -n 1p)
  stat -c 'backup mode=%a bytes=%s %n' "$dump"
  sha256sum "$dump"
}

# Candidate ingress: the live config with only the relay path rule replaced by the NEW repo rule. Read-only on live; uses git objects, so it runs before the
# checkout moves. Fails unless the live relay rule is exactly the OLD repo rule, /mcp is already routed, and the NEW rule is the OLD one with only the /install tail changed.
make_candidate() {
  python3 - "$LIVE" "$CAND" "$D" "$OLD" "$NEW" "$FRAG" <<'PY'
import re, subprocess, sys
live_path, out_path, repo, old_ref, new_ref, frag = sys.argv[1:]
show = lambda ref: subprocess.check_output(["git", "-C", repo, "show", f"{ref}:{frag}"], text=True)
paths = lambda ref: re.findall(r"^  path: '(.+)'$", show(ref), re.M)
old, new = paths(old_ref), paths(new_ref)
assert len(old) == 2 and len(new) == 2 and old[0] == new[0] == "^/mcp$" and old[1] != new[1], "unexpected ingress fragments: only the relay rule may change"
old_tail = r"/install/[0-9]+\.[0-9]+\.[0-9]+/knowslink-[a-z0-9-]+\.(ps1|zip))$"
new_tail = r"/install/[0-9]+\.[0-9]+\.[0-9]+/(knowslink-setup\.(ps1|sh)|knowslink-(claude|codex)-plugin\.zip|knowslink-orca-linux\.tar\.gz))$"
assert old[1].endswith(old_tail) and new[1] == old[1][: -len(old_tail)] + new_tail, "the new relay rule must be the old one with only the /install tail changed to the five exact names"
live = open(live_path).read()
old_rule, new_rule = "path: '" + old[1] + "'", "path: '" + new[1] + "'"
assert live.count(old_rule) == 1 and new_rule not in live and live.count("service: http://mcp:8090") == 1, "live ingress must equal the OLD repo rules"
open(out_path, "w").write(live.replace(old_rule, new_rule))
print("candidate: only the relay path rule replaced (/install tail = five exact file names)")
PY
  echo "changed lines: $({ diff "$LIVE" "$CAND" || true; } | grep -c '^[<>]')"
  cf --version | head -1
  cf tunnel --config /w/config.candidate.yml ingress validate
  local path want got
  while read -r path want; do
    got=$(cf tunnel --config /w/config.candidate.yml ingress rule "https://link.knowslog.com$path" | grep -o 'service: .*' | tr -d '\r' || true)
    printf 'candidate %-48s %s\n' "$path" "$got"
    [ "$got" = "service: $want" ] || { echo "ERROR: candidate routes $path to '$got', want '$want'" >&2; return 1; }
  done <<'ROUTES'
/install/0.1.4/knowslink-setup.ps1 http://relay:8080
/install/0.1.4/knowslink-setup.sh http://relay:8080
/install/0.1.4/knowslink-claude-plugin.zip http://relay:8080
/install/0.1.4/knowslink-codex-plugin.zip http://relay:8080
/install/0.1.4/knowslink-orca-linux.tar.gz http://relay:8080
/install/0.1.3/knowslink-setup.ps1 http://relay:8080
/install/0.1.4/knowslink-other.zip http_status:404
/install/0.1.4/knowslink-setup.zip http_status:404
/install/0.1.4/knowslink-setup.tar.gz http_status:404
/install/0.1.4/knowslink-orca-linux.zip http_status:404
/install/0.1.4/knowslink-orca-linux.sh http_status:404
/install/0.1.4/evil.sh http_status:404
/install/0.1.4/ http_status:404
/install/0.1/knowslink-setup.sh http_status:404
/ http://relay:8080
/home/friends http://relay:8080
/v1/contacts http://relay:8080
/v1/text/send http://relay:8080
/mcp http://mcp:8090
/remote/oauth/token http://relay:8080
/web/api/home/friends/decision http://relay:8080
/mcp/x http_status:404
/owner http_status:404
/v1/agents http_status:404
/healthz http_status:404
ROUTES
}

# cloudflared restart plus the wait for its 4 tunnel connections (about 1-2 s without the tunnel).
restart_tunnel() {
  local t0 registered=0
  t0=$(date -u +%FT%TZ); echo "RESTART_BEGIN=$t0"
  docker restart knowslink-cloudflared-1 >/dev/null || return 1
  for _ in $(seq 30); do
    registered=$(docker logs --since "$t0" knowslink-cloudflared-1 2>&1 | grep -c 'Registered tunnel connection' || true)
    [ "$registered" -ge 4 ] && break; sleep 1
  done
  sleep 3
  echo "REGISTERED_CONNECTIONS=$registered"
  [ "$registered" -ge 4 ] || return 1
}
apply_ingress() {
  [ "$(sha256sum <"$LIVE")" = "$LIVE_SHA" ] || { echo "ERROR: live ingress changed since the preflight" >&2; return 1; }
  cp -p "$LIVE" "$BK" || return 1
  echo "ingress sha256 before: $(sha256sum <"$LIVE" | cut -d' ' -f1) candidate: $(sha256sum <"$CAND" | cut -d' ' -f1)"
  cat "$CAND" >"$LIVE" || return 1
  restart_tunnel || return 1
  echo "ingress sha256 after: $(sha256sum <"$LIVE" | cut -d' ' -f1) backup=$BK"
}
# Put the pre-change ingress file back when this run (or the rollback command, from this script's own backup) changed it.
revert_ingress() {
  [ -s "$BK" ] || return 0
  if ! cmp -s "$BK" "$LIVE"; then
    cat "$BK" >"$LIVE" || return 1
    restart_tunnel || return 1
    echo "ingress restored from $BK sha256=$(sha256sum <"$LIVE" | cut -d' ' -f1)"
  fi
}

# Install allowlist, $1 = local|public. The relay answers 404 for an allowed name whose version folder lacks it (0.1.3 has no Linux files yet) and for any other name;
# 0.1.3 stays served. 404 is rate limited (429), so only a few probes, each retried on 429.
install_checks() {
  python3 - "$1" <<'PY'
import http.client, sys, time
public = sys.argv[1] == "public"
def get(path):
    for _ in range(4):
        c = http.client.HTTPSConnection("link.knowslog.com", timeout=20) if public else http.client.HTTPConnection("127.0.0.1", 8080, timeout=20)
        c.request("GET", path)
        status = c.getresponse().status
        if status != 429:
            return status
        time.sleep(20)
    return 429
for path, want in (("/install/0.1.3/knowslink-setup.ps1", 200), ("/install/0.1.3/knowslink-setup.sh", 404), ("/install/0.1.3/knowslink-orca-linux.tar.gz", 404), ("/install/0.1.3/evil.sh", 404)):
    got = get(path)
    if got != want:
        raise SystemExit(f"verify failed: install {sys.argv[1]} {path}: {got}, want {want}")
    print(f"install {sys.argv[1]} {path} -> {got}")
PY
}

# The relay image back to the tag made before the deploy, then the old checkout. Each command ends in `|| return 1`: callers run it where errexit is off.
rollback_all() {
  local s
  for s in $SERVICES; do
    docker image inspect "$TAGS:ea47db7c-$s-rel014" >/dev/null || return 1
    docker tag "$TAGS:ea47db7c-$s-rel014" "knowslink-$s" || return 1
  done
  git -C "$D" checkout -q --detach "$OLD" || return 1
  # --no-deps: db migrations are identical in both commits, so migrate does not need to run again. mcp is never recreated.
  dc up -d --no-build --no-deps --wait relay </dev/null || return 1
  echo "relay_image=$(cont_img relay) mcp_image=$(cont_img mcp) head=$(git -C "$D" rev-parse HEAD)"
  # Same images as before the deploy (skipped if the saved files are gone): name id vs the name id saved then, container id vs the container id saved then.
  if [ -s "$W/relay-container.old" ]; then
    for s in $SERVICES; do
      [ "$(img_id "knowslink-$s")" = "$(cat "$W/$s-name.old")" ] || { echo "ERROR: knowslink-$s is not the pre-deploy image" >&2; return 1; }
    done
    [ "$(cont_img relay)" = "$(cat "$W/relay-container.old")" ] || { echo "ERROR: relay container does not run the pre-deploy image" >&2; return 1; }
    [ "$(docker inspect -f '{{.Id}} {{.State.StartedAt}}' knowslink-mcp-1)" = "$(cat "$W/mcp.old")" ] || { echo "ERROR: mcp was recreated or restarted" >&2; return 1; }
  fi
  $VERIFY local || return 1
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY skills local on || return 1
  $VERIFY webui local on || return 1
  events_unauth local 8090 || return 1
  install_checks local || return 1
  [ ! -s "$W/ingress.sha.old" ] || [ "$(sha256sum <"$LIVE")" = "$(cat "$W/ingress.sha.old")" ] || { echo "ERROR: live ingress is not the pre-deploy file" >&2; return 1; }
}

# What must not move: postgres, redis, mcp, cloudflared keep the same container and start time; the live ingress file keeps its bytes.
unmoved() {
  local s
  for s in postgres redis mcp cloudflared; do
    [ "$(docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1")" = "$(cat "$W/$s.old")" ] || { echo "ERROR: $s was recreated or restarted" >&2; return 1; }
  done
  [ "$(sha256sum <"$LIVE")" = "$LIVE_SHA" ] || { echo "ERROR: the live ingress file changed" >&2; return 1; }
}

# Everything after the switch. Each command ends in `|| return 1`: inside `if ! ...` errexit is off.
check_new() {
  $VERIFY local || return 1
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY mcp 8080 || return 1
  $VERIFY skills local on || return 1
  $VERIFY webui local on || return 1
  events_unauth local 8090 || return 1
  events_unauth local 8080 || return 1
  install_checks local || return 1
  docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -q 'web app=true' || { echo "ERROR: relay start line lacks web app=true" >&2; return 1; }
  [ "$(cont_img relay)" != "$(cat "$W/relay-container.old")" ] || { echo "ERROR: relay still runs the old image" >&2; return 1; }
  [ "$(img_id knowslink-relay)" != "$(cat "$W/relay-name.old")" ] || { echo "ERROR: knowslink-relay still is the old image" >&2; return 1; }
  # mcp keeps the very image it ran before (name id and container id).
  [ "$(cont_img mcp)" = "$(cat "$W/mcp-container.old")" ] || { echo "ERROR: mcp container image changed" >&2; return 1; }
  [ "$(img_id knowslink-mcp)" = "$(cat "$W/mcp-name.old")" ] || { echo "ERROR: knowslink-mcp changed" >&2; return 1; }
  [ "$(git -C "$D" rev-parse HEAD)" = "$NEW" ] || { echo "ERROR: checkout is not $NEW" >&2; return 1; }
  unmoved || return 1
}

# Public side, after the ingress switch: the new rule carries the same routes as before and the install names behave as the allowlist says.
check_public() {
  $VERIFY mcp-public || return 1
  $VERIFY skills public on || return 1
  $VERIFY public || return 1
  events_unauth public || return 1
  $VERIFY webui public on || return 1
  install_checks public || return 1
  [ "$(sha256sum <"$LIVE")" = "$(sha256sum <"$CAND")" ] || { echo "ERROR: live ingress is not the candidate" >&2; return 1; }
  for s in postgres redis mcp; do
    [ "$(docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1")" = "$(cat "$W/$s.old")" ] || { echo "ERROR: $s was recreated or restarted" >&2; return 1; }
  done
}

if [ "${1:-deploy}" = rollback ]; then
  mkdir -p -m 0700 "$W"; vfile
  CF_IMAGE=$(docker inspect -f '{{.Image}}' knowslink-cloudflared-1)
  revert_ingress
  rollback_all
  echo "rolled back: relay runs the image tagged $TAGS:ea47db7c-relay-rel014; checkout $OLD; ingress file restored if this deploy had changed it; mcp, postgres, redis and .env were not touched"
  exit 0
fi
[ "${1:-deploy}" = deploy ] || { echo "ERROR: usage: $0 [deploy|rollback]" >&2; exit 1; }

# 0. Preflight: nothing is changed except the new 0700 work directory.
[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD (D110 must be deployed first)" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
grep -qx 'KNOWSLINK_WEB_UI=1' "$STATE/.env" || { echo "ERROR: KNOWSLINK_WEB_UI is not 1 (the web app must stay on)" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_MCP_INTERNAL_SECRET=.' "$STATE/.env" || true)" = 1 ] || { echo "ERROR: expected one internal secret line" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" merge-base --is-ancestor "$OLD" "$NEW" || { echo "ERROR: $NEW is not a descendant of $OLD" >&2; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- db/migrations || { echo "ERROR: db/migrations differ; this script does not run migrations" >&2; exit 1; }
# The change list (everything outside .fullops/) must be exactly the reviewed one (17): relay allowlist and its test (2), the ingress rule and its check (2),
# the Linux installer template and the packager (2, not in any image), adapters version files and Orca host code (10, not in any image), docs (1).
# No mcp, db, compose, Dockerfile, go.mod, other deploy or web file. If origin/main moved on with other changes, this stops and the lead updates the list after a review.
expected='adapters/.claude-plugin/plugin.json
adapters/.codex-plugin/plugin.json
adapters/.cursor-plugin/plugin.json
adapters/.grok-plugin/plugin.json
adapters/README.md
adapters/manifest.json
adapters/src/mcp.ts
adapters/src/orca-host.ts
adapters/src/orca.test.ts
adapters/src/orca.ts
deploy/knowslink/tunnel/public-ingress.yml
docs/hosts.md
internal/relay/install_files.go
internal/relay/install_files_test.go
scripts/autosetup/knowslink-setup.sh
scripts/check_public_ingress.py
scripts/package_plugin.py'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- . ':(exclude).fullops' | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- mcp || { echo "ERROR: mcp/ differs; this script replaces relay only" >&2; exit 1; }
echo "change list matches (17 files: relay Go 2, ingress rule + check 2, installer + packager 2, adapters 10, docs 1); mcp, db, compose, Dockerfile, go.mod, web unchanged"
for c in relay mcp cloudflared postgres redis; do
  [ "$(docker inspect -f '{{.State.Status}}' "knowslink-$c-1")" = running ] || { echo "ERROR: knowslink-$c-1 is not running" >&2; exit 1; }
done
for s in relay mcp; do
  cfg_image=$(docker inspect -f '{{.Config.Image}}' "knowslink-$s-1")
  [ "$(norm "$cfg_image")" = "$(norm "knowslink-$s")" ] || { echo "ERROR: $s container is not from knowslink-$s (Config.Image=$cfg_image)" >&2; exit 1; }
done
echo "before: relay restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) relay_image=$(cont_img relay) mcp_image=$(cont_img mcp)"
# An existing rollback tag is never overwritten: it must already point at the image now under the name.
for s in $SERVICES; do
  if docker image inspect "$TAGS:ea47db7c-$s-rel014" >/dev/null 2>&1; then
    [ "$(img_id "$TAGS:ea47db7c-$s-rel014")" = "$(img_id "knowslink-$s")" ] || { echo "ERROR: $TAGS:ea47db7c-$s-rel014 exists and is a different image; remove it by hand if it is stale" >&2; exit 1; }
  fi
done
avail=$(df -BG --output=avail "$D" | tail -n 1 | tr -dc 0-9)
echo "disk_avail_gib=$avail $(free -m | awk '/^Mem:/ {print "mem_available_mib=" $7}')"
[ "$avail" -ge 5 ] || { echo "ERROR: need 5 GiB free for the Go and Rust build layers" >&2; exit 1; }
test ! -e "$W" || { echo "ERROR: work directory $W already exists" >&2; exit 1; }
mkdir -m 0700 "$W"
# Until the first change below, a failed preflight removes the work directory again so the script can simply be run again.
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2; rm -rf -- "$W"' ERR
test -r "$LIVE" || { echo "ERROR: live ingress $LIVE not readable" >&2; rm -rf -- "$W"; exit 1; }
CF_IMAGE=$(docker inspect -f '{{.Image}}' knowslink-cloudflared-1)
LIVE_SHA=$(sha256sum <"$LIVE")
printf '%s\n' "$LIVE_SHA" >"$W/ingress.sha.old"
for s in relay mcp; do cont_img "$s" >"$W/$s-container.old"; done
for s in $SERVICES mcp; do img_id "knowslink-$s" >"$W/$s-name.old"; done
for s in postgres redis mcp cloudflared; do docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1" >"$W/$s.old"; done
vfile
make_candidate
# Premise of D106 r2/D107 on the public side (read-only): the /v1/contacts list is routed and still needs a token; the internal path is not routed.
events_unauth public
state_check before >"$W/state.before"; grep -v '^--- state' "$W/state.before"

# 1. DB backup (prints size and sha256) and the rollback tag of the running relay image.
$BETA backup </dev/null
backup_stat
for s in $SERVICES; do
  docker tag "knowslink-$s" "$TAGS:ea47db7c-$s-rel014"
  [ "$(img_id "$TAGS:ea47db7c-$s-rel014")" = "$(cat "$W/$s-name.old")" ] || { echo "ERROR: rollback tag for $s does not match knowslink-$s" >&2; exit 1; }
  echo "rollback tag $TAGS:ea47db7c-$s-rel014 = $(img_id "$TAGS:ea47db7c-$s-rel014")"
done

# 2. Same steps as beta.sh deploy (history line, detached checkout, build, up, verify.py local), but for relay only: beta.sh `up` would also rebuild mcp.
#    The build runs on the server (web npm + Go, a few minutes without cache); a build failure leaves the old container running.
#    Any failure after the switch puts the old relay image back.
deploy_relay() {
  echo "$(date -u +%FT%TZ) $OLD -> $NEW" >>"$STATE/deploy-history.log"
  git -C "$D" checkout -q --detach "$NEW"
  dc build relay </dev/null
  dc up -d --no-build --no-deps --wait relay </dev/null
  $VERIFY local
}
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2
      echo "FAILED. If relay or /mcp misbehaves, put the old image back (checkout, image tag and checks): bash $0 rollback" >&2' ERR
$VERIFY skills local on
$VERIFY mcp 8090
SECONDS=0
if ! { deploy_relay && check_new && apply_ingress && check_public; }; then
  echo "ERROR: deploy, ingress or checks failed after $SECONDS s; putting the ingress file and the previous relay image back" >&2
  if revert_ingress && rollback_all; then
    # Rolled back: set the work directory aside so a corrected run can start clean.
    mv "$W" "$W.failed-$(date -u +%H%M%S)"
  else
    echo "ERROR: automatic rollback failed; run: bash $0 rollback" >&2
  fi
  exit 1
fi
echo "deploy and checks took $SECONDS s"
echo "relay_image=$(cont_img relay) mcp_image=$(cont_img mcp)"
$VERIFY redis
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true) mcp_error_lines=$(docker logs knowslink-mcp-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) cloudflared_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-cloudflared-1)"
echo "mcp_postgres_redis_unchanged=yes (same container id and start time as before); mcp image unchanged; cloudflared restarted once for the ingress rule"
echo "head=$(git -C "$D" rev-parse HEAD)"
docker ps --filter label=com.docker.compose.project=knowslink --format '{{.Names}} {{.Status}}'

# 3. Read-only state before/after. A failure from here on is a check failure, not a reason to roll back.
trap - ERR
state_check after >"$W/state.after"
if diff <(grep -v '^--- state' "$W/state.before") <(grep -v '^--- state' "$W/state.after") >"$W/state.diff"; then
  echo "state before/after: identical"
else
  echo "state before/after: differs (lines below; routine last_ok/count can move on their own)"; cat "$W/state.diff"
fi
echo "rollback if needed (relay image, checkout and ingress file; mcp, postgres, redis and .env stay): bash $0 rollback"
# rollback = ingress file from $BK + cloudflared restart; docker tag knowslink-rollback:ea47db7c-relay-rel014 -> knowslink-relay; git checkout $OLD;
# compose up -d --no-build --no-deps --wait relay; then the same local, mcp, Skills, web and Events checks.

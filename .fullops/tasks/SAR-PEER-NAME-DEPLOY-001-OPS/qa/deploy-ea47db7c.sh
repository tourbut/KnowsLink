#!/usr/bin/env bash
# SAR-PEER-NAME-DEPLOY-001-OPS: deploy the peer-name change (origin/main ea47db7c, 21 files outside .fullops/) on knowslink-relay-01 as shin.
# Premise: production runs 3cdab72a (D107: MCP Events). The script stops if HEAD is anything else.
# ONLY relay is rebuilt and replaced (the Go name rules + the embedded web dictionary). The mcp image and container are not touched: mcp/ is
# identical in both commits and the script proves it (diff of mcp/ is empty, mcp container id and start time are the same afterwards).
# No ingress change, no db migration (migrate is not run), postgres, redis, cloudflared, mcp and .env are not touched. relay restarts once (a few seconds);
# /mcp answers 502 for those seconds because the Rust shell cannot reach relay.
# Usage: bash deploy-ea47db7c.sh deploy <sha>   <sha> = the full 40-hex origin/main commit that holds this change (ea47db7c4ec802485f0df46f73d22ca61bc5c08c, or a
#                                              later commit that differs only under .fullops/)
#        bash deploy-ea47db7c.sh rollback       put the previous relay image and the old checkout back (also runs by itself if a check fails)
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=${2:-}
if [ "${1:-deploy}" = deploy ]; then
  case $NEW in *[!0-9a-f]* | "") echo "ERROR: usage: $0 deploy <40-hex sha>" >&2; exit 1 ;; esac
  [ ${#NEW} = 40 ] || { echo "ERROR: usage: $0 deploy <40-hex sha>" >&2; exit 1; }
fi
OLD=3cdab72a84ec2540e54203951d4fda9481cfcb4b
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
W=$STATE/peername001-ops-20261203
TAGS=knowslink-rollback
SERVICES="relay"
LIVE=$STATE/tunnel/config.yml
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

# The relay image back to the tag made before the deploy, then the old checkout. Each command ends in `|| return 1`: callers run it where errexit is off.
rollback_all() {
  local s
  for s in $SERVICES; do
    docker image inspect "$TAGS:3cdab72a-$s-peername001" >/dev/null || return 1
    docker tag "$TAGS:3cdab72a-$s-peername001" "knowslink-$s" || return 1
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
  docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -q 'web app=true' || { echo "ERROR: relay start line lacks web app=true" >&2; return 1; }
  [ "$(cont_img relay)" != "$(cat "$W/relay-container.old")" ] || { echo "ERROR: relay still runs the old image" >&2; return 1; }
  [ "$(img_id knowslink-relay)" != "$(cat "$W/relay-name.old")" ] || { echo "ERROR: knowslink-relay still is the old image" >&2; return 1; }
  # mcp keeps the very image it ran before (name id and container id).
  [ "$(cont_img mcp)" = "$(cat "$W/mcp-container.old")" ] || { echo "ERROR: mcp container image changed" >&2; return 1; }
  [ "$(img_id knowslink-mcp)" = "$(cat "$W/mcp-name.old")" ] || { echo "ERROR: knowslink-mcp changed" >&2; return 1; }
  [ "$(git -C "$D" rev-parse HEAD)" = "$NEW" ] || { echo "ERROR: checkout is not $NEW" >&2; return 1; }
  unmoved || return 1
}

# Public side. The ingress is not changed, so this proves the rules already live carry the new behavior.
check_public() {
  $VERIFY mcp-public || return 1
  $VERIFY skills public on || return 1
  $VERIFY public || return 1
  events_unauth public || return 1
  $VERIFY webui public on || return 1
}

if [ "${1:-deploy}" = rollback ]; then
  mkdir -p -m 0700 "$W"; vfile
  rollback_all
  echo "rolled back: relay runs the image tagged $TAGS:3cdab72a-relay-peername001; checkout $OLD; mcp, postgres, redis, ingress and .env were not touched"
  exit 0
fi
[ "${1:-deploy}" = deploy ] || { echo "ERROR: usage: $0 [deploy|rollback]" >&2; exit 1; }

# 0. Preflight: nothing is changed except the new 0700 work directory.
[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD (D107 must be deployed first)" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
grep -qx 'KNOWSLINK_WEB_UI=1' "$STATE/.env" || { echo "ERROR: KNOWSLINK_WEB_UI is not 1 (the web app must stay on)" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_MCP_INTERNAL_SECRET=.' "$STATE/.env" || true)" = 1 ] || { echo "ERROR: expected one internal secret line" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" merge-base --is-ancestor "$OLD" "$NEW" || { echo "ERROR: $NEW is not a descendant of $OLD" >&2; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- db/migrations || { echo "ERROR: db/migrations differ; this script does not run migrations" >&2; exit 1; }
# The change list (everything outside .fullops/) must be exactly the reviewed one: relay Go code and its tests (6), the web dictionary (1, built into the
# relay image), adapters (local plugin code, tests and the 0.1.2 version files, not in any image, 13), docs (1). No mcp, db, compose, Dockerfile, go.mod, deploy
# or ingress file. If origin/main moved on with other changes (the 0.1.3 version bump included), this stops and the lead updates the list after a review.
expected='adapters/.claude-plugin/plugin.json
adapters/.codex-plugin/plugin.json
adapters/.cursor-plugin/plugin.json
adapters/.grok-plugin/plugin.json
adapters/README.md
adapters/manifest.json
adapters/src/core.ts
adapters/src/inbox.test.ts
adapters/src/mcp.ts
adapters/src/orca-host.ts
adapters/src/orca.test.ts
adapters/src/orca.ts
adapters/src/text.ts
docs/hosts.md
internal/relay/human.go
internal/relay/human_test.go
internal/relay/i18n_en_human.go
internal/relay/protocol.go
internal/relay/remote_test.go
internal/relay/remote_tools.go
web/src/i18n/dict.json'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- . ':(exclude).fullops' | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- mcp || { echo "ERROR: mcp/ differs; this script replaces relay only" >&2; exit 1; }
echo "change list matches (21 files: relay Go 6, web dictionary 1, adapters 13, docs 1); mcp, db, compose, Dockerfile, go.mod, deploy, ingress unchanged"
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
  if docker image inspect "$TAGS:3cdab72a-$s-peername001" >/dev/null 2>&1; then
    [ "$(img_id "$TAGS:3cdab72a-$s-peername001")" = "$(img_id "knowslink-$s")" ] || { echo "ERROR: $TAGS:3cdab72a-$s-peername001 exists and is a different image; remove it by hand if it is stale" >&2; exit 1; }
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
LIVE_SHA=$(sha256sum <"$LIVE")
for s in relay mcp; do cont_img "$s" >"$W/$s-container.old"; done
for s in $SERVICES mcp; do img_id "knowslink-$s" >"$W/$s-name.old"; done
for s in postgres redis mcp cloudflared; do docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1" >"$W/$s.old"; done
vfile
# Premise of D106 r2/D107 on the public side (read-only): the /v1/contacts list is routed and still needs a token; the internal path is not routed.
events_unauth public
state_check before >"$W/state.before"; grep -v '^--- state' "$W/state.before"

# 1. DB backup (prints size and sha256) and the rollback tag of the running relay image.
$BETA backup </dev/null
backup_stat
for s in $SERVICES; do
  docker tag "knowslink-$s" "$TAGS:3cdab72a-$s-peername001"
  [ "$(img_id "$TAGS:3cdab72a-$s-peername001")" = "$(cat "$W/$s-name.old")" ] || { echo "ERROR: rollback tag for $s does not match knowslink-$s" >&2; exit 1; }
  echo "rollback tag $TAGS:3cdab72a-$s-peername001 = $(img_id "$TAGS:3cdab72a-$s-peername001")"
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
if ! { deploy_relay && check_new && check_public; }; then
  echo "ERROR: deploy or checks failed after $SECONDS s; putting the previous relay image back" >&2
  if rollback_all; then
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
echo "mcp_postgres_redis_cloudflared_unchanged=yes (same container id and start time as before); mcp image unchanged; ingress file unchanged"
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
echo "rollback if needed (relay only; mcp, postgres, redis, ingress and .env stay): bash $0 rollback"
# rollback = docker tag knowslink-rollback:3cdab72a-relay-peername001 -> knowslink-relay; git checkout $OLD;
# compose up -d --no-build --no-deps --wait relay; then the same local, mcp, Skills, web and Events checks.

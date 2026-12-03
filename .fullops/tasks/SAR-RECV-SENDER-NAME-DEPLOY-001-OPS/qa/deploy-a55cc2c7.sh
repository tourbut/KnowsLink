#!/usr/bin/env bash
# SAR-RECV-SENDER-NAME-DEPLOY-001-OPS: deploy a55cc2c7 (sender names on receive, status contacts, send by name) on knowslink-relay-01 as shin.
# relay and mcp images are rebuilt and replaced (beta.sh deploy: backup, checkout, `up --build relay mcp`, verify local). postgres, redis, cloudflared,
# ingress, db migrations and .env are not touched. relay restarts once (a few seconds), /mcp answers 502 while mcp is replaced.
# Usage: bash deploy-a55cc2c7.sh            deploy
#        bash deploy-a55cc2c7.sh rollback   put the previous relay, migrate and mcp images back (also runs by itself if the checks after the switch fail)
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
set -o errexit -o nounset -o pipefail -o errtrace
# Every unexpected stop names its line and command (command text only, never expanded values).
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=a55cc2c739176754d0eb3163f1ac69156eb1ed26
OLD=d54a108248f2abd5b58cc9f83d1bfc9ba8bc2067
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
W=$STATE/recvname001-ops-20261203
TAGS=knowslink-rollback
SERVICES="relay migrate mcp"
# Compare images by name, never by container .Image alone: on a containerd image store `docker inspect <container> .Image` is the config digest
# while `docker image inspect <name> .Id` is the manifest digest (different values). Each id is only compared with an id from the same command.
BETA="bash $D/deploy/knowslink/beta.sh"
VERIFY="python3 $W/verify.py"
umask 077

# Same project, files and variables as beta.sh dc().
dc() { (cd "$D" && KNOWSLINK_STATE_DIR=$STATE KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g) docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$STATE/.env" "$@"); }
img_id() { docker image inspect -f '{{.Id}}' "$1"; }
cont_img() { docker inspect -f '{{.Image}}' "knowslink-$1-1"; }
# verify.py of the target commit (deploy/ is unchanged from OLD, the change list checks it), copied once so a checkout move cannot change it under a running check.
vfile() { [ -s "$W/verify.py" ] || git -C "$D" show "$NEW:deploy/knowslink/verify.py" >"$W/verify.py"; }
# compose records Config.Image without the tag (knowslink-relay), so a name with no tag counts as :latest. Any other name or tag is refused.
norm() { case ${1##*/} in *[:@]*) echo "$1" ;; *) echo "$1:latest" ;; esac; }

# Unauthenticated GET /v1/contacts?names=1 must be 401 (the new names list sits behind the same token check). $1 = local|public
contacts_names() {
  python3 - "$1" <<'PY'
import http.client, sys
local = sys.argv[1] == "local"
c = (http.client.HTTPConnection("127.0.0.1", 8080, timeout=15) if local else http.client.HTTPSConnection("link.knowslog.com", timeout=15))
c.request("GET", "/v1/contacts?names=1")
status = c.getresponse().status
if status != 401:
    raise SystemExit(f"verify failed: /v1/contacts?names=1 {sys.argv[1]} without token: {status}")
print(f"contacts?names=1 {sys.argv[1]} no token -> 401")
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

# All three images back to the tags made before the deploy, then the old checkout. Each command ends in `|| return 1`: callers run it where errexit is off.
rollback_all() {
  local s
  for s in $SERVICES; do
    docker image inspect "$TAGS:d54a1082-$s-recvname001" >/dev/null || return 1
    docker tag "$TAGS:d54a1082-$s-recvname001" "knowslink-$s" || return 1
  done
  git -C "$D" checkout -q --detach "$OLD" || return 1
  # --no-deps: db migrations are identical in both commits, so migrate does not need to run again.
  dc up -d --no-build --no-deps --wait relay </dev/null || return 1
  dc up -d --no-build --no-deps --wait mcp </dev/null || return 1
  echo "relay_image=$(cont_img relay) mcp_image=$(cont_img mcp) head=$(git -C "$D" rev-parse HEAD)"
  # Same images as before the deploy (skipped if the saved files are gone): name id vs the name id saved then, container id vs the container id saved then.
  if [ -s "$W/relay-container.old" ] && [ -s "$W/mcp-container.old" ]; then
    for s in $SERVICES; do
      [ "$(img_id "knowslink-$s")" = "$(cat "$W/$s-name.old")" ] || { echo "ERROR: knowslink-$s is not the pre-deploy image" >&2; return 1; }
    done
    [ "$(cont_img relay)" = "$(cat "$W/relay-container.old")" ] || { echo "ERROR: relay container does not run the pre-deploy image" >&2; return 1; }
    [ "$(cont_img mcp)" = "$(cat "$W/mcp-container.old")" ] || { echo "ERROR: mcp container does not run the pre-deploy image" >&2; return 1; }
  fi
  $VERIFY local || return 1
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY skills local on || return 1
  $VERIFY webui local on || return 1
}

# Everything after the switch. Each command ends in `|| return 1`: inside `if ! ...` errexit is off.
check_new() {
  $VERIFY local || return 1
  contacts_names local || return 1
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY mcp 8080 || return 1
  $VERIFY skills local on || return 1
  $VERIFY webui local on || return 1
  docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -q 'web app=true' || { echo "ERROR: relay start line lacks web app=true" >&2; return 1; }
  local s
  for s in relay mcp; do
    [ "$(cont_img "$s")" != "$(cat "$W/$s-container.old")" ] || { echo "ERROR: $s still runs the old image" >&2; return 1; }
    [ "$(img_id "knowslink-$s")" != "$(cat "$W/$s-name.old")" ] || { echo "ERROR: knowslink-$s still is the old image" >&2; return 1; }
  done
  # What must not move: postgres, redis, cloudflared (ingress) keep the same container and start time.
  for s in postgres redis cloudflared; do
    [ "$(docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1")" = "$(cat "$W/$s.old")" ] || { echo "ERROR: $s was recreated or restarted" >&2; return 1; }
  done
  $VERIFY mcp-public || return 1
  $VERIFY skills public on || return 1
  $VERIFY public || return 1
  contacts_names public || return 1
  $VERIFY webui public on || return 1
}

if [ "${1:-deploy}" = rollback ]; then
  mkdir -p -m 0700 "$W"; vfile
  rollback_all
  echo "rolled back: relay, migrate and mcp run the images tagged $TAGS:d54a1082-*-recvname001; checkout $OLD; postgres, redis, ingress and .env were not touched"
  exit 0
fi
[ "${1:-deploy}" = deploy ] || { echo "ERROR: usage: $0 [deploy|rollback]" >&2; exit 1; }

# 0. Preflight: nothing is changed except the new 0700 work directory.
[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
grep -qx 'KNOWSLINK_WEB_UI=1' "$STATE/.env" || { echo "ERROR: KNOWSLINK_WEB_UI is not 1 (the web app must stay on)" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_MCP_INTERNAL_SECRET=.' "$STATE/.env" || true)" = 1 ] || { echo "ERROR: expected one internal secret line" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" merge-base --is-ancestor "$OLD" "$NEW" || { echo "ERROR: $NEW is not a descendant of $OLD" >&2; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- db/migrations || { echo "ERROR: db/migrations differ; this script does not run migrations" >&2; exit 1; }
# The change list (everything outside .fullops/) must be exactly the reviewed one: relay Go code and its tests, the mcp catalog text, adapters
# (local plugin code and tests, not in any image). No db, compose, Dockerfile, go.mod, web, deploy or ingress file.
expected='adapters/package-lock.json
adapters/package.json
adapters/src/codex-session.test.ts
adapters/src/connect-simple.test.ts
adapters/src/inbox.test.ts
adapters/src/mcp.test.ts
adapters/src/mcp.ts
adapters/src/orca-mcp.ts
adapters/src/orca.test.ts
adapters/src/orca.ts
adapters/src/public-check.ts
adapters/src/synthetic.ts
adapters/src/text.ts
adapters/src/trial-check.ts
internal/relay/http.go
internal/relay/human.go
internal/relay/integration_test.go
internal/relay/remote_mcp.go
internal/relay/remote_test.go
internal/relay/remote_tools.go
mcp/src/catalog.rs
mcp/testdata/catalog.json'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- . ':(exclude).fullops' | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
echo "change list matches (22 files: relay Go 4 + tests 3, mcp catalog 2, adapters 13); db, compose, Dockerfile, go.mod, web, deploy, ingress unchanged"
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
  if docker image inspect "$TAGS:d54a1082-$s-recvname001" >/dev/null 2>&1; then
    [ "$(img_id "$TAGS:d54a1082-$s-recvname001")" = "$(img_id "knowslink-$s")" ] || { echo "ERROR: $TAGS:d54a1082-$s-recvname001 exists and is a different image; remove it by hand if it is stale" >&2; exit 1; }
  fi
done
avail=$(df -BG --output=avail "$D" | tail -n 1 | tr -dc 0-9)
echo "disk_avail_gib=$avail $(free -m | awk '/^Mem:/ {print "mem_available_mib=" $7}')"
[ "$avail" -ge 5 ] || { echo "ERROR: need 5 GiB free for the Go and Rust build layers" >&2; exit 1; }
test ! -e "$W" || { echo "ERROR: work directory $W already exists" >&2; exit 1; }
mkdir -m 0700 "$W"
for s in relay mcp; do cont_img "$s" >"$W/$s-container.old"; done
for s in $SERVICES; do img_id "knowslink-$s" >"$W/$s-name.old"; done
for s in postgres redis cloudflared; do docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1" >"$W/$s.old"; done
vfile
state_check before >"$W/state.before"; grep -v '^--- state' "$W/state.before"

# 1. DB backup (beta.sh deploy below backs up again; this one prints size and sha256) and the rollback tags of the running images.
$BETA backup </dev/null
backup_stat
for s in $SERVICES; do
  docker tag "knowslink-$s" "$TAGS:d54a1082-$s-recvname001"
  [ "$(img_id "$TAGS:d54a1082-$s-recvname001")" = "$(cat "$W/$s-name.old")" ] || { echo "ERROR: rollback tag for $s does not match knowslink-$s" >&2; exit 1; }
  echo "rollback tag $TAGS:d54a1082-$s-recvname001 = $(img_id "$TAGS:d54a1082-$s-recvname001")"
done

# 2. beta.sh deploy NEW: refuses migration changes, backs up, checks out NEW, rebuilds relay (+migrate) and mcp, replaces them, runs verify.py local.
#    The build runs on the server (Go and Rust, a few minutes without cache); a build failure leaves the old containers running.
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2
      echo "FAILED. If relay or /mcp misbehaves, put the old images back (checkout, image tags and checks): bash $0 rollback" >&2' ERR
$VERIFY skills local on
$VERIFY mcp 8090
SECONDS=0
if ! { $BETA deploy "$NEW" </dev/null && backup_stat && check_new; }; then
  echo "ERROR: deploy or checks failed after $SECONDS s; putting the previous relay and mcp images back" >&2
  rollback_all || echo "ERROR: automatic rollback failed; run: bash $0 rollback" >&2
  exit 1
fi
echo "deploy and checks took $SECONDS s"
echo "relay_image=$(cont_img relay) mcp_image=$(cont_img mcp)"
$VERIFY redis
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true) mcp_error_lines=$(docker logs knowslink-mcp-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) cloudflared_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-cloudflared-1)"
echo "postgres_redis_cloudflared_unchanged=yes (same container id and start time as before)"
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
echo "rollback if needed (relay, migrate and mcp; postgres, redis, ingress and .env stay): bash $0 rollback"
# rollback = docker tag knowslink-rollback:d54a1082-{relay,migrate,mcp}-recvname001 -> knowslink-{relay,migrate,mcp}; git checkout $OLD;
# compose up -d --no-build --no-deps --wait relay, then mcp; then the same local, mcp and Skills checks.

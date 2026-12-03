#!/usr/bin/env bash
# SAR-MCP-SKILLS-DEPLOY-001-OPS: deploy d54a1082 (MCP Skills extension in the Rust mcp service) on knowslink-relay-01 as shin.
# Only the mcp container is rebuilt and replaced (compose --no-deps): relay, postgres, redis, cloudflared, ingress and .env are not touched.
# Usage: bash deploy-d54a1082-r3.sh            deploy
#        bash deploy-d54a1082-r3.sh rollback   put the previous mcp image back (also runs by itself if the checks after the switch fail)
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
set -o errexit -o nounset -o pipefail -o errtrace
# Every unexpected stop names its line and command (command text only, never expanded values).
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=d54a108248f2abd5b58cc9f83d1bfc9ba8bc2067
OLD=cb5ad3be5743013ad9079c0501aa0fac7c5a4920
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
W=$STATE/skills001-ops-20261203-r3
TAG=knowslink-rollback:cb5ad3be-mcp-skills001
# Compare images by name, never by container .Image alone: on a containerd image store `docker inspect <container> .Image` is the config digest
# while `docker image inspect <name> .Id` is the manifest digest (different values, and the first cannot be docker-tagged). Each id is only
# compared with an id from the same command, taken before and after.
IMG=knowslink-mcp:latest
BETA="bash $D/deploy/knowslink/beta.sh"
VERIFY="python3 $W/verify.py"
umask 077

# Same project, files and variables as beta.sh dc(); beta.sh up would also pass relay, which is not wanted here.
dc() { (cd "$D" && KNOWSLINK_STATE_DIR=$STATE KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g) docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$STATE/.env" "$@"); }
# verify.py of the target commit: the checkout may be the old one (rollback) and has no `skills` check.
img_id() { docker image inspect -f '{{.Id}}' "$1"; }
vfile() { [ -s "$W/verify.py" ] || git -C "$D" show "$NEW:deploy/knowslink/verify.py" >"$W/verify.py"; }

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

# mcp back to the image tagged before the switch. Each command ends in `|| return 1`: callers run it where errexit is off.
rollback_mcp() {
  docker image inspect "$TAG" >/dev/null || return 1
  docker tag "$TAG" "$IMG" || return 1
  git -C "$D" checkout -q --detach "$OLD" || return 1
  dc up -d --no-build --no-deps --wait mcp </dev/null || return 1
  echo "mcp_image=$(docker inspect -f '{{.Image}}' knowslink-mcp-1) head=$(git -C "$D" rev-parse HEAD)"
  # Same image as before the deploy: container id vs the container id saved then, name id vs the name id saved then (skipped if the files are gone).
  if [ -s "$W/mcp-container.old" ]; then
    [ "$(docker inspect -f '{{.Image}}' knowslink-mcp-1)" = "$(cat "$W/mcp-container.old")" ] || { echo "ERROR: mcp container does not run the pre-deploy image" >&2; return 1; }
    [ "$(img_id "$IMG")" = "$(cat "$W/mcp-name.old")" ] || { echo "ERROR: $IMG is not the pre-deploy image" >&2; return 1; }
  fi
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY skills local off || return 1
  $VERIFY local || return 1
}

# Everything after the switch. Each command ends in `|| return 1`: inside `if ! check_new` errexit is off.
check_new() {
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY mcp 8080 || return 1
  $VERIFY skills local on || return 1
  $VERIFY local || return 1
  $VERIFY webui local on || return 1
  [ "$(docker inspect -f '{{.Id}}' knowslink-relay-1)" = "$RELAY_ID" ] || { echo "ERROR: relay container was recreated" >&2; return 1; }
  [ "$(docker inspect -f '{{.State.StartedAt}}' knowslink-relay-1)" = "$RELAY_STARTED" ] || { echo "ERROR: relay restarted" >&2; return 1; }
  [ "$(docker inspect -f '{{.Image}}' knowslink-mcp-1)" != "$MCP_IMAGE" ] || { echo "ERROR: mcp still runs the old image" >&2; return 1; }
  [ "$(img_id "$IMG")" != "$MCP_NAME_ID" ] || { echo "ERROR: $IMG still is the old image" >&2; return 1; }
  $VERIFY mcp-public || return 1
  $VERIFY skills public on || return 1
  $VERIFY public || return 1
  $VERIFY webui public on || return 1
}

if [ "${1:-deploy}" = rollback ]; then
  mkdir -p -m 0700 "$W"; vfile
  rollback_mcp
  echo "rolled back: mcp runs the image tagged $TAG; checkout $OLD; relay and ingress were not touched"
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
# The change list (everything outside .fullops/) must be exactly this one: mcp Skills, its Go blackbox test (internal/ only holds a test file,
# so the relay image content is the same), verify.py. No db, compose, Dockerfile, go.mod, web or ingress file.
expected='deploy/knowslink/verify.py
internal/relay/mcp_blackbox_integration_test.go
mcp/Cargo.lock
mcp/Cargo.toml
mcp/Dockerfile
mcp/skills/knowslink/SKILL.md
mcp/src/catalog.rs
mcp/src/main.rs
mcp/src/shell.rs
mcp/src/shell_tests.rs
mcp/src/skills.rs'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- . ':(exclude).fullops' | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
echo "change list matches (11 files: mcp Skills, Go blackbox test, verify.py); db, compose, Dockerfile, go.mod, web, ingress unchanged"
for c in relay mcp cloudflared postgres redis; do
  [ "$(docker inspect -f '{{.State.Status}}' "knowslink-$c-1")" = running ] || { echo "ERROR: knowslink-$c-1 is not running" >&2; exit 1; }
done
RELAY_ID=$(docker inspect -f '{{.Id}}' knowslink-relay-1)
RELAY_STARTED=$(docker inspect -f '{{.State.StartedAt}}' knowslink-relay-1)
MCP_IMAGE=$(docker inspect -f '{{.Image}}' knowslink-mcp-1)
# The rollback tag comes from the image name compose uses; stop if the running mcp container was not started from that name.
# compose records Config.Image without the tag (knowslink-mcp), so a name with no tag counts as :latest. Any other name or tag stops here.
norm() { case ${1##*/} in *[:@]*) echo "$1" ;; *) echo "$1:latest" ;; esac; }
cfg_image=$(docker inspect -f '{{.Config.Image}}' knowslink-mcp-1)
[ "$(norm "$cfg_image")" = "$(norm "$IMG")" ] || { echo "ERROR: mcp container is not from $IMG (Config.Image=$cfg_image)" >&2; exit 1; }
MCP_NAME_ID=$(img_id "$IMG")
echo "before: relay restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) mcp_container_image=$MCP_IMAGE name_image=$MCP_NAME_ID"
# An existing rollback tag is never overwritten: it must already point at this image.
if docker image inspect "$TAG" >/dev/null 2>&1; then
  [ "$(img_id "$TAG")" = "$MCP_NAME_ID" ] || { echo "ERROR: $TAG already exists and is a different image; remove it by hand if it is stale" >&2; exit 1; }
fi
avail=$(df -BG --output=avail "$D" | tail -n 1 | tr -dc 0-9)
echo "disk_avail_gib=$avail $(free -m | awk '/^Mem:/ {print "mem_available_mib=" $7}')"
[ "$avail" -ge 5 ] || { echo "ERROR: need 5 GiB free for the Rust build layers" >&2; exit 1; }
test ! -e "$W" || { echo "ERROR: work directory $W already exists" >&2; exit 1; }
mkdir -m 0700 "$W"
printf '%s
' "$MCP_IMAGE" >"$W/mcp-container.old"; printf '%s
' "$MCP_NAME_ID" >"$W/mcp-name.old"
vfile
state_check before >"$W/state.before"; grep -v '^--- state' "$W/state.before"

# 1. DB backup (the DB is not touched by this deploy; the backup keeps the usual order) and the rollback tag of the running mcp image.
$BETA backup </dev/null
backup_stat
docker tag "$IMG" "$TAG"
[ "$(img_id "$TAG")" = "$MCP_NAME_ID" ] || { echo "ERROR: rollback tag does not match $IMG" >&2; exit 1; }
echo "rollback tag $TAG = $(img_id "$TAG")"

# 2. Checkout NEW, then the baseline on the still-running old image: no Skills, nothing else changed.
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2
      echo "FAILED. If /mcp misbehaves, put the old mcp back (checkout, image tag and checks): bash $0 rollback" >&2' ERR
echo "$(date -u +%FT%TZ) $OLD -> $NEW (mcp only)" >>"$STATE/deploy-history.log"
git -C "$D" checkout -q --detach "$NEW"
$VERIFY skills local off
$VERIFY mcp 8090

# 3. Build and replace only mcp (Rust build on the server, a few minutes without cache; /mcp answers 502 for a few seconds while the container is replaced).
time dc up -d --build --no-deps --wait mcp </dev/null
echo "mcp_image=$(docker inspect -f '{{.Image}}' knowslink-mcp-1) name_image=$(img_id "$IMG")"

# 4. Checks (local, mcp, public, Skills, web app still on). A failure puts the old image back at once.
if ! check_new; then
  echo "ERROR: checks failed after the switch; putting the previous mcp image back" >&2
  rollback_mcp || echo "ERROR: automatic rollback failed; run: bash $0 rollback" >&2
  exit 1
fi
$VERIFY redis
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true) mcp_error_lines=$(docker logs knowslink-mcp-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) cloudflared_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-cloudflared-1)"
echo "relay_unchanged=yes (same container id and start time as before)"
echo "head=$(git -C "$D" rev-parse HEAD)"
docker ps --filter label=com.docker.compose.project=knowslink --format '{{.Names}} {{.Status}}'

# 5. Read-only state before/after. A failure from here on is a check failure, not a reason to roll back.
trap - ERR
state_check after >"$W/state.after"
if diff <(grep -v '^--- state' "$W/state.before") <(grep -v '^--- state' "$W/state.after") >"$W/state.diff"; then
  echo "state before/after: identical"
else
  echo "state before/after: differs (lines below; routine last_ok/count can move on their own)"; cat "$W/state.diff"
fi
echo "rollback if needed (mcp only; relay, ingress and .env stay): bash $0 rollback"
# rollback = docker tag $TAG $IMG; git checkout $OLD; compose up -d --no-build --no-deps --wait mcp; then the same mcp and Skills-off checks.

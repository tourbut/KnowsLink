#!/usr/bin/env bash
# SAR-RECV-SENDER-NAME-DEPLOY-001-OPS r2: deploy sender names on receive, status contacts and send by name (a55cc2c7 + the public /v1/contacts ingress path) on knowslink-relay-01 as shin.
# r1 (D106) rolled itself back: the public ingress had no /v1/contacts list path, so /v1/contacts?names=1 answered 404 there. r2 adds that one path.
# relay and mcp images are rebuilt and replaced (beta.sh deploy: backup, checkout, `up --build relay mcp`, verify local), then the ingress rule is replaced
# (D103 way: candidate checked offline with the tunnel image, live file backed up, cloudflared restarted, public checks). postgres, redis, db migrations
# and .env are not touched. relay restarts once (a few seconds), /mcp answers 502 while mcp is replaced, the tunnel is down 1-2 s.
# Usage: bash deploy-a55cc2c7-r2.sh deploy <sha>   <sha> = the full 40-hex origin/main commit that holds this change (so the file hash stays fixed)
#        bash deploy-a55cc2c7-r2.sh rollback       put the previous relay, migrate and mcp images and the ingress file back (also runs by itself if a check fails)
# r1 leftovers (work directory, rollback tags -recvname001, backups) are left alone; r2 uses the suffix recvname002.
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
set -o errexit -o nounset -o pipefail -o errtrace
# Every unexpected stop names its line and command (command text only, never expanded values).
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=${2:-}
if [ "${1:-deploy}" = deploy ]; then
  case $NEW in *[!0-9a-f]* | "") echo "ERROR: usage: $0 deploy <40-hex sha>" >&2; exit 1 ;; esac
  [ ${#NEW} = 40 ] || { echo "ERROR: usage: $0 deploy <40-hex sha>" >&2; exit 1; }
fi
OLD=d54a108248f2abd5b58cc9f83d1bfc9ba8bc2067
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
W=$STATE/recvname002-ops-20261203
TAGS=knowslink-rollback
SERVICES="relay migrate mcp"
# Compare images by name, never by container .Image alone: on a containerd image store `docker inspect <container> .Image` is the config digest
# while `docker image inspect <name> .Id` is the manifest digest (different values). Each id is only compared with an id from the same command.
# No cloudflared binary on the host: candidate checks run the image of the running tunnel container, offline and read-only.
CF_IMAGE=
cf() { docker run --rm --network none --user "$(id -u):$(id -g)" -v "$W:/w:ro" "$CF_IMAGE" "$@"; }
LIVE=$STATE/tunnel/config.yml
CAND=$W/config.candidate.yml
BK=$W/config.yml.pre-recvname002
FRAG=deploy/knowslink/tunnel/public-ingress.yml
ingress_applied=0
BETA="bash $D/deploy/knowslink/beta.sh"
VERIFY="python3 $W/verify.py"
umask 077

# Same project, files and variables as beta.sh dc().
dc() { (cd "$D" && KNOWSLINK_STATE_DIR=$STATE KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g) docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$STATE/.env" "$@"); }
img_id() { docker image inspect -f '{{.Id}}' "$1"; }
cont_img() { docker inspect -f '{{.Image}}' "knowslink-$1-1"; }
# verify.py of the running commit (deploy/knowslink/verify.py is unchanged in the change list), copied once so a checkout move cannot change it under a running check.
vfile() { [ -s "$W/verify.py" ] || git -C "$D" show "$OLD:deploy/knowslink/verify.py" >"$W/verify.py"; }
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

# Candidate ingress: the live config with only the relay path rule replaced by the NEW repo rule. Read-only on live; uses git objects, so it runs before the
# checkout moves. Fails unless the live relay rule is exactly the OLD repo rule, /mcp is already routed, and the NEW rule is the OLD one plus /v1/contacts.
make_candidate() {
  python3 - "$LIVE" "$CAND" "$D" "$OLD" "$NEW" "$FRAG" <<'PY'
import re, subprocess, sys
live_path, out_path, repo, old_ref, new_ref, frag = sys.argv[1:]
show = lambda ref: subprocess.check_output(["git", "-C", repo, "show", f"{ref}:{frag}"], text=True)
paths = lambda ref: re.findall(r"^  path: '(.+)'$", show(ref), re.M)
old, new = paths(old_ref), paths(new_ref)
assert len(old) == 2 and len(new) == 2 and old[0] == new[0] == "^/mcp$" and old[1] != new[1], "unexpected ingress fragments: only the relay rule may change"
want = old[1].replace("|/v1/contacts/[a-z]", "|/v1/contacts|/v1/contacts/[a-z]")
assert want != old[1] and new[1] == want, "the new relay rule must be the old one plus the /v1/contacts list path and nothing else"
live = open(live_path).read()
old_rule, new_rule = "path: '" + old[1] + "'", "path: '" + new[1] + "'"
assert live.count(old_rule) == 1 and new_rule not in live and live.count("service: http://mcp:8090") == 1, "live ingress must equal the OLD repo rules"
open(out_path, "w").write(live.replace(old_rule, new_rule))
print("candidate: only the relay path rule replaced (adds /v1/contacts)")
PY
  echo "changed lines: $({ diff "$LIVE" "$CAND" || true; } | grep -c '^[<>]')"
  cf --version | head -1
  cf tunnel --config /w/config.candidate.yml ingress validate
  local path want got
  while read -r path want; do
    got=$(cf tunnel --config /w/config.candidate.yml ingress rule "https://link.knowslog.com$path" | grep -o 'service: .*' | tr -d '\r' || true)
    printf 'candidate %-28s %s\n' "$path" "$got"
    [ "$got" = "service: $want" ] || { echo "ERROR: candidate routes $path to '$got', want '$want'" >&2; return 1; }
  done <<'ROUTES'
/v1/contacts http://relay:8080
/v1/contacts?names=1 http://relay:8080
/v1/contacts/agent_a http://relay:8080
/v1/contacts/ http_status:404
/v1/contactsx http_status:404
/v1/contacts-all http_status:404
/V1/contacts http_status:404
/v1/contacts/Agent http_status:404
/v1/contacts/a/b http_status:404
/ http://relay:8080
/home/friends http://relay:8080
/web/api/home/friends/decision http://relay:8080
/v1/text/send http://relay:8080
/v1/receipts/00000000-0000-7000-8000-000000000001 http://relay:8080
/mcp http://mcp:8090
/remote/oauth/token http://relay:8080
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
  sha256sum "$LIVE" "$BK"
  ingress_applied=1
  cat "$CAND" >"$LIVE" || return 1
  restart_tunnel || return 1
  echo "ingress live_sha256=$(sha256sum <"$LIVE" | cut -c1-12) backup=$BK"
}
# Put the pre-change ingress file back when this run (or r2's own backup, for the rollback command) changed it.
revert_ingress() {
  [ -s "$BK" ] || return 0
  if ! cmp -s "$BK" "$LIVE"; then
    cat "$BK" >"$LIVE" || return 1
    restart_tunnel || return 1
    echo "ingress restored from $BK"
  fi
}

# All three images back to the tags made before the deploy, then the old checkout. Each command ends in `|| return 1`: callers run it where errexit is off.
rollback_all() {
  local s
  for s in $SERVICES; do
    docker image inspect "$TAGS:d54a1082-$s-recvname002" >/dev/null || return 1
    docker tag "$TAGS:d54a1082-$s-recvname002" "knowslink-$s" || return 1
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
  # What must not move yet: postgres, redis, cloudflared keep the same container and start time (cloudflared restarts only in the ingress step after this).
  for s in postgres redis cloudflared; do
    [ "$(docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1")" = "$(cat "$W/$s.old")" ] || { echo "ERROR: $s was recreated or restarted" >&2; return 1; }
  done
}

# After the ingress switch: public side, including the /v1/contacts list that r1 found blocked.
check_public() {
  $VERIFY mcp-public || return 1
  $VERIFY skills public on || return 1
  $VERIFY public || return 1
  contacts_names public || return 1
  $VERIFY webui public on || return 1
}

if [ "${1:-deploy}" = rollback ]; then
  mkdir -p -m 0700 "$W"; vfile
  revert_ingress
  rollback_all
  echo "rolled back: relay, migrate and mcp run the images tagged $TAGS:d54a1082-*-recvname002; checkout $OLD; ingress file restored if r2 had changed it; postgres, redis and .env were not touched"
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
# (local plugin code and tests, not in any image), plus r2's two files: the ingress fragment (one path added) and its check script. No db, compose,
# Dockerfile, go.mod or web file. If origin/main moved on with other changes, this stops and the lead updates the list after a review.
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
deploy/knowslink/tunnel/public-ingress.yml
internal/relay/http.go
internal/relay/human.go
internal/relay/integration_test.go
internal/relay/remote_mcp.go
internal/relay/remote_test.go
internal/relay/remote_tools.go
mcp/src/catalog.rs
mcp/testdata/catalog.json
scripts/check_public_ingress.py'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- . ':(exclude).fullops' | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
echo "change list matches (24 files: relay Go 4 + tests 3, mcp catalog 2, adapters 13, ingress fragment + its check 2); db, compose, Dockerfile, go.mod, web unchanged"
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
  if docker image inspect "$TAGS:d54a1082-$s-recvname002" >/dev/null 2>&1; then
    [ "$(img_id "$TAGS:d54a1082-$s-recvname002")" = "$(img_id "knowslink-$s")" ] || { echo "ERROR: $TAGS:d54a1082-$s-recvname002 exists and is a different image; remove it by hand if it is stale" >&2; exit 1; }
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
for s in relay mcp; do cont_img "$s" >"$W/$s-container.old"; done
for s in $SERVICES; do img_id "knowslink-$s" >"$W/$s-name.old"; done
for s in postgres redis cloudflared; do docker inspect -f '{{.Id}} {{.State.StartedAt}}' "knowslink-$s-1" >"$W/$s.old"; done
vfile
make_candidate
state_check before >"$W/state.before"; grep -v '^--- state' "$W/state.before"

# 1. DB backup (beta.sh deploy below backs up again; this one prints size and sha256) and the rollback tags of the running images.
$BETA backup </dev/null
backup_stat
for s in $SERVICES; do
  docker tag "knowslink-$s" "$TAGS:d54a1082-$s-recvname002"
  [ "$(img_id "$TAGS:d54a1082-$s-recvname002")" = "$(cat "$W/$s-name.old")" ] || { echo "ERROR: rollback tag for $s does not match knowslink-$s" >&2; exit 1; }
  echo "rollback tag $TAGS:d54a1082-$s-recvname002 = $(img_id "$TAGS:d54a1082-$s-recvname002")"
done

# 2. beta.sh deploy NEW: refuses migration changes, backs up, checks out NEW, rebuilds relay (+migrate) and mcp, replaces them, runs verify.py local.
#    The build runs on the server (Go and Rust, a few minutes without cache); a build failure leaves the old containers running.
#    Then the ingress switch and the public checks. Any failure puts the ingress file and the old images back.
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2
      echo "FAILED. If relay or /mcp misbehaves, put the old images back (checkout, image tags and checks): bash $0 rollback" >&2' ERR
$VERIFY skills local on
$VERIFY mcp 8090
SECONDS=0
if ! { $BETA deploy "$NEW" </dev/null && backup_stat && check_new && apply_ingress && check_public; }; then
  echo "ERROR: deploy, ingress or checks failed after $SECONDS s; putting the ingress file and the previous relay and mcp images back" >&2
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
echo "postgres_redis_unchanged=yes (same container id and start time as before); cloudflared restarted once for the ingress rule"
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
# rollback = docker tag knowslink-rollback:d54a1082-{relay,migrate,mcp}-recvname002 -> knowslink-{relay,migrate,mcp}; git checkout $OLD;
# compose up -d --no-build --no-deps --wait relay, then mcp; then the same local, mcp and Skills checks.

#!/usr/bin/env bash
# SAR-WEB-ASTRYX-DEPLOY-001-OPS: deploy cb5ad3be (Astryx web app embedded in relay, switched by KNOWSLINK_WEB_UI) on knowslink-relay-01 as shin.
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
# Order: preflight (nothing changed) -> backup + rollback tags -> relay deploy with the web app still OFF (beta.sh deploy, Node stage included)
#        -> ingress (/assets and /web/api rules; own backup, restored automatically on failure) -> .env backup + KNOWSLINK_WEB_UI=1 -> relay restart
#        -> checks (local, public, mcp, web app) -> state before/after. If the checks after the switch fail, the switch is turned off again at once.
set -o errexit -o nounset -o pipefail -o errtrace
# Every unexpected stop names its line and command (command text only, never expanded values).
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=cb5ad3be5743013ad9079c0501aa0fac7c5a4920
OLD=20513fa515d47d3f4d4f492ab233fb8948221fc4
D=/home/shin/deploy/knowslink
STATE=/home/shin/deploy/knowslink-state
W=$STATE/webui001-ops-20261202
# No cloudflared binary on the host: candidate checks run the image of the running tunnel container, offline and read-only.
CF_IMAGE=
cf() { docker run --rm --network none --user "$(id -u):$(id -g)" -v "$W:/w:ro" "$CF_IMAGE" "$@"; }
LIVE=$STATE/tunnel/config.yml
CAND=$W/config.candidate.yml
BK=$W/config.yml.pre-webui001
ENVBK=$W/env.pre-webui001
FRAG=deploy/knowslink/tunnel/public-ingress.yml
BETA="bash $D/deploy/knowslink/beta.sh"
VERIFY="python3 $D/deploy/knowslink/verify.py"
umask 077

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

# KNOWSLINK_WEB_UI=$1 (0|1): every other .env line stays byte for byte; the new file is 0600 and replaces the old one in one rename.
set_ui() {
  local tmp
  tmp=$(mktemp "$STATE/.env.XXXXXX")
  { grep -v '^KNOWSLINK_WEB_UI=' "$STATE/.env" || true; printf 'KNOWSLINK_WEB_UI=%s\n' "$1"; } >"$tmp"
  chmod 0600 "$tmp"
  mv -f "$tmp" "$STATE/.env"
}
env_stat() { echo "env mode=$(stat -c %a "$STATE/.env") bytes=$(stat -c %s "$STATE/.env") lines=$(wc -l <"$STATE/.env") web_ui_lines=$(grep -c '^KNOWSLINK_WEB_UI=' "$STATE/.env" || true) web_ui_is_1=$(grep -qx 'KNOWSLINK_WEB_UI=1' "$STATE/.env" && echo yes || echo no)"; }

# Candidate ingress: the live config with only the relay path rule replaced by the new repo rule (adds /assets/ and /web/api/). Read-only on live;
# uses git objects, so it runs before the checkout moves. Fails unless the live relay rule is exactly the OLD repo rule and /mcp is already routed.
make_candidate() {
  python3 - "$LIVE" "$CAND" "$D" "$OLD" "$NEW" "$FRAG" <<'PY'
import re, subprocess, sys
live_path, out_path, repo, old_ref, new_ref, frag = sys.argv[1:]
show = lambda ref: subprocess.check_output(["git", "-C", repo, "show", f"{ref}:{frag}"], text=True)
paths = lambda ref: re.findall(r"^  path: '(.+)'$", show(ref), re.M)
old, new = paths(old_ref), paths(new_ref)
assert len(old) == 2 and len(new) == 2 and old[0] == new[0] == "^/mcp$" and old[1] != new[1], "unexpected ingress fragments: only the relay rule may change"
live = open(live_path).read()
old_rule, new_rule = "path: '" + old[1] + "'", "path: '" + new[1] + "'"
assert live.count(old_rule) == 1 and new_rule not in live and live.count("service: http://mcp:8090") == 1, "live ingress must equal the OLD repo rules"
open(out_path, "w").write(live.replace(old_rule, new_rule))
print("candidate: only the relay path rule replaced")
PY
  echo "changed lines: $({ diff "$LIVE" "$CAND" || true; } | grep -c '^[<>]')"
  cf --version | head -1
  cf tunnel --config /w/config.candidate.yml ingress validate
  local path want got
  while read -r path want; do
    got=$(cf tunnel --config /w/config.candidate.yml ingress rule "https://link.knowslog.com$path" | grep -o 'service: .*' | tr -d '\r' || true)
    printf 'candidate %-45s %s\n' "$path" "$got"
    [ "$got" = "service: $want" ] || { echo "ERROR: candidate routes $path to '$got', want '$want'" >&2; return 1; }
  done <<'ROUTES'
/ http://relay:8080
/assets/index-DIHz9_Xo.js http://relay:8080
/assets/rolldown-runtime-Dl_DZoUm.js http://relay:8080
/assets/index-B6U9Vkbt.css http://relay:8080
/web/api/ http://relay:8080
/web/api/lang/ko http://relay:8080
/web/api/auth/start http://relay:8080
/web/api/home/friends/decision http://relay:8080
/home/friends http://relay:8080
/mcp http://mcp:8090
/remote/oauth/token http://relay:8080
/mcp/x http_status:404
/assets/ http_status:404
/assets/x.html http_status:404
/assets/index-DIHz9_Xo.js.map http_status:404
/web/api http_status:404
/web/api/unknown http_status:404
/web/api/owner http_status:404
/web/api/auth/google/callback http_status:404
/healthz http_status:404
/owner http_status:404
ROUTES
}

# Everything after the switch is on. Each command ends in `|| return 1`: inside `if ! check_on` errexit is off.
check_on() {
  $BETA up </dev/null || return 1
  $VERIFY local || return 1
  $VERIFY mcp-network || return 1
  $VERIFY mcp 8090 || return 1
  $VERIFY mcp 8080 || return 1
  $VERIFY webui local on || return 1
  docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -q 'web app=true' || { echo "ERROR: relay start line lacks web app=true" >&2; return 1; }
  $VERIFY mcp-public || return 1
  $VERIFY public || return 1
  $VERIFY webui public on || return 1
  [ "$(docker logs knowslink-relay-1 2>&1 | grep -c 'web ui disabled' || true)" = 0 ] || { echo "ERROR: relay logged 'web ui disabled'" >&2; return 1; }
}

# 0. Preflight: nothing is changed except the new 0700 work directory.
[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_SEAL_KEY=' "$STATE/.env")" = 1 ] || { echo "ERROR: expected one seal key line" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_WEB_UI=' "$STATE/.env" || true)" -le 1 ] || { echo "ERROR: expected at most one KNOWSLINK_WEB_UI line" >&2; exit 1; }
! grep -qx 'KNOWSLINK_WEB_UI=1' "$STATE/.env" || { echo "ERROR: KNOWSLINK_WEB_UI is already 1" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" merge-base --is-ancestor "$OLD" "$NEW" || { echo "ERROR: $NEW is not a descendant of $OLD" >&2; exit 1; }
# The infra change list must be exactly this one: no migration, no Go dependency or mcp change; the Node build stage, the env line, the ingress rule and the checks.
expected='.dockerignore
Dockerfile
compose.yaml
deploy/knowslink/tunnel/public-ingress.yml
deploy/knowslink/verify.py
web/embed.go
web/index.html
web/noembed.go
web/package-lock.json
web/package.json
web/vite.config.js'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- compose.yaml Dockerfile .dockerignore db deploy go.mod go.sum mcp tunnel web/embed.go web/noembed.go web/package.json web/package-lock.json web/vite.config.js web/index.html | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: infra change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
echo "infra change list matches (11 files: Node build stage, env line, ingress rule, verify); db, go.mod, go.sum, mcp unchanged"
for c in relay mcp cloudflared postgres redis; do
  [ "$(docker inspect -f '{{.State.Status}}' "knowslink-$c-1")" = running ] || { echo "ERROR: knowslink-$c-1 is not running" >&2; exit 1; }
done
MCP_STARTED=$(docker inspect -f '{{.State.StartedAt}}' knowslink-mcp-1)
echo "before: relay restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) mcp_started=$MCP_STARTED"
avail=$(df -BG --output=avail "$D" | tail -n 1 | tr -dc 0-9)
echo "disk_avail_gib=$avail $(free -m | awk '/^Mem:/ {print "mem_available_mib=" $7}')"
[ "$avail" -ge 5 ] || { echo "ERROR: need 5 GiB free for the Node and Go build layers" >&2; exit 1; }
test ! -e "$W" || { echo "ERROR: work directory $W already exists" >&2; exit 1; }
mkdir -m 0700 "$W"
test -r "$LIVE" || { echo "ERROR: live ingress $LIVE not readable" >&2; exit 1; }
CF_IMAGE=$(docker inspect -f '{{.Image}}' knowslink-cloudflared-1)
LIVE_SHA=$(sha256sum <"$LIVE")
make_candidate
env_stat
state_check before >"$W/state.before"; grep -v '^--- state' "$W/state.before"

# 1. DB backup and rollback tags (before the build replaces the images).
$BETA backup </dev/null
backup_stat
for name in relay migrate; do
  tag="knowslink-rollback:20513fa5-$name-webui001"
  docker tag "knowslink-$name" "$tag"
  docker image inspect -f "$tag {{.Id}}" "$tag"
done

# 2. Relay with the web app built in but still OFF: beta.sh deploy refuses migration changes, backs up again, checks out NEW,
#    rebuilds (Node stage first, a few minutes on the first run) and runs verify.py local. The pages are the old templates here.
ingress_applied=0
ui_on=0
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2
      echo "FAILED. Roll back on the server, in this order, only the steps that apply:" >&2
      [ "$ui_on" = 1 ] && echo "  1) sed -i \"s/^KNOWSLINK_WEB_UI=.*/KNOWSLINK_WEB_UI=0/\" $STATE/.env && $BETA up" >&2
      [ "$ingress_applied" = 1 ] && echo "  2) cp -p $BK $LIVE && docker restart knowslink-cloudflared-1" >&2
      echo "  3) only if the relay image itself must go back: $BETA deploy $OLD" >&2' ERR
time $BETA deploy "$NEW" </dev/null
backup_stat
$VERIFY webui local off
docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -o 'web app=[a-z]*'
echo "relay_image=$(docker inspect -f '{{.Image}}' knowslink-relay-1)"

# 3. Ingress: the live file is replaced by the checked candidate and cloudflared restarted (about 1-2 s without the tunnel).
#    Any failure here restores the backup at once; with the app still off the new paths answer 404 from relay.
[ "$(sha256sum <"$LIVE")" = "$LIVE_SHA" ] || { echo "ERROR: live ingress changed since the preflight" >&2; exit 1; }
cp -p "$LIVE" "$BK"
sha256sum "$LIVE" "$BK"
ingress_applied=1
cat "$CAND" >"$LIVE"
t0=$(date -u +%FT%TZ); echo "RESTART_BEGIN=$t0"
docker restart knowslink-cloudflared-1 >/dev/null
registered=0
for _ in $(seq 30); do
  registered=$(docker logs --since "$t0" knowslink-cloudflared-1 2>&1 | grep -c 'Registered tunnel connection' || true)
  [ "$registered" -ge 4 ] && break; sleep 1
done
sleep 3
echo "REGISTERED_CONNECTIONS=$registered"
if [ "$registered" -lt 4 ] || ! $VERIFY mcp-public || ! $VERIFY webui public off; then
  cat "$BK" >"$LIVE"; docker restart knowslink-cloudflared-1 >/dev/null || true
  echo "ERROR: tunnel or public check failed; ingress restored from $BK (relay and mcp unchanged)" >&2
  exit 1
fi
echo "ingress live_sha256=$(sha256sum <"$LIVE" | cut -c1-12) backup=$BK"

# 4. Switch: .env backup, KNOWSLINK_WEB_UI=1 (added or replaced, 0600), relay restart through beta.sh up, then every check.
cp -p "$STATE/.env" "$ENVBK"
set_ui 1
ui_on=1
env_stat
if ! check_on; then
  set_ui 0
  $BETA up </dev/null || true
  $VERIFY webui local off || true
  echo "ERROR: checks failed after the switch; KNOWSLINK_WEB_UI set back to 0 and relay restarted (ingress stays: harmless with the app off)" >&2
  exit 1
fi
docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -o -E 'internal mcp listener=[a-z]*|web app=[a-z]*'
$VERIFY redis
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true) mcp_error_lines=$(docker logs knowslink-mcp-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) cloudflared_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-cloudflared-1)"
echo "mcp_started_unchanged=$([ "$(docker inspect -f '{{.State.StartedAt}}' knowslink-mcp-1)" = "$MCP_STARTED" ] && echo yes || echo no) (no = compose recreated mcp with relay; its image is unchanged)"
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
echo "rollback if needed (in this order):"
echo "  1) web UI off, relay restart: sed -i 's/^KNOWSLINK_WEB_UI=.*/KNOWSLINK_WEB_UI=0/' $STATE/.env && $BETA up"
echo "  2) only if ingress must go back: cp -p $BK $LIVE && docker restart knowslink-cloudflared-1"
echo "  3) only if the relay image must go back: $BETA deploy $OLD"
# Rollback (on the server, run as shin, in this order). Step 1 returns the template pages with the same image; the ingress rules for /assets and /web/api
# stay and are harmless then (relay answers 404). env.pre-webui001 in the work directory is the pre-change .env copy.

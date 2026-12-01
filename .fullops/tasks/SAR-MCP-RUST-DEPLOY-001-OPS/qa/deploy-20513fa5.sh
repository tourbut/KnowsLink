#!/usr/bin/env bash
# SAR-MCP-RUST-DEPLOY-001-OPS: deploy 20513fa5 (Rust /mcp service + relay internal listener) on knowslink-relay-01 as shin, then read-only state check.
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
# Order: preflight (nothing changed) -> secret -> backup + rollback tags -> relay (beta.sh deploy) -> mcp (beta.sh up) -> local checks
#        -> ingress (own backup, restored automatically if the tunnel or the public /mcp check fails) -> public checks -> state.
set -o errexit -o nounset -o pipefail -o errtrace
# Every unexpected stop names its line and command (command text only, never expanded values).
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
NEW=20513fa515d47d3f4d4f492ab233fb8948221fc4
OLD=a377884880fac569f66bca971140d7253fef0e0e
D=/home/shin/deploy/knowslink
STATE=/home/shin/deploy/knowslink-state
W=$STATE/mcprust001-ops-20261202
# No cloudflared binary on the host: candidate checks run the image of the running tunnel container, offline and read-only.
CF_IMAGE=
cf() { docker run --rm --network none --user "$(id -u):$(id -g)" -v "$W:/w:ro" "$CF_IMAGE" "$@"; }
LIVE=$STATE/tunnel/config.yml
CAND=$W/config.candidate.yml
BK=$W/config.yml.pre-mcprust001
FRAG=deploy/knowslink/tunnel/public-ingress.yml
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

# Candidate ingress: the live config with only the /mcp rule inserted before the relay rule. Read-only on live; uses git objects,
# so it runs before the checkout moves. Fails unless the live relay rule is exactly the OLD repo rule.
make_candidate() {
  python3 - "$LIVE" "$CAND" "$D" "$OLD" "$NEW" "$FRAG" <<'PY'
import re, subprocess, sys
live_path, out_path, repo, old_ref, new_ref, frag = sys.argv[1:]
show = lambda ref: subprocess.check_output(["git", "-C", repo, "show", f"{ref}:{frag}"], text=True)
old = re.findall(r"^  path: '(.+)'$", show(old_ref), re.M)
new = re.findall(r"^  path: '(.+)'$", show(new_ref), re.M)
assert len(old) == 1 and new == ["^/mcp$", old[0]], "unexpected ingress fragments: the relay rule must be unchanged and /mcp added first"
rules = re.split(r"(?m)^(?=- hostname:)", show(new_ref))[1:]
assert len(rules) == 2 and "service: http://mcp:8090" in rules[0], "mcp rule not found in the new fragment"
live = open(live_path).read()
relay = "path: '" + old[0] + "'"
assert live.count(relay) == 1 and "http://mcp:8090" not in live, "live relay rule must equal the OLD repo rule and mcp must not be present yet"
at = live.index(relay)
start = live.rindex("  - hostname:", 0, at)
assert live[start:at] == "  - hostname: link.knowslog.com\n    ", "unexpected rule head in live config"
open(out_path, "w").write(live[:start] + "".join("  " + line + "\n" for line in rules[0].splitlines()) + live[start:])
print("candidate: only the /mcp rule inserted before the relay rule")
PY
  echo "changed lines: $({ diff "$LIVE" "$CAND" || true; } | grep -c '^[<>]')"
  cf --version | head -1
  cf tunnel --config /w/config.candidate.yml ingress validate
  for path in /mcp /mcp/x /.well-known/oauth-protected-resource/mcp /remote/oauth/token / /v1/text/pull /healthz /owner; do
    printf 'candidate %-45s ' "$path"
    cf tunnel --config /w/config.candidate.yml ingress rule "https://link.knowslog.com$path" | grep -E 'Matched rule|service:' | tr '\n\t' '  '; echo
  done
  [ "$(cf tunnel --config /w/config.candidate.yml ingress rule https://link.knowslog.com/mcp | grep -c 'http://mcp:8090')" = 1 ] || { echo "ERROR: candidate does not send /mcp to mcp" >&2; return 1; }
  [ "$(cf tunnel --config /w/config.candidate.yml ingress rule https://link.knowslog.com/mcp/x | grep -c 'http://mcp:8090' || true)" = 0 ] || { echo "ERROR: candidate sends /mcp/x to mcp" >&2; return 1; }
  [ "$(cf tunnel --config /w/config.candidate.yml ingress rule https://link.knowslog.com/.well-known/oauth-protected-resource/mcp | grep -c 'http://relay:8080')" = 1 ] || { echo "ERROR: candidate does not keep .well-known on relay" >&2; return 1; }
}

# 0. Preflight: nothing is changed except the new 0700 work directory.
[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_SEAL_KEY=' "$STATE/.env")" = 1 ] || { echo "ERROR: expected one seal key line" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" merge-base --is-ancestor "$OLD" "$NEW" || { echo "ERROR: $NEW is not a descendant of $OLD" >&2; exit 1; }
# The infra change list must be exactly this one: no migration, no Go dependency or Dockerfile change; compose, deploy tools and the new mcp tree.
expected='compose.yaml
deploy/knowslink/beta.sh
deploy/knowslink/compose.ops.yaml
deploy/knowslink/test_public_config.sh
deploy/knowslink/tunnel/public-ingress.yml
deploy/knowslink/verify.py
mcp/.dockerignore
mcp/Cargo.lock
mcp/Cargo.toml
mcp/Dockerfile
mcp/rust-toolchain.toml
mcp/src/catalog.rs
mcp/src/json.rs
mcp/src/main.rs
mcp/src/shell.rs
mcp/src/shell_tests.rs
mcp/testdata/catalog.json'
actual=$(git -C "$D" diff --name-only "$OLD" "$NEW" -- compose.yaml Dockerfile db deploy go.mod go.sum mcp tunnel | LC_ALL=C sort)
[ "$actual" = "$expected" ] || { echo "ERROR: infra change list differs from the reviewed one:" >&2; diff <(echo "$expected") <(echo "$actual") >&2 || true; exit 1; }
echo "infra change list matches (17 files: compose, deploy tools, mcp tree); db/Dockerfile/go.mod/go.sum unchanged"
! docker inspect knowslink-mcp-1 >/dev/null 2>&1 || { echo "ERROR: knowslink-mcp-1 already exists" >&2; exit 1; }
avail=$(df -BG --output=avail "$D" | tail -n 1 | tr -dc 0-9)
echo "disk_avail_gib=$avail $(free -m | awk '/^Mem:/ {print "mem_available_mib=" $7}')"
[ "$avail" -ge 5 ] || { echo "ERROR: need 5 GiB free for the Rust build image and cache" >&2; exit 1; }
test ! -e "$W" || { echo "ERROR: work directory $W already exists" >&2; exit 1; }
mkdir -m 0700 "$W"
test -r "$LIVE" || { echo "ERROR: live ingress $LIVE not readable" >&2; exit 1; }
docker inspect -f 'cloudflared {{.State.Status}} restarts={{.RestartCount}}' knowslink-cloudflared-1
CF_IMAGE=$(docker inspect -f '{{.Image}}' knowslink-cloudflared-1)
LIVE_SHA=$(sha256sum <"$LIVE")
make_candidate
stat -c 'env mode=%a bytes=%s' "$STATE/.env"
state_check before

# 1. Secret: created on the server only when absent, appended 0600; an existing one stays. Only the line count and length are printed.
n=$(grep -c '^KNOWSLINK_MCP_INTERNAL_SECRET=' "$STATE/.env" || true)
if [ "$n" = 0 ]; then
  cp -p "$STATE/.env" "$W/env.pre-mcprust001"
  [ -z "$(tail -c 1 "$STATE/.env")" ] || echo >>"$STATE/.env"
  printf 'KNOWSLINK_MCP_INTERNAL_SECRET=%s\n' "$(openssl rand -hex 32)" >>"$STATE/.env"
elif [ "$n" != 1 ]; then echo "ERROR: expected at most one internal secret line" >&2; exit 1; fi
len=$(grep '^KNOWSLINK_MCP_INTERNAL_SECRET=' "$STATE/.env" | cut -d= -f2- | tr -d '\n' | wc -c)
[ "$len" -ge 32 ] || { echo "ERROR: internal secret shorter than 32 characters" >&2; exit 1; }
echo "mcp_secret_lines=1 length=$len created=$([ "$n" = 0 ] && echo yes || echo no)"
stat -c 'env mode=%a bytes=%s' "$STATE/.env"

# 2. DB backup and rollback tags (before the build replaces the images).
bash "$D/deploy/knowslink/beta.sh" backup </dev/null
backup_stat
for name in relay migrate; do
  tag="knowslink-rollback:a3778848-$name-mcprust001"
  docker tag "knowslink-$name" "$tag"
  docker image inspect -f "$tag {{.Id}}" "$tag"
done

# 3. Relay: beta.sh deploy refuses migration changes, backs up again, checks out NEW, rebuilds relay and runs verify.py local.
#    The running beta.sh is still the OLD one, so only relay comes up here (with the internal listener); mcp follows from the NEW beta.sh.
ingress_applied=0
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2
      echo "FAILED. Roll back on the server, in this order:" >&2
      [ "$ingress_applied" = 1 ] && echo "  1) cp -p $BK $LIVE && docker restart knowslink-cloudflared-1" >&2
      echo "  2) docker stop knowslink-mcp-1" >&2
      echo "  3) only if relay itself must go back: bash $D/deploy/knowslink/beta.sh deploy $OLD" >&2' ERR
bash "$D/deploy/knowslink/beta.sh" deploy "$NEW" </dev/null
backup_stat
docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -o 'internal mcp listener=[a-z]*'

# 4. mcp: the NEW beta.sh builds and starts it (waits for healthy). Direct checks on the loopback port, before any traffic is routed.
time bash "$D/deploy/knowslink/beta.sh" up </dev/null
python3 "$D/deploy/knowslink/verify.py" local
python3 "$D/deploy/knowslink/verify.py" mcp-network
python3 "$D/deploy/knowslink/verify.py" mcp 8080
python3 "$D/deploy/knowslink/verify.py" mcp 8090
echo "mcp_image=$(docker inspect -f '{{.Image}}' knowslink-mcp-1) user=$(docker inspect -f '{{.Config.User}}' knowslink-mcp-1)"

# 5. Ingress: the live file is replaced by the checked candidate and cloudflared restarted (about 1-2 s without the tunnel).
#    Any failure here restores the backup at once; relay keeps answering /mcp itself either way.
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
if [ "$registered" -lt 4 ] || ! python3 "$D/deploy/knowslink/verify.py" mcp-public; then
  cat "$BK" >"$LIVE"; docker restart knowslink-cloudflared-1 >/dev/null || true
  echo "ERROR: tunnel or public /mcp check failed; ingress restored from $BK (mcp left running, unrouted)" >&2
  exit 1
fi
echo "ingress live_sha256=$(sha256sum <"$LIVE" | cut -c1-12) backup=$BK"

# 6. Verify.
python3 "$D/deploy/knowslink/verify.py" public
python3 "$D/deploy/knowslink/verify.py" redis
docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1 | grep -o 'internal mcp listener=[a-z]*'
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true) mcp_error_lines=$(docker logs knowslink-mcp-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1) mcp_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-mcp-1) cloudflared_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-cloudflared-1)"
echo "head=$(git -C "$D" rev-parse HEAD)"
docker ps --filter label=com.docker.compose.project=knowslink --format '{{.Names}} {{.Status}}'
stat -c 'env mode=%a bytes=%s' "$STATE/.env"

# 7. Read-only state after deploy. A failure from here on is a check failure, not a reason to roll back.
trap - ERR
state_check after
echo "rollback if needed (in order): cp -p $BK $LIVE && docker restart knowslink-cloudflared-1 ; docker stop knowslink-mcp-1 ; relay only if needed: bash $D/deploy/knowslink/beta.sh deploy $OLD"
# Rollback (on the server, run as shin, in this order; relay's own /mcp is unchanged, so no client reconnect or token reissue):
#   cp -p /home/shin/deploy/knowslink-state/mcprust001-ops-20261202/config.yml.pre-mcprust001 /home/shin/deploy/knowslink-state/tunnel/config.yml && docker restart knowslink-cloudflared-1
#   docker stop knowslink-mcp-1
#   (only if relay must also go back) bash /home/shin/deploy/knowslink/deploy/knowslink/beta.sh deploy a377884880fac569f66bca971140d7253fef0e0e
# The secret line stays in .env (old compose ignores it); env.pre-mcprust001 in the work directory is the pre-change copy.

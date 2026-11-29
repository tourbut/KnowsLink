#!/usr/bin/env bash
# SAR-ORCA-BOT-002-DEPLOY-OPS: backup, rollback tags, deploy ce50dd4c on knowslink-relay-01 as shin, then read-only state check.
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
# Prints counts, names, times and booleans only: no URLs, keys, secrets, tokens or env values.
set -o errexit -o nounset -o pipefail
NEW=ce50dd4c8156c97ac57c1f60f4857751a036d9aa
OLD=c284e81c522dc5df528094ecd4f473942b1d4cd3
D=/home/shin/deploy/knowslink
STATE=/home/shin/deploy/knowslink-state

state_check() { # $1 = label
  echo "--- state $1 $(date -u +%FT%TZ)"
  docker exec -i -e PGOPTIONS='-c default_transaction_read_only=on' knowslink-postgres-1 psql -U knowslink -At -F ' ' -v ON_ERROR_STOP=1 <<'SQL'
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r)
select 'agent', a.key, 'revoked=' || (a.value->>'Revoked') from s, jsonb_each(s.j->'Agents') a
 where a.key in ('agent_5513ec51367fed3748903d','agent_2b73608560c8ba6e8c3d06') order by 2;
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

# 0. Preflight.
[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_SEAL_KEY=' "$STATE/.env")" = 1 ] || { echo "ERROR: expected one seal key line" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- db deploy compose.yaml Dockerfile tunnel || { echo "ERROR: infra files changed" >&2; exit 1; }
stat -c 'env mode=%a bytes=%s' "$STATE/.env"
state_check before

# 1. DB backup and rollback tags (before the build replaces the images).
bash "$D/deploy/knowslink/beta.sh" backup </dev/null
backup_stat
for name in relay migrate; do
  tag="knowslink-rollback:c284e81c-$name-orcabot002"
  docker tag "knowslink-$name" "$tag"
  docker image inspect -f "$tag {{.Id}}" "$tag"
done

# 2. beta.sh deploy: refuses migration changes, backs up again, checks out, builds, runs verify.py local (includes redis).
trap 'echo "FAILED. rollback: bash $D/deploy/knowslink/beta.sh deploy $OLD" >&2' ERR
bash "$D/deploy/knowslink/beta.sh" deploy "$NEW" </dev/null
backup_stat

# 3. Verify.
python3 "$D/deploy/knowslink/verify.py" public
python3 "$D/deploy/knowslink/verify.py" redis
docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1)"
echo "head=$(git -C "$D" rev-parse HEAD)"
docker ps --filter label=com.docker.compose.project=knowslink --format '{{.Names}} {{.Status}}'
stat -c 'env mode=%a bytes=%s' "$STATE/.env"
# The new tool description is compiled into the binary; count it in the running container.
bin=$(docker inspect -f '{{index .Config.Entrypoint 0}}' knowslink-relay-1 2>/dev/null || true)
[ -n "$bin" ] || bin=$(docker inspect -f '{{index .Config.Cmd 0}}' knowslink-relay-1)
echo "binary_has_choice_description=$(docker cp "knowslink-relay-1:$bin" - | grep -ac -- 'set choice to that number' || true)"

# 4. Read-only state after deploy. A failure from here on is a check failure, not a reason to roll back.
trap - ERR
state_check after
echo "rollback if needed: bash $D/deploy/knowslink/beta.sh deploy $OLD"

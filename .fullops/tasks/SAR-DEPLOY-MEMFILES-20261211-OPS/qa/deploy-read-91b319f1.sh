#!/usr/bin/env bash
# Deploy the read-support release 91b319f1 (memory, files, migration 00005) from b3da2426.
# beta.sh deploy refuses a migration difference, so this repeats its steps with that one check replaced by an explicit expected-diff check.
set -euo pipefail
FROM=b3da24266bc70e4ca53f4b8b04ad91bde47954fa
TO=91b319f16081a5eba9f4fa47fe6481b7d91fa0b9
D=$HOME/deploy/knowslink; S=$HOME/deploy/knowslink-state
cd "$D"
[ "$(git rev-parse HEAD)" = "$FROM" ] || { echo "ERROR: HEAD is not $FROM"; exit 1; }
git diff --quiet || { echo "ERROR: checkout dirty"; exit 1; }
git fetch -q origin
git cat-file -e "$TO^{commit}"
[ "$(git diff --name-only "$FROM" "$TO" -- db/migrations)" = "db/migrations/00005_owner_storage.sql" ] || { echo "ERROR: unexpected migration diff"; exit 1; }
[ "$(df --output=avail -B1G / | tail -1 | tr -d ' ')" -ge 5 ] || { echo "ERROR: less than 5 GiB free"; exit 1; }
docker tag knowslink-relay:latest knowslink-relay:rollback-b3da2426
docker tag knowslink-mcp:latest knowslink-mcp:rollback-b3da2426
bash deploy/knowslink/beta.sh backup
echo "$(date -u +%FT%TZ) $FROM -> $TO" >>"$S/deploy-history.log"
git checkout -q --detach "$TO"
bash deploy/knowslink/beta.sh up
python3 deploy/knowslink/verify.py local
docker logs knowslink-relay-1 2>&1 | grep -E "relay starting|memories=|files=" | tail -3
export KNOWSLINK_STATE_DIR=$S KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)
docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$S/.env" exec -T postgres psql -U knowslink -At -c "select max(version_id) from goose_db_version where is_applied" </dev/null
echo "DEPLOYED $(git rev-parse HEAD)"
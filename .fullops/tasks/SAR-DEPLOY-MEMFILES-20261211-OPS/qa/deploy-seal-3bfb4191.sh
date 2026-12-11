#!/usr/bin/env bash
# Deploy the sealing release 3bfb4191 on top of the read-support release 91b319f1 (no migration difference, so beta.sh deploy is used as is).
set -euo pipefail
FROM=91b319f16081a5eba9f4fa47fe6481b7d91fa0b9
TO=3bfb41916b71eb5f731060a879e6f35193101734
D=$HOME/deploy/knowslink; S=$HOME/deploy/knowslink-state
cd "$D"
[ "$(git rev-parse HEAD)" = "$FROM" ] || { echo "ERROR: HEAD is not $FROM"; exit 1; }
git fetch -q origin; git cat-file -e "$TO^{commit}"
[ -z "$(git diff --name-only "$FROM" "$TO" -- db/migrations compose.yaml deploy Dockerfile)" ] || { echo "ERROR: unexpected infra diff"; exit 1; }
docker tag knowslink-relay:latest knowslink-relay:rollback-91b319f1
docker tag knowslink-mcp:latest knowslink-mcp:rollback-91b319f1
bash deploy/knowslink/beta.sh deploy "$TO"
docker logs knowslink-relay-1 2>&1 | grep -E "relay starting" | tail -1 | grep -oE "google login configured=[a-z]+|memories=[a-z]+|files=[a-z]+" | tr '\n' ' '; echo
sleep 20
export KNOWSLINK_STATE_DIR=$S KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)
docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$S/.env" exec -T postgres psql -U knowslink -At -c "SELECT 'sealed=' || count(*) FILTER (WHERE value->>'Private' LIKE 'sealed:%') || ' total=' || count(*) FROM relay_state, jsonb_each(state::jsonb->'Remote'->'Installs')" </dev/null
docker logs --since 2m knowslink-relay-1 2>&1 | grep -ciE "panic|unreadable=[1-9]" || true
echo "DEPLOYED $(git rev-parse HEAD)"
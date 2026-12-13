#!/usr/bin/env bash
# Deploy 7f14dfab (Claude channel, arrival-only grant) on top of 53703ffa with beta.sh; probe /mcp throughout.
set -euo pipefail
FROM=53703ffa7ff6e093ffd0d84258d182c7a9fbff12
TO=7f14dfab91cb9a5cdf8ab03a54fc2008277f7d63
D=$HOME/deploy/knowslink; S=$HOME/deploy/knowslink-state
cd "$D"
[ "$(git rev-parse HEAD)" = "$FROM" ] || { echo "ERROR: HEAD is not $FROM"; exit 1; }
git fetch -q origin; git cat-file -e "$TO^{commit}"
diff=$(git diff --name-only "$FROM" "$TO" -- db/migrations compose.yaml deploy Dockerfile mcp/Dockerfile)
[ -z "$diff" ] || { echo "ERROR: unexpected infra diff: $diff"; exit 1; }
docker tag knowslink-relay:latest knowslink-relay:rollback-53703ffa
docker tag knowslink-mcp:latest knowslink-mcp:rollback-53703ffa
git show "$TO:deploy/knowslink/beta.sh" >"$S/beta-next.sh"
PROBE=$S/mcp-probe-7f14dfab.log; : >"$PROBE"
( while :; do echo "$(date -u +%T) $(curl -s -o /dev/null -m 5 -w '%{http_code}' -X POST https://link.knowslog.com/mcp) $(docker inspect -f '{{.State.Status}}' knowslink-mcp-1 2>/dev/null || echo none)" >>"$PROBE"; sleep 2; done ) &
probe=$!
trap 'kill $probe 2>/dev/null || true' EXIT
KNOWSLINK_SRC=$D bash "$S/beta-next.sh" deploy "$TO"
sleep 20
kill $probe 2>/dev/null || true
echo "probe lines=$(wc -l <"$PROBE") bad=$(awk '$2 ~ /^(000|5)/ || $3 != "running"' "$PROBE" | wc -l)"
awk '$2 ~ /^(000|5)/ || $3 != "running"' "$PROBE" | sed -n '1p;$p'
docker logs knowslink-relay-1 2>&1 | grep -E "relay starting" | tail -1 | grep -oE "google login configured=[a-z]+|memories=[a-z]+|files=[a-z]+" | tr '\n' ' '; echo
docker logs --since 3m knowslink-relay-1 2>&1 | grep -ciE "panic|unreadable=[1-9]" || true
echo "DEPLOYED $(git rev-parse HEAD)"

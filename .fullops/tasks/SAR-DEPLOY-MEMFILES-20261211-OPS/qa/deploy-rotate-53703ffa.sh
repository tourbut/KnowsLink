#!/usr/bin/env bash
# Deploy 53703ffa (key rotation + memory/file UX) on top of 3bfb4191 with the fixed beta.sh; probe /mcp throughout.
set -euo pipefail
FROM=3bfb41916b71eb5f731060a879e6f35193101734
TO=53703ffa7ff6e093ffd0d84258d182c7a9fbff12
D=$HOME/deploy/knowslink; S=$HOME/deploy/knowslink-state
cd "$D"
[ "$(git rev-parse HEAD)" = "$FROM" ] || { echo "ERROR: HEAD is not $FROM"; exit 1; }
git fetch -q origin; git cat-file -e "$TO^{commit}"
diff=$(git diff --name-only "$FROM" "$TO" -- db/migrations compose.yaml deploy Dockerfile mcp/Dockerfile)
[ "$diff" = "$(printf 'deploy/knowslink/beta.sh\ndeploy/knowslink/test_beta_up.sh')" ] || { echo "ERROR: unexpected infra diff: $diff"; exit 1; }
docker tag knowslink-relay:latest knowslink-relay:rollback-3bfb4191
docker tag knowslink-mcp:latest knowslink-mcp:rollback-3bfb4191
git show "$TO:deploy/knowslink/beta.sh" >"$S/beta-next.sh"
PROBE=$S/mcp-probe-53703ffa.log; : >"$PROBE"
( while :; do echo "$(date -u +%T) $(curl -s -o /dev/null -m 5 -w '%{http_code}' -X POST https://link.knowslog.com/mcp) $(docker inspect -f '{{.State.Status}}' knowslink-mcp-1 2>/dev/null || echo none)" >>"$PROBE"; sleep 2; done ) &
probe=$!
trap 'kill $probe 2>/dev/null || true' EXIT
KNOWSLINK_SRC=$D bash "$S/beta-next.sh" deploy "$TO"
sleep 20
kill $probe 2>/dev/null || true
echo "probe lines=$(wc -l <"$PROBE") bad=$(awk '$2 ~ /^(000|5)/ || $3 != "running"' "$PROBE" | wc -l)"
awk '$2 ~ /^(000|5)/ || $3 != "running"' "$PROBE" | sed -n '1p;$p'
docker logs knowslink-relay-1 2>&1 | grep -E "relay starting" | tail -1 | grep -oE "google login configured=[a-z]+|memories=[a-z]+|files=[a-z]+" | tr '\n' ' '; echo
docker logs knowslink-relay-1 2>&1 | grep -oE "remote installation keys replaced: [0-9]+" | tail -2
docker logs --since 3m knowslink-relay-1 2>&1 | grep -ciE "panic|unreadable=[1-9]" || true
echo "DEPLOYED $(git rev-parse HEAD)"

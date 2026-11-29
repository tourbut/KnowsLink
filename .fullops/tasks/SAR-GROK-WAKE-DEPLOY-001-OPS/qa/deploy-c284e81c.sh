#!/usr/bin/env bash
# SAR-GROK-WAKE-DEPLOY-001-OPS: backup, rollback tags, deploy c284e81c on knowslink-relay-01 as shin.
# Upload and run as a file: piping into `ssh ... bash -s` lets `docker compose exec` eat the rest of the script.
set -o errexit -o nounset -o pipefail
NEW=c284e81c522dc5df528094ecd4f473942b1d4cd3
OLD=65a752fe2e88e0da1cbf1a844cb0000c51595295
D=/home/shin/deploy/knowslink
STATE=/home/shin/deploy/knowslink-state

[ "$(git -C "$D" rev-parse HEAD)" = "$OLD" ] || { echo "ERROR: HEAD is not $OLD" >&2; exit 1; }
[ -z "$(git -C "$D" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout is dirty" >&2; exit 1; }
[ "$(grep -c '^KNOWSLINK_SEAL_KEY=' "$STATE/.env")" = 1 ] || { echo "ERROR: expected one seal key line" >&2; exit 1; }
git -C "$D" fetch -q origin || echo "origin fetch failed; using commits already in $D" >&2
git -C "$D" cat-file -e "$NEW^{commit}" || { echo "ERROR: $NEW not in $D" >&2; exit 1; }
git -C "$D" diff --quiet "$OLD" "$NEW" -- db deploy compose.yaml Dockerfile tunnel || { echo "ERROR: infra files changed" >&2; exit 1; }

# 1. DB backup and rollback tags (before the build replaces the images).
bash "$D/deploy/knowslink/beta.sh" backup </dev/null
dump=$(ls -t "$STATE"/backups/*.dump | sed -n 1p)
stat -c 'backup mode=%a bytes=%s %n' "$dump"
sha256sum "$dump"
for name in relay migrate; do
  tag="knowslink-rollback:65a752fe-$name-grokwakedeploy001"
  docker tag "knowslink-$name" "$tag"
  docker image inspect -f "$tag {{.Id}}" "$tag"
done

# 2. beta.sh deploy: refuses migration changes, backs up again, checks out, builds, runs verify.py local (includes redis).
bash "$D/deploy/knowslink/beta.sh" deploy "$NEW" </dev/null
dump=$(ls -t "$STATE"/backups/*.dump | sed -n 1p)
stat -c 'backup mode=%a bytes=%s %n' "$dump"
sha256sum "$dump"

# 3. Verify.
python3 "$D/deploy/knowslink/verify.py" public
python3 "$D/deploy/knowslink/verify.py" redis
docker logs knowslink-relay-1 2>&1 | grep 'relay starting' | tail -n 1
echo "relay_error_lines=$(docker logs knowslink-relay-1 2>&1 | grep -ci error || true)"
echo "relay_restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1)"
echo "head=$(git -C "$D" rev-parse HEAD)"
docker ps --filter label=com.docker.compose.project=knowslink --format '{{.Names}} {{.Status}}'
# The registration screen is compiled into the binary; count the strings in the running container without logging in.
bin=$(docker inspect -f '{{index .Config.Entrypoint 0}}' knowslink-relay-1 2>/dev/null || true)
[ -n "$bin" ] || bin=$(docker inspect -f '{{index .Config.Cmd 0}}' knowslink-relay-1)
for s in 'Grok Bot 도착 알림' '/home/routine-set' '/home/routine-remove'; do
  echo "binary_has[$s]=$(docker cp "knowslink-relay-1:$bin" - | grep -ac -- "$s" || true)"
done
echo "rollback if needed: bash $D/deploy/knowslink/beta.sh deploy $OLD"

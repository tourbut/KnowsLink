#!/usr/bin/env bash
# SAR-PLUGIN-GH-RELEASE-001-OPS: start (or update) the plugin puller on knowslink-relay-01 (run as shin).
# The puller fetches plugin-v* GitHub releases into knowslink-state/install/<version>/ after the hash checks in deploy/knowslink/pull_plugin.py.
# It runs from its own detached worktree, so the relay checkout, relay, mcp, DB, Redis, tunnel and .env are not touched and nothing restarts.
# Adds one container (knowslink-plugin-puller-1) and one network. Published version folders are never written. No secrets: public GitHub only.
# Usage: bash deploy-puller.sh check <sha>    preconditions only (fetches origin, changes no file or container)
#        bash deploy-puller.sh deploy <sha>   <sha> = 40-hex origin/main commit; later runs with a newer sha update the puller
#        bash deploy-puller.sh rollback       remove the puller container; pulled versions and the worktree stay
# Upload and run as a file. Prints names, ids, states and the puller log only: no env values.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
MODE=${1:-}
SHA=${2:-}
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
P=${KNOWSLINK_PULLER_DIR:-/home/shin/deploy/knowslink-puller}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
PROJECT=${KNOWSLINK_PROJECT:-knowslink}
INSTALL=$STATE/install
NAME=$PROJECT-plugin-puller-1
export KNOWSLINK_STATE_DIR=$STATE KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)

die() { echo "ERROR: $*" >&2; exit 1; }
dc() { (cd "$P" && docker compose -p "$PROJECT" -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$STATE/.env" "$@"); }
others() { docker ps -a --no-trunc --filter "label=com.docker.compose.project=$PROJECT" --format '{{.Names}} {{.ID}}' | { grep -v "^$NAME " || true; } | sort; }
published() { (cd "$INSTALL" && find . -mindepth 2 -type f -path './[0-9]*' -print0 | sort -z | xargs -0 -r sha256sum); }

precheck() {
  echo "--- precheck $(date -u +%FT%TZ)"
  case $SHA in *[!0-9a-f]* | "") die "usage: $0 $MODE <40-hex sha>" ;; esac
  [ ${#SHA} = 40 ] || die "usage: $0 $MODE <40-hex sha>"
  git -C "$D" fetch -q origin
  git -C "$D" merge-base --is-ancestor "$SHA" origin/main || die "$SHA is not on origin/main"
  git -C "$D" cat-file -e "$SHA:deploy/knowslink/pull_plugin.py" || die "$SHA has no puller"
  [ -f "$STATE/.env" ] || die "$STATE/.env missing"
  [ -d "$INSTALL" ] && [ -w "$INSTALL" ] || die "$INSTALL missing or not writable by $(id -un)"
  [ "$(docker inspect -f '{{.State.Health.Status}}' "$PROJECT-relay-1")" = healthy ] || die "relay is not healthy"
  echo "target ${SHA:0:8} on origin/main, relay healthy, install folder writable"
  echo "puller container now: $(docker inspect -f '{{.State.Status}}' "$NAME" 2>/dev/null | grep . || echo none)"
}

rollback() {
  docker rm -f "$NAME" >/dev/null 2>&1 || true
  ! docker inspect "$NAME" >/dev/null 2>&1 || die "could not remove $NAME"
  echo "puller removed; relay, install folders and $P unchanged"
}

check_running() {
  local i line=""
  for i in $(seq 90); do
    line=$(docker logs "$NAME" 2>&1 | grep 'cycle done' | tail -1) && break
    sleep 1
  done
  docker logs "$NAME" 2>&1 | tail -20
  case $line in *"errors=0"*) ;; *) echo "no clean first cycle" >&2; return 1 ;; esac
  [ "$(docker inspect -f '{{.State.Running}} {{.RestartCount}}' "$NAME")" = "true 0" ] || { echo "puller is not running steadily" >&2; return 1; }
  docker exec "$NAME" python3 -c 'import os,sys; sys.exit(not os.access("/install", os.W_OK))' || { echo "/install is not writable" >&2; return 1; }
}

deploy() {
  precheck
  local before_others before_files
  before_others=$(others)
  before_files=$(published)
  if [ -e "$P" ]; then
    git -C "$P" checkout -q --detach "$SHA"
  else
    git -C "$D" worktree add -q --detach "$P" "$SHA"
  fi
  [ "$(git -C "$P" rev-parse HEAD)" = "$SHA" ] || die "$P is not at $SHA"
  dc config --services | grep -qx plugin-puller || die "compose at $SHA has no plugin-puller"
  if ! { dc up -d --no-deps --force-recreate plugin-puller && check_running; }; then
    echo "ERROR: puller check failed; removing it" >&2
    rollback
    exit 1
  fi
  [ "$(others)" = "$before_others" ] || die "other containers changed; check $PROJECT, then: $0 rollback"
  [ -z "$before_files" ] || (cd "$INSTALL" && sha256sum --check --strict --quiet <<<"$before_files") || die "a published file changed; stop and report: $0 rollback"
  echo "PULLER RUNNING at ${SHA:0:8}; other containers and published files unchanged"
}

case $MODE in
  check) precheck ;;
  deploy) deploy ;;
  rollback) rollback ;;
  *) die "usage: $0 check <sha> | deploy <sha> | rollback" ;;
esac

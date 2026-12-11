#!/usr/bin/env bash
# Check that "beta.sh up" stops mcp only when this checkout really lacks it. Stub docker, no live deployment.
# Usage: test_beta_up.sh [beta.sh to check]
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
beta=${1:-$root/deploy/knowslink/beta.sh}
test_dir=$(mktemp -d)
trap 'rm -rf "$test_dir"' EXIT
mkdir "$test_dir/bin"
export LOG="$test_dir/log" PATH="$test_dir/bin:$PATH"
export KNOWSLINK_SRC="$root" KNOWSLINK_DEPLOY="$root" KNOWSLINK_STATE_DIR="$test_dir"
# Lists services slowly, so a reader that quits at the first match fails the writer as in the 2026-12-11 outage.
cat >"$test_dir/bin/docker" <<'SH'
#!/usr/bin/env bash
args="$*"
case "$args" in
  *'config --services')
    for s in $SERVICES; do echo "$s" 2>/dev/null || exit 255; sleep 0.3; done
    exit "${CONFIG_EXIT:-0}" ;;
  *' ps -a') ;;
  *' up '*) echo "up ${args##* --wait }" >>"$LOG"; exit "${UP_EXIT:-0}" ;;
  *) echo "$*" >>"$LOG" ;;
esac
SH
chmod +x "$test_dir/bin/docker"
check() { # check <exit: ok|fail> <docker calls that change containers>
  : >"$LOG"; result=ok
  bash "$beta" up 2>"$test_dir/err" || result=fail
  if [ "$result" != "$1" ] || [ "$(cat "$LOG")" != "$2" ]; then
    echo "FAIL services=[$SERVICES] want $1 [$2], got $result [$(cat "$LOG")]: $(cat "$test_dir/err")" >&2
    exit 1
  fi
}
SERVICES="mcp postgres relay" check ok 'up relay mcp'
SERVICES="relay mcp" CONFIG_EXIT=1 check fail ''
SERVICES="" check fail ''
SERVICES="relay postgres" check ok $'up relay\nstop knowslink-mcp-1'
SERVICES="relay postgres" UP_EXIT=1 check fail 'up relay'
echo 'beta.sh up: mcp kept when defined, stopped only after a rollback is up, nothing touched when the list fails'

#!/usr/bin/env bash
# Apply the public ingress for memory and files (relay rule = b3da2426 rule + memory screen API paths + file paths) on knowslink-relay-01.
#   bash ingress-memfiles.sh apply     candidate check offline, back up live, replace, restart cloudflared, public route checks (reverts itself on failure)
#   bash ingress-memfiles.sh revert    put the backed-up live file back and restart cloudflared
# Prints counts and routes only, no secrets.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
OLD=b3da24266bc70e4ca53f4b8b04ad91bde47954fa
NEW=3bfb41916b71eb5f731060a879e6f35193101734
D=/home/shin/deploy/knowslink; STATE=/home/shin/deploy/knowslink-state
W=$STATE/memfiles-ops-20261211; mkdir -p -m 0700 "$W"
LIVE=$STATE/tunnel/config.yml; CAND=$W/config.candidate.yml; BK=$W/config.yml.pre-memfiles
FRAG=deploy/knowslink/tunnel/public-ingress.yml
CF_IMAGE=$(docker inspect -f '{{.Config.Image}}' knowslink-cloudflared-1)
cf() { docker run --rm --network none --user "$(id -u):$(id -g)" -v "$W:/w:ro" "$CF_IMAGE" "$@"; }
restart_tunnel() {
  local t0 registered=0
  t0=$(date -u +%FT%TZ); echo "RESTART_BEGIN=$t0"
  docker restart knowslink-cloudflared-1 >/dev/null || return 1
  for _ in $(seq 30); do
    registered=$(docker logs --since "$t0" knowslink-cloudflared-1 2>&1 | grep -c 'Registered tunnel connection' || true)
    [ "$registered" -ge 4 ] && break; sleep 1
  done
  sleep 3; echo "REGISTERED_CONNECTIONS=$registered"; [ "$registered" -ge 4 ]
}
revert() { [ -s "$BK" ] || { echo "no backup"; return 0; }; if ! cmp -s "$BK" "$LIVE"; then cat "$BK" >"$LIVE"; restart_tunnel; echo "ingress restored from $BK"; fi; }
if [ "${1:-}" = revert ]; then revert; exit; fi
[ "${1:-}" = apply ] || { echo "usage: $0 apply|revert"; exit 1; }
git -C "$D" fetch -q origin || true
python3 - "$LIVE" "$CAND" "$D" "$OLD" "$NEW" "$FRAG" <<'PY'
import re, subprocess, sys
live_path, out_path, repo, old_ref, new_ref, frag = sys.argv[1:]
show = lambda ref: subprocess.check_output(["git", "-C", repo, "show", f"{ref}:{frag}"], text=True)
paths = lambda ref: re.findall(r"^  path: '(.+)'$", show(ref), re.M)
old, new = paths(old_ref), paths(new_ref)
assert len(old) == 2 and len(new) == 2 and old[0] == new[0] == "^/mcp$" and old[1] != new[1], "only the relay rule may change"
want = old[1].replace("/v1/text/(send|pull|persist|ack|events|seen)", "/v1/text/(send|pull|persist|ack|events|seen)|/v1/files/(send|list|receive|ack)|/files/[A-Za-z0-9_-]{64,512}", 1).replace("|agents|account|", "|agents|memory(/delete|/clear)?|account|", 1)
assert want != old[1] and new[1] == want, "new relay rule must be old + files paths + memory API paths and nothing else"
live = open(live_path).read()
old_rule, new_rule = "path: '" + old[1] + "'", "path: '" + new[1] + "'"
assert live.count(old_rule) == 1 and new_rule not in live and live.count("service: http://mcp:8090") == 1, "live ingress must equal the OLD repo rules"
open(out_path, "w").write(live.replace(old_rule, new_rule))
print("candidate: only the relay path rule replaced (adds files and memory API paths)")
PY
echo "changed lines: $({ diff "$LIVE" "$CAND" || true; } | grep -c '^[<>]')"
cf tunnel --config /w/config.candidate.yml ingress validate
T64=$(printf 'a%.0s' $(seq 64)); T513=$(printf 'a%.0s' $(seq 513))
check() { # check <config> <prefix>
  local conf=$1 path want got bad=0
  while read -r path want; do
    path=${path//T64/$T64}; path=${path//T513/$T513}
    got=$(cf tunnel --config "$conf" ingress rule "https://link.knowslog.com$path" | grep -o 'service: .*' | tr -d '\r' || true)
    printf '%s %-34.34s %s\n' "$2" "$path" "$got"
    [ "$got" = "service: $want" ] || { echo "ERROR: $path -> '$got', want '$want'" >&2; bad=1; }
  done <<'ROUTES'
/v1/files/send http://relay:8080
/v1/files/list http://relay:8080
/v1/files/receive http://relay:8080
/v1/files/ack http://relay:8080
/v1/files/delete http_status:404
/v1/files http_status:404
/files/T64 http://relay:8080
/files/short http_status:404
/files/T513 http_status:404
/files/T64/x http_status:404
/web/api/home/memory http://relay:8080
/web/api/home/memory/delete http://relay:8080
/web/api/home/memory/clear http://relay:8080
/web/api/home/memory/x http_status:404
/web/api/home/memoryx http_status:404
/home/memory http://relay:8080
/ http://relay:8080
/web/api/home/friends/decision http://relay:8080
/v1/text/send http://relay:8080
/v1/contacts http://relay:8080
/mcp http://mcp:8090
/remote/oauth/token http://relay:8080
/owner http_status:404
/v1/agents http_status:404
/healthz http_status:404
ROUTES
  return $bad
}
check /w/config.candidate.yml candidate
LIVE_SHA=$(sha256sum <"$LIVE")
cp -p "$LIVE" "$BK"; sha256sum "$LIVE" "$BK" | cut -c1-12
cat "$CAND" >"$LIVE"
if ! restart_tunnel; then echo "ERROR: tunnel did not come back, reverting"; revert; exit 1; fi
sleep 2
pub() { curl -s -o /dev/null -w '%{http_code}' --max-time 15 "$@"; }
p1=$(pub https://link.knowslog.com/healthz); p2=$(pub https://link.knowslog.com/); p3=$(pub -X POST https://link.knowslog.com/v1/files/list); p4=$(pub https://link.knowslog.com/files/$T64); p5=$(pub https://link.knowslog.com/web/api/home/memory); p6=$(pub https://link.knowslog.com/v1/files/delete)
echo "public healthz=$p1 root=$p2 files_list_noauth=$p3 files_token_bad=$p4 memory_api_noauth=$p5 files_unknown=$p6"
if [ "$p2" != 200 ] || [ "$p6" != 404 ] || [ "$p3" = 404 ] || [ "$p5" = 404 ]; then echo "ERROR: public check failed, reverting"; revert; exit 1; fi
echo "INGRESS APPLIED backup=$BK"
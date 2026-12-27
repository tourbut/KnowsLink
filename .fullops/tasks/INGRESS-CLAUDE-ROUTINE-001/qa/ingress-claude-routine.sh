#!/usr/bin/env bash
# Open the three claude.ai scheduled-task web paths (INGRESS-CLAUDE-ROUTINE-001) on knowslink-relay-01:
# relay rule = live relay rule + "|claude-routine-(set|switch|remove)". Only cloudflared restarts; relay, mcp, DB and
# the checkout HEAD stay as they are.
#   bash ingress-claude-routine.sh check <40-char sha>   reads only (git fetch aside): candidate, validate, routes, public state
#   bash ingress-claude-routine.sh apply <40-char sha>   check, back up live, replace content, restart cloudflared, public checks;
#                                                        a failed public check or a tunnel that does not come back reverts itself
#   bash ingress-claude-routine.sh revert                put the backup back and restart cloudflared
# Prints counts, routes and status codes only: no secret, credential, .env, agent name or config content.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
# Test hooks only; the defaults are the production paths.
D=${KL_DIR:-$HOME/deploy/knowslink}; S=${KL_STATE:-$HOME/deploy/knowslink-state}; URL=${KL_URL:-https://link.knowslog.com}
CF=knowslink-cloudflared-1
LIVE=$S/tunnel/config.yml; KEEP=$S/ingress-claude-routine-20261227; BK=$KEEP/config.yml.pre-claude-routine
FRAG=deploy/knowslink/tunnel/public-ingress.yml
PIECE='|claude-routine-(set|switch|remove)'
NEW_PATHS="/web/api/home/claude-routine-set /web/api/home/claude-routine-switch /web/api/home/claude-routine-remove"
PING='{"jsonrpc":"2.0","id":1,"method":"ping"}'
die() { echo "ERROR: $*" >&2; exit 1; }
usage() { echo "usage: ingress-claude-routine.sh check|apply <40-char sha> | revert" >&2; exit 2; }

W=; cleanup() { [ -z "$W" ] || rm -rf -- "$W"; }; trap cleanup EXIT
code() { curl -s -o /dev/null -m 10 -w '%{http_code}' "$@" || true; }
sql() { docker exec knowslink-postgres-1 psql -U knowslink -v ON_ERROR_STOP=1 -Atc "$1" </dev/null; }
# Live arrival streams as "<stream> <agent>"; kept in a variable to compare, never printed.
streams() { sql "select e.key||' '||(e.value->>'Agent') from relay_state r, json_each(coalesce(r.state->'Streams','{}'::json)) e where (e.value->>'Exp')::timestamptz>now()"; }
back_again() { # agents that had a stream before and hold a new one now; an old entry can outlive the restart, so it does not count
  local now; now=$(streams) || return 1 # a failed read is not "nothing came back"
  printf '%s\n' "$now" | BEFORE=$BEFORE awk 'BEGIN{n=split(ENVIRON["BEFORE"],l,"\n");for(i=1;i<=n;i++)if(split(l[i],f," ")==2){old[f[1]]=1;if(!(f[2] in want)){want[f[2]]=1;w++}}} ($2 in want)&&!($1 in old)&&!($2 in got){got[$2]=1;g++} END{print g+0"/"w+0}'
}
base_once() { # home 200, /mcp without a token 401
  local h m
  h=$(code "$URL/"); m=$(code -X POST -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -d "$PING" "$URL/mcp")
  echo "public: home=$h mcp_noauth=$m"; [ "$h" = 200 ] && [ "$m" = 401 ]
}
new_once() { # the three paths: 401 JSON without a login; an unknown path stays 404 (a POST without a JSON body is 422)
  local p got bad=0
  for p in $NEW_PATHS; do
    got=$(curl -s -o /dev/null -m 10 -X POST -H 'Content-Type: application/json' -d '{}' -w '%{http_code} %{content_type}' "$URL$p" || true)
    echo "public: POST ${p#/web/api/home/} -> $got"
    case "$got" in "401 application/json"*) ;; *) bad=1 ;; esac
  done
  got=$(code "$URL/web/api/home/claude-routine-x"); echo "public: unknown path -> $got"; [ "$got" = 404 ] || bad=1
  return $bad
}
retry() { for _ in 1 2 3; do "$@" && return 0; sleep 5; done; return 1; } # a short restart delay passes, a real failure does not
restart_tunnel() {
  local t0 n=0
  t0=$(date -u +%FT%TZ); echo "RESTART_BEGIN=$t0"
  docker restart "$CF" >/dev/null || return 1
  for _ in $(seq 30); do
    n=$(docker logs --since "$t0" "$CF" 2>&1 | grep -c 'Registered tunnel connection' || true)
    [ "$n" -ge 4 ] && break; sleep 1
  done
  echo "REGISTERED_CONNECTIONS=$n"; [ "$n" -ge 4 ]
}
revert() { # never writes the backup, so a second revert or a revert after a failed apply keeps the original
  [ -s "$BK" ] || { echo "no backup at $BK, nothing to revert"; return 0; }
  if cmp -s "$BK" "$LIVE"; then echo "live already equals the backup"; return 0; fi
  cat "$BK" >"$LIVE" # content only: the bind mount keeps its inode
  restart_tunnel || die "reverted the file but the tunnel did not come back"
  retry base_once || die "reverted, but the public service still fails"
  echo "REVERTED to $BK ($(sha256sum <"$LIVE" | cut -c1-12))"
}

check() {
  local sha=$1
  [ -f "$LIVE" ] || die "no live config"
  git -C "$D" fetch -q origin || true
  git -C "$D" cat-file -e "$sha^{commit}" || die "$sha is not in the checkout"
  git -C "$D" merge-base --is-ancestor "$sha" origin/main || die "$sha is not on origin/main"
  W=$(mktemp -d "$S/ingress-claude-routine.XXXXXX") # 0700; cloudflared runs as this user
  CAND=$W/config.yml
  git -C "$D" show "$sha:$FRAG" >"$W/frag.yml"
  python3 - "$LIVE" "$W/frag.yml" "$CAND" "$PIECE" <<'PY' || die "candidate refused"
import re, sys
live_path, frag_path, out_path, piece = sys.argv[1:]
rules = re.findall(r"^  path: '(.+)'$", open(frag_path).read(), re.M)
assert len(rules) == 2 and rules[0] == "^/mcp$", "the fragment must hold the mcp rule and the relay rule"
new = rules[1]
anchor = "|routine-(set|remove)" + piece
assert new.count(anchor) == 1, "the relay rule at this sha lacks the claude-routine piece"
old = new.replace(piece, "", 1)
live = open(live_path, newline="").read()
old_line, new_line = "path: '" + old + "'", "path: '" + new + "'"
assert new_line not in live, "live already holds the new rule"
assert live.count(old_line) == 1, "the live relay rule is not the sha rule without the piece"
assert live.count("path: '^/mcp$'") == 1, "the live mcp rule differs"
open(out_path, "w", newline="").write(live.replace(old_line, new_line, 1))
print("candidate: live relay rule + claude-routine piece, nothing else")
PY
  local changed; changed=$({ diff "$LIVE" "$CAND" || true; } | grep -c '^[<>]' || true)
  echo "changed lines: $changed"; [ "$changed" = 2 ] || die "candidate differs from live in more than the path line"
  { diff "$LIVE" "$CAND" || true; } | grep '^[<>]' | grep -vqE "^[<>] +path: '" && die "the changed line is not the path line"
  CF_IMAGE=$(docker inspect -f '{{.Config.Image}}' "$CF") || die "$CF is not there"
  cf() { docker run --rm --network none --user "$(id -u):$(id -g)" -v "$W:/w:ro" "$CF_IMAGE" "$@"; }
  cf tunnel --config /w/config.yml ingress validate || die "ingress validate failed"
  local path want got bad=0
  while read -r path want; do
    got=$(cf tunnel --config /w/config.yml ingress rule "https://link.knowslog.com$path" | grep -o 'service: .*' | tr -d '\r' || true)
    printf 'candidate %-40s %s\n' "$path" "$got"
    [ "$got" = "service: $want" ] || { echo "ERROR: $path -> '$got', want '$want'" >&2; bad=1; }
  done <<'ROUTES'
/web/api/home/claude-routine-set http://relay:8080
/web/api/home/claude-routine-switch http://relay:8080
/web/api/home/claude-routine-remove http://relay:8080
/web/api/home/routine-set http://relay:8080
/web/api/home/profile http://relay:8080
/home/claude-routine-set http://relay:8080
/ http://relay:8080
/v1/text/send http://relay:8080
/mcp http://mcp:8090
/web/api/home/claude-routine-x http_status:404
/web/api/home/claude-routine-set/x http_status:404
/web/api/home/unknown http_status:404
/owner http_status:404
/healthz http_status:404
ROUTES
  [ "$bad" = 0 ] || die "candidate routes differ"
  retry base_once || die "the public service is already failing"
  echo "check passed: $sha, live $(sha256sum <"$LIVE" | cut -c1-12), candidate $(sha256sum <"$CAND" | cut -c1-12)"
}

apply() {
  check "$1"
  BEFORE=$(streams) || die "cannot read the arrival streams; nothing changed"
  mkdir -p -m 0700 "$KEEP"
  if [ -e "$BK" ]; then
    cmp -s "$BK" "$LIVE" || die "a backup from an earlier run differs from live; look before applying"
  else
    cp -p "$LIVE" "$BK.tmp" && mv "$BK.tmp" "$BK" # whole or not at all
  fi
  cmp -s "$BK" "$LIVE" || die "backup does not match live"
  echo "backup $BK ($(sha256sum <"$BK" | cut -c1-12))"
  PROBE=$KEEP/home-probe.log; : >"$PROBE"
  # 1 s, not 0.5 s: about 2 calls a second to the public address drew 429s for minutes (docs/operations.md).
  ( trap - ERR; while :; do echo "$(date -u +%s.%2N) $(code "$URL/")" >>"$PROBE"; sleep 1; done ) &
  probe=$!
  trap 'kill $probe 2>/dev/null || true; cleanup' EXIT
  cat "$CAND" >"$LIVE" # content only: the bind mount keeps its inode
  restart_tunnel || { echo "ERROR: tunnel did not come back, reverting" >&2; kill $probe 2>/dev/null || true; revert; exit 1; }
  if ! retry base_once || ! retry new_once; then
    echo "ERROR: public check failed, reverting" >&2; kill $probe 2>/dev/null || true; revert; exit 1
  fi
  kill $probe 2>/dev/null || true
  awk '{t=$1+0; if($2!=200){if(!s)s=t; e=t; n++} else if(s){g=e-s+1; if(g>m)m=g; s=0}} END{if(s){g=e-s+1; if(g>m)m=g} printf "public home: checks=%d failed=%d longest gap=%.1fs\n", NR, n, m}' "$PROBE"
  local again=unread
  for _ in $(seq 18); do
    if again=$(back_again); then [ "${again%/*}" = "${again#*/}" ] && break; else again=unread; fi
    sleep 5
  done
  echo "arrival streams back: $again"
  if [ "$again" = unread ]; then echo "WARNING: could not read the arrival streams in 90 s; the ingress stays applied"
  elif [ "${again%/*}" != "${again#*/}" ]; then echo "WARNING: not every arrival stream came back in 90 s ($again); the ingress stays applied"; fi
  echo "INGRESS APPLIED live $(sha256sum <"$LIVE" | cut -c1-12) backup=$BK"
}

case "${1:-}" in
  check|apply) [ "$#" = 2 ] && [[ "$2" =~ ^[0-9a-f]{40}$ ]] || usage; "$1" "$2" ;;
  revert) [ "$#" = 1 ] || usage; revert ;;
  *) usage ;;
esac

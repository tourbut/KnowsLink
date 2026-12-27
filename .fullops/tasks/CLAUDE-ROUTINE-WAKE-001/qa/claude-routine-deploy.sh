#!/usr/bin/env bash
# Deploy the claude.ai scheduled-task call on arrival (CLAUDE-ROUTINE-WAKE-001, CLAUDE-ROUTINE-GUARD-001) on top of a0dabb97
# with beta.sh. Relay and its embedded web app only: no migration, new key, compose or mcp change.
# check <sha>: reads only (git fetch aside). deploy <sha>: check, deploy, verify. A failed deploy, an unhealthy relay or mcp
# or a failed smoke puts the a0dabb97 images back; any other mismatch stops and reports with the new version running.
set -euo pipefail
FROM=a0dabb97786fa7d4f4b9527e4dd2a1ecec41e68d
TO=b9854948aedbcbf7f1b2bb11f94b95055b673c94
NEW_TEXT='mcp__claude-code-remote__*'
D=$HOME/deploy/knowslink; S=$HOME/deploy/knowslink-state
URL=https://link.knowslog.com
PING='{"jsonrpc":"2.0","id":1,"method":"ping"}'
die() { echo "ERROR: $*" >&2; echo "STOPPED. checkout=$(git -C "$D" rev-parse HEAD)" >&2; exit 1; }
[ "$#" = 2 ] && [ "$2" = "$TO" ] || { echo "usage: claude-routine-deploy.sh check|deploy $TO" >&2; exit 2; }

running() { docker inspect -f '{{.Image}}' "knowslink-$1-1"; }
sql() { docker exec knowslink-postgres-1 psql -U knowslink -v ON_ERROR_STOP=1 -Atc "$1" </dev/null; }
# Counts only: registered, stopped. No address, key or agent name is read out.
grok() { sql "select count(*)||' '||count(*) filter (where (e.value->>'Broken')::boolean) from relay_state r, json_each(coalesce(r.state->'Remote'->'Routines','{}'::json)) e where coalesce(e.value->>'URL','')<>''"; }
# Live arrival streams as "<stream> <agent>"; kept in a variable to compare, never printed.
streams() { sql "select e.key||' '||(e.value->>'Agent') from relay_state r, json_each(coalesce(r.state->'Streams','{}'::json)) e where (e.value->>'Exp')::timestamptz>now()"; }
smoke_once() { # what an outsider sees: the web page, and an unauthenticated /mcp call refused with the OAuth challenge
  [ "$(curl -s -o /dev/null -m 10 -w '%{http_code}' "$URL/")" = 200 ] || { echo "smoke: home is not 200"; return 1; }
  answer=$(curl -s -i -m 10 -X POST -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -d "$PING" "$URL/mcp" | tr -d '\r') || return 1
  grep -qE '^HTTP/[0-9.]+ 401' <<<"$answer" || { echo "smoke: /mcp is not 401"; return 1; }
  grep -qi '^www-authenticate: Bearer resource_metadata=' <<<"$answer" || { echo "smoke: no OAuth challenge"; return 1; }
  echo "smoke: home 200, /mcp without a token 401 with the OAuth challenge"
}
smoke() { for _ in 1 2 3; do smoke_once && return 0; sleep 10; done; return 1; }
has_new_text() { # the page needs a login, so look in the running relay's own binary
  n=$(docker cp knowslink-relay-1:/app/relay - | grep -acF "$NEW_TEXT" || true); [ "$n" -gt 0 ]
}
restarts() { docker inspect -f '{{.RestartCount}}' "knowslink-$1-1"; }
healthy() { [ "$(docker inspect -f '{{.State.Health.Status}}' "knowslink-$1-1")" = healthy ]; }
both_healthy() { for _ in 1 2 3; do healthy relay && healthy mcp && return 0; sleep 5; done; return 1; }
back() { # the previous images, no build; then stop with what failed
  echo "ROLLBACK to $FROM: $1"
  if docker tag knowslink-relay:rollback-a0dabb97 knowslink-relay:latest && docker tag knowslink-mcp:rollback-a0dabb97 knowslink-mcp:latest \
    && git -C "$D" checkout -q --detach "$FROM" \
    && (cd "$D" && KNOWSLINK_STATE_DIR=$S KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g) docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$S/.env" up -d --no-build --no-deps --wait relay mcp) \
    && both_healthy && smoke; then
    echo "$(date -u +%FT%TZ) $TO -> $FROM (rollback)" >>"$S/deploy-history.log"
    echo "ROLLED BACK relay=$(running relay | cut -c8-19) mcp=$(running mcp | cut -c8-19)"
    die "$1; rolled back to $FROM"
  fi
  die "$1; ROLLBACK FAILED, the service may be down"
}
check() {
  cd "$D"
  [ "$(git rev-parse HEAD)" = "$FROM" ] || die "HEAD is not $FROM"
  [ -z "$(git status --porcelain)" ] || die "checkout is not clean"
  git fetch -q origin; git cat-file -e "$TO^{commit}"
  git merge-base --is-ancestor "$TO" origin/main || die "$TO is not on origin/main"
  diff=$(git diff --name-only "$FROM" "$TO" -- db compose.yaml deploy Dockerfile .dockerignore cmd go.mod go.sum mcp web/package.json web/package-lock.json)
  [ -z "$diff" ] || die "unexpected infra, database, dependency or mcp diff: $diff"
  diff=$(git diff --name-only "$FROM" "$TO" -- internal web | grep -v '_test\.go$' | tr '\n' ' ')
  [ "$diff" = "internal/relay/claude_wake.go internal/relay/human_http.go internal/relay/human_pages.go internal/relay/i18n_en_human.go internal/relay/member_agents.go internal/relay/owner_storage.go internal/relay/remote_auth.go internal/relay/remote_events.go internal/relay/routine_wake.go web/src/i18n/dict.json web/src/pages/agents.jsx " ] || die "unexpected product diff: $diff"
  for c in relay mcp; do healthy "$c" || die "$c is not healthy"; done
  [ "$(df --output=avail -k / | tail -1)" -gt 5000000 ] || die "less than 5 GB of disk left"
  curl -sf -o /dev/null -m 5 http://127.0.0.1:8080/healthz || die "the relay /healthz probe does not answer"
  smoke || die "the public service is already failing"
  ! has_new_text || die "the new relay is already running"
  GROK=$(grok); BEFORE=$(streams); MCP_RESTARTS=$(restarts mcp)
  echo "grok routines (registered stopped): $GROK; agents with a live arrival stream: $(awk '{print $2}' <<<"$BEFORE" | sed '/^$/d' | sort -u | wc -l)"
  echo "check passed: $FROM -> $TO relay=$(running relay | cut -c8-19) mcp=$(running mcp | cut -c8-19)"
}
back_again() { # agents that had a stream before and hold a new one now; an old entry can outlive the restart, so it does not count
  streams | BEFORE=$BEFORE awk 'BEGIN{n=split(ENVIRON["BEFORE"],l,"\n");for(i=1;i<=n;i++)if(split(l[i],f," ")==2){old[f[1]]=1;if(!(f[2] in want)){want[f[2]]=1;w++}}} ($2 in want)&&!($1 in old)&&!($2 in got){got[$2]=1;g++} END{print g+0"/"w+0}'
}
deploy() {
  check
  docker tag "$(running relay)" knowslink-relay:rollback-a0dabb97
  docker tag "$(running mcp)" knowslink-mcp:rollback-a0dabb97
  HEALTH=$S/relay-probe-claude-routine.log; : >"$HEALTH"
  # The relay itself: each failed half-second is time no message could be sent.
  ( while :; do echo "$(date -u +%T.%3N) $(curl -s -o /dev/null -m 2 -w '%{http_code}' http://127.0.0.1:8080/healthz)" >>"$HEALTH"; sleep 0.5; done ) &
  probe=$!
  trap 'kill $probe 2>/dev/null || true' EXIT
  START=$(date -u +%FT%TZ)
  bash "$D/deploy/knowslink/beta.sh" deploy "$TO" || back "beta.sh deploy failed"
  both_healthy || back "relay or mcp is not healthy"
  smoke || back "smoke failed"
  echo "waiting for arrival streams"
  for _ in $(seq 18); do again=$(back_again); [ "${again%/*}" = "${again#*/}" ] && break; sleep 5; done
  kill $probe 2>/dev/null || true
  echo "relay /healthz: checks=$(wc -l <"$HEALTH") failed=$(awk '$2 != 200' "$HEALTH" | wc -l); first and last failure:"
  awk '$2 != 200' "$HEALTH" | sed -n '1p;$p'
  [ "$(git -C "$D" rev-parse HEAD)" = "$TO" ] || die "checkout is not $TO"
  both_healthy || back "relay or mcp is not healthy" # again, after the wait for the streams
  smoke || back "smoke failed"
  [ "$(restarts relay)" = 0 ] && [ "$(restarts mcp)" -le "$MCP_RESTARTS" ] || die "relay or mcp restarted"
  has_new_text || die "the running relay is not the new build"
  after=$(grok); [ "$after" = "$GROK" ] || die "grok routines changed: before $GROK, after $after"
  # mcp keeps running through the relay's restart and may log the refused calls of those seconds, so only relay lines stop.
  for c in mcp relay; do bad=$(docker logs --since "$START" "knowslink-$c-1" 2>&1 | grep -ciE 'panic|fatal|unreadable=[1-9]|error' || true); echo "$c log lines with panic, fatal, unreadable or error: $bad"; done
  docker logs knowslink-relay-1 2>&1 | grep "relay starting" | tail -1 | grep -oE "google login configured=[a-z]+|web app=[a-z]+|memories=[a-z]+|files=[a-z]+" | tr '\n' ' '; echo
  echo "grok routines (registered stopped): $after, unchanged; arrival streams back: $again"
  echo "relay=$(running relay | cut -c8-19) mcp=$(running mcp | cut -c8-19)"
  [ "$bad" = 0 ] || die "the relay log lines above need a look"
  [ "${again%/*}" = "${again#*/}" ] || die "not every arrival stream came back in 90 s: $again"
  echo "DEPLOYED $(git -C "$D" rev-parse HEAD)"
}
case "$1" in check|deploy) "$1" ;; *) echo "usage: claude-routine-deploy.sh check|deploy $TO" >&2; exit 2 ;; esac

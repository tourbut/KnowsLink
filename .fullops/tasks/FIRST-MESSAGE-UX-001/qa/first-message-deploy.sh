#!/usr/bin/env bash
# Deploy e8a37cf4 (remote MCP: send by friend name, receive all waiting; web: friend code copy button) on top of c426e4ab
# with beta.sh. The web app is embedded in the relay image. Probes /mcp (public) and the relay's /healthz (local) throughout.
# check <sha>: reads only (git fetch aside). deploy <sha>: check, then deploy; a failed deploy or smoke puts c426e4ab back.
set -euo pipefail
FROM=c426e4ab0c700dcdcfb9d5f54df73264b48cb655
TO=e8a37cf42eccb063d4fcc32e7e3adbaffe68289d
NEW_TEXT="Copy it and share it with your friend directly."
D=$HOME/deploy/knowslink; S=$HOME/deploy/knowslink-state
URL=https://link.knowslog.com
PING='{"jsonrpc":"2.0","id":1,"method":"ping"}'
die() { echo "ERROR: $*" >&2; exit 1; }
[ "$#" = 2 ] && [ "$2" = "$TO" ] || die "usage: first-message-deploy.sh check|deploy $TO"

running() { docker inspect -f '{{.Image}}' "knowslink-$1-1"; }
smoke_once() { # what an outsider sees: the web page, and an unauthenticated /mcp call refused with the OAuth challenge
  [ "$(curl -s -o /dev/null -m 10 -w '%{http_code}' "$URL/")" = 200 ] || { echo "smoke: home is not 200"; return 1; }
  answer=$(curl -s -i -m 10 -X POST -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -d "$PING" "$URL/mcp" | tr -d '\r') || return 1
  grep -qE '^HTTP/[0-9.]+ 401' <<<"$answer" || { echo "smoke: /mcp is not 401"; return 1; }
  grep -qi '^www-authenticate: Bearer resource_metadata=' <<<"$answer" || { echo "smoke: no OAuth challenge"; return 1; }
  grep -qF '{"error":"invalid_token"}' <<<"$answer" || { echo "smoke: unexpected /mcp body"; return 1; }
  echo "smoke: home 200, /mcp without a token 401 with the OAuth challenge"
}
web_has_new_text() { # the text next to the copy button, in the scripts the public page loads
  js=$(curl -s -m 10 "$URL/" | grep -oE '/assets/index-[A-Za-z0-9_-]+\.js' | head -1); [ -n "$js" ] || return 1
  body=$(curl -s -m 20 "$URL$js") && grep -qF "$NEW_TEXT" <<<"$body"
}
smoke() { for _ in 1 2 3; do smoke_once && return 0; sleep 15; done; return 1; } # one slow answer or a 429 is not a rollback
check() {
  cd "$D"
  [ "$(git rev-parse HEAD)" = "$FROM" ] || die "HEAD is not $FROM"
  [ -z "$(git status --porcelain)" ] || die "checkout is not clean"
  git fetch -q origin; git cat-file -e "$TO^{commit}"
  diff=$(git diff --name-only "$FROM" "$TO" -- db compose.yaml deploy Dockerfile .dockerignore mcp cmd go.mod go.sum)
  [ -z "$diff" ] || die "unexpected infra, database or mcp diff: $diff"
  diff=$(git diff --name-only "$FROM" "$TO" -- internal web)
  [ "$diff" = "$(printf 'internal/relay/remote_friend_test.go\ninternal/relay/remote_tools.go\nweb/src/app-text.js\nweb/src/pages/talk.jsx')" ] || die "unexpected product diff: $diff"
  for c in relay mcp; do [ "$(docker inspect -f '{{.State.Health.Status}}' "knowslink-$c-1")" = healthy ] || die "$c is not healthy"; done
  [ "$(df --output=avail -k / | tail -1)" -gt 5000000 ] || die "less than 5 GB of disk left"
  curl -sf -o /dev/null -m 5 http://127.0.0.1:8080/healthz || die "the relay /healthz probe does not answer"
  smoke || die "the public service is already failing"
  ! web_has_new_text || die "the new web text is already public"
  echo "check passed: $FROM -> $TO relay=$(running relay | cut -c8-19) mcp=$(running mcp | cut -c8-19)"
}
back() { # the previous images, no build
  echo "ROLLBACK to $FROM"
  docker tag knowslink-relay:rollback-c426e4ab knowslink-relay:latest
  docker tag knowslink-mcp:rollback-c426e4ab knowslink-mcp:latest
  git -C "$D" checkout -q --detach "$FROM"
  echo "$(date -u +%FT%TZ) $TO -> $FROM (rollback)" >>"$S/deploy-history.log"
  export KNOWSLINK_STATE_DIR=$S KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)
  (cd "$D" && docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file "$S/.env" up -d --no-build --no-deps --wait relay mcp)
  smoke && echo "ROLLED BACK $(git -C "$D" rev-parse HEAD)"
}
deploy() {
  check
  docker tag "$(running relay)" knowslink-relay:rollback-c426e4ab
  docker tag "$(running mcp)" knowslink-mcp:rollback-c426e4ab
  git show "$TO:deploy/knowslink/beta.sh" >"$S/beta-next.sh"
  PROBE=$S/mcp-probe-e8a37cf4.log; : >"$PROBE"
  # An empty body stops at the /mcp front (400), so the probe never spends the relay's anonymous request limit.
  ( while :; do echo "$(date -u +%T) $(curl -s -o /dev/null -m 5 -w '%{http_code}' -X POST "$URL/mcp") $(docker inspect -f '{{.State.Status}}' knowslink-mcp-1 2>/dev/null || echo none)" >>"$PROBE"; sleep 2; done ) &
  probe=$!
  # The relay itself: each failed half-second is time no message could be sent.
  HEALTH=$S/relay-probe-e8a37cf4.log; : >"$HEALTH"
  ( while :; do echo "$(date -u +%T.%3N) $(curl -s -o /dev/null -m 2 -w '%{http_code}' http://127.0.0.1:8080/healthz)" >>"$HEALTH"; sleep 0.5; done ) &
  health=$!
  trap 'kill $probe $health 2>/dev/null || true' EXIT
  if ! KNOWSLINK_SRC=$D bash "$S/beta-next.sh" deploy "$TO"; then back; die "deploy failed; rolled back"; fi
  sleep 20
  kill $probe $health 2>/dev/null || true
  echo "probe lines=$(wc -l <"$PROBE") bad=$(awk '$2 ~ /^(000|5)/ || $3 != "running"' "$PROBE" | wc -l)"
  awk '$2 ~ /^(000|5)/ || $3 != "running"' "$PROBE" | sed -n '1p;$p'
  echo "relay /healthz: checks=$(wc -l <"$HEALTH") failed=$(awk '$2 != 200' "$HEALTH" | wc -l); first and last failure:"
  awk '$2 != 200' "$HEALTH" | sed -n '1p;$p'
  if ! smoke; then back; die "smoke failed; rolled back"; fi
  if web_has_new_text; then echo "web: the new friend code text is public"; else echo "WARNING: the new web text is not public yet"; fi
  echo "relay=$(running relay | cut -c8-19) mcp=$(running mcp | cut -c8-19) restarts=$(docker inspect -f '{{.RestartCount}}' knowslink-relay-1)"
  docker logs knowslink-relay-1 2>&1 | grep -E "relay starting" | tail -1 | grep -oE "google login configured=[a-z]+|memories=[a-z]+|files=[a-z]+" | tr '\n' ' '; echo
  echo "log lines with panic, unreadable or error: $(docker logs --since 3m knowslink-relay-1 2>&1 | grep -ciE 'panic|unreadable=[1-9]|error' || true)"
  echo "DEPLOYED $(git -C "$D" rev-parse HEAD)"
}
case "$1" in check|deploy) "$1" ;; *) die "usage: first-message-deploy.sh check|deploy $TO" ;; esac

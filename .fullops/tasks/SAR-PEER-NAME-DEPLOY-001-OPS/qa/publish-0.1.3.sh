#!/usr/bin/env bash
# SAR-PEER-NAME-DEPLOY-001-OPS: publish the local-adapter install bundle 0.1.3 as knowslink-state/install/0.1.3/ on knowslink-relay-01 (run as shin).
# Only adds a new folder. install/0.1.2, 0.1.1 and 0.1.0 are never written. No relay restart, no ingress, DB, .env or compose change:
# the relay serves any <semver> folder under KNOWSLINK_INSTALL_DIR (/install, read-only mount) and the ingress already allows /install/<semver>/knowslink-*.(ps1|zip).
# Order of production work: deploy-ea47db7c.sh (relay with the peer-name rules) -> this. The script stops unless the server checkout already contains ea47db7c.
# Usage: bash publish-0.1.3.sh publish [dir]   dir = folder holding exactly the three uploaded files (default /tmp/knowslink-0.1.3)
#        bash publish-0.1.3.sh check [dir]     preconditions only, changes nothing
#        bash publish-0.1.3.sh verify          compare the published 0.1.3 with the expected hashes (disk, local relay, public)
#        bash publish-0.1.3.sh abort           only after a failed verify: rename install/0.1.3 to install/.0.1.3.failed-<time> (nothing is deleted)
# Upload and run as a file. Prints names, hashes and status codes only: no tokens, secrets or env values. Writes no temp files.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
MODE=${1:-publish}
SRC=${2:-/tmp/knowslink-0.1.3}
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
INSTALL=$STATE/install
TARGET=ea47db7c4ec802485f0df46f73d22ca61bc5c08c
PUBLIC=https://link.knowslog.com
VER=0.1.3
FILES="knowslink-setup.ps1 knowslink-claude-plugin.zip knowslink-codex-plugin.zip"
umask 022
# Expected bytes of 0.1.3 (scripts/package_plugin.py --release; the build is reproducible, two runs gave the same hashes).
NEW="edb8f639690528c8e3d8dac3e674a48f8165c061c0ea6a9ef3783f4f132376ad  knowslink-setup.ps1
6fdc59107b3a4c995d38a8659386f393de3fdb6e0593ed82bd555477421bc2c8  knowslink-claude-plugin.zip
279432cf8eb743c4eb07f432d4b46d7c7f311a98a3dc4e94e7a8a01a67010f7e  knowslink-codex-plugin.zip"
# Published 0.1.2 (D108, SAR-PLUGIN-RELEASE-012-OPS report) and 0.1.1 (SAR-AUTOSETUP-001-OPS report). Both must be exactly these before and after.
PREV="21adc1e40ccf55811ade824e81b51e25bb3d023a11c9fdbeabfdee3cf248a320  knowslink-setup.ps1
2d1886db9983423fb8d59b96d809f64ddc218710dbf5fee001967c8465a4f61f  knowslink-claude-plugin.zip
037eb37130a9991b455619a82a25aaa98f72807dde9bd081e8e2a3d92ffa0991  knowslink-codex-plugin.zip"
OLD="c4d6825dd5519cbd6166e588123e83d0624ab6a45db6239e1d2e47b1b91a4dfe  knowslink-setup.ps1
06b64bc2c2ed7584e711f33c10ccb40dac26607f62dbfe92914f3ebfb48bdb0b  knowslink-claude-plugin.zip
0eacd83ba3dc2235c3abb7a42882bc10dcc491dd0a71970776e6fbefddfe14ae  knowslink-codex-plugin.zip"

sums_ok() { (cd "$1" && printf '%s\n' "$2" | sha256sum --check --strict --quiet); } # $1 dir, $2 sums text
want() { printf '%s\n' "$2" | awk -v f="$1" '$2==f{print $1}'; }                   # $1 file, $2 sums text

precheck() {
  echo "--- precheck $(date -u +%FT%TZ)"
  command -v curl >/dev/null || { echo "ERROR: curl missing" >&2; exit 1; }
  # 1. The peer-name relay is on the server: the target commit is an ancestor of (or equal to) the checkout HEAD. This is the order rule: deploy first, then publish.
  git -C "$D" cat-file -e "$TARGET^{commit}" 2>/dev/null || { echo "ERROR: server checkout does not know the target ${TARGET:0:8}: run deploy-ea47db7c.sh first" >&2; exit 1; }
  git -C "$D" merge-base --is-ancestor "$TARGET" HEAD || { echo "ERROR: server HEAD $(git -C "$D" rev-parse --short HEAD) does not contain ${TARGET:0:8}: run deploy-ea47db7c.sh first" >&2; exit 1; }
  echo "server HEAD $(git -C "$D" rev-parse --short HEAD) contains ${TARGET:0:8}"
  [ "$(docker inspect -f '{{.State.Health.Status}}' knowslink-relay-1)" = healthy ] || { echo "ERROR: relay is not healthy" >&2; exit 1; }
  echo "relay healthy"
  # 2. install/0.1.2 and 0.1.1 are untouched and 0.1.3 does not exist yet.
  [ -d "$INSTALL/0.1.2" ] && [ -d "$INSTALL/0.1.1" ] || { echo "ERROR: $INSTALL/0.1.2 or 0.1.1 missing" >&2; exit 1; }
  sums_ok "$INSTALL/0.1.2" "$PREV" || { echo "ERROR: install/0.1.2 differs from the published hashes; stop and report" >&2; exit 1; }
  sums_ok "$INSTALL/0.1.1" "$OLD" || { echo "ERROR: install/0.1.1 differs from the published hashes; stop and report" >&2; exit 1; }
  echo "install/0.1.2 and 0.1.1 = published hashes"
  [ ! -e "$INSTALL/$VER" ] || { echo "ERROR: $INSTALL/$VER already exists; a published version never changes. Run verify." >&2; exit 1; }
  echo "install/$VER absent"
  # 3. Uploaded files: exactly the three expected, expected bytes, LF installer pinned to 0.1.3 and to both zips.
  [ "$(ls -A "$SRC" | wc -l)" = 3 ] || { echo "ERROR: $SRC must hold exactly the three bundle files" >&2; exit 1; }
  for f in $FILES; do [ -f "$SRC/$f" ] && [ ! -L "$SRC/$f" ] || { echo "ERROR: $SRC/$f missing or not a regular file" >&2; exit 1; }; done
  sums_ok "$SRC" "$NEW" || { echo "ERROR: uploaded files do not match the expected sha256" >&2; exit 1; }
  grep -q "^\$Version = '$VER'" "$SRC/knowslink-setup.ps1" && grep -q "^\$Base = '$PUBLIC/install/$VER'" "$SRC/knowslink-setup.ps1" || { echo "ERROR: installer is not pinned to $VER" >&2; exit 1; }
  ! grep -q $'\r' "$SRC/knowslink-setup.ps1" || { echo "ERROR: installer has CR" >&2; exit 1; }
  for f in knowslink-claude-plugin.zip knowslink-codex-plugin.zip; do
    grep -q "$(want "$f" "$NEW")" "$SRC/knowslink-setup.ps1" || { echo "ERROR: installer does not pin the sha256 of $f" >&2; exit 1; }
  done
  echo "uploaded files: sha256 match, installer pinned to $VER and to both zips"
}

# $1 = base URL; fetch each file, compare sha256, check a wrong name is 404, 0.1.2 and 0.1.1 still unchanged.
serve_check() {
  local base=$1 f got ctype
  for f in $FILES; do
    got=$(curl -fsS --max-time 60 "$base/install/$VER/$f" | sha256sum | cut -d' ' -f1)
    [ "$got" = "$(want "$f" "$NEW")" ] || { echo "ERROR: $base/install/$VER/$f sha256 ${got:0:8} differs" >&2; return 1; }
    echo "$base 0.1.3/$f 200 sha256 ok"
  done
  [ "$(curl -s -o /dev/null -w '%{http_code}' "$base/install/$VER/notes.txt")" = 404 ] || { echo "ERROR: $base 0.1.3/notes.txt must be 404" >&2; return 1; }
  ctype=$(curl -sI --max-time 30 "$base/install/$VER/knowslink-setup.ps1" | tr -d '\r' | awk -F': ' 'tolower($1)=="content-type"{print $2}')
  [ "$ctype" = "text/plain; charset=utf-8" ] || { echo "ERROR: $base installer content-type '$ctype'" >&2; return 1; }
  got=$(curl -fsS --max-time 60 "$base/install/0.1.2/knowslink-setup.ps1" | sha256sum | cut -d' ' -f1)
  [ "$got" = "$(want knowslink-setup.ps1 "$PREV")" ] || { echo "ERROR: $base 0.1.2 installer changed" >&2; return 1; }
  got=$(curl -fsS --max-time 60 "$base/install/0.1.1/knowslink-setup.ps1" | sha256sum | cut -d' ' -f1)
  [ "$got" = "$(want knowslink-setup.ps1 "$OLD")" ] || { echo "ERROR: $base 0.1.1 installer changed" >&2; return 1; }
  echo "$base 0.1.3/notes.txt 404, installer content-type ok, 0.1.2 and 0.1.1 installers unchanged"
}

verify() {
  echo "--- verify $(date -u +%FT%TZ)"
  sums_ok "$INSTALL/$VER" "$NEW" || { echo "ERROR: install/$VER files differ" >&2; return 1; }
  [ "$(ls -A "$INSTALL/$VER" | wc -l)" = 3 ] || { echo "ERROR: install/$VER must hold exactly three files" >&2; return 1; }
  sums_ok "$INSTALL/0.1.2" "$PREV" || { echo "ERROR: install/0.1.2 changed" >&2; return 1; }
  sums_ok "$INSTALL/0.1.1" "$OLD" || { echo "ERROR: install/0.1.1 changed" >&2; return 1; }
  echo "disk: install/$VER 3 files sha256 ok; install/0.1.2 and 0.1.1 unchanged"
  serve_check http://127.0.0.1:8080
  serve_check "$PUBLIC"
}

case $MODE in
  check) precheck ;;
  verify) verify ;;
  abort)
    [ -d "$INSTALL/$VER" ] || { echo "ERROR: no install/$VER" >&2; exit 1; }
    mv -T "$INSTALL/$VER" "$INSTALL/.$VER.failed-$(date -u +%Y%m%dT%H%M%SZ)"
    echo "install/$VER moved aside (not deleted); public answers 404 again" ;;
  publish)
    precheck
    # Stage next to the target (same filesystem), then one rename: a half-published folder is never visible.
    STAGE=$INSTALL/.$VER.stage.$$
    mkdir -m 0755 "$STAGE"
    for f in $FILES; do install -m 0644 "$SRC/$f" "$STAGE/$f"; done
    sums_ok "$STAGE" "$NEW"
    mv -T "$STAGE" "$INSTALL/$VER"
    echo "placed install/$VER $(date -u +%FT%TZ)"
    if ! verify; then
      echo "ERROR: verification failed; moving install/$VER aside (not deleted) so a corrected upload can be retried" >&2
      mv -T "$INSTALL/$VER" "$INSTALL/.$VER.failed-$(date -u +%Y%m%dT%H%M%SZ)"
      exit 1
    fi
    echo "PUBLISHED $VER: $PUBLIC/install/$VER/knowslink-setup.ps1" ;;
  *) echo "usage: $0 publish|check|verify|abort [dir]" >&2; exit 1 ;;
esac

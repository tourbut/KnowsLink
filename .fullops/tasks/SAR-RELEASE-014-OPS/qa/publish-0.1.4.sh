#!/usr/bin/env bash
# SAR-RELEASE-014-OPS: publish the install bundle 0.1.4 (Windows 3 files + Linux 2 files) as knowslink-state/install/0.1.4/ on knowslink-relay-01 (run as shin).
# Only adds a new folder. install/0.1.3, 0.1.2 and 0.1.1 are never written. No relay restart, no ingress, DB, .env or compose change:
# the relay serves any <semver> folder under KNOWSLINK_INSTALL_DIR (/install, read-only mount) and, after deploy-fbce56ac.sh, knows the two Linux names and the ingress lets the five names through.
# Order of production work: deploy-fbce56ac.sh (relay allowlist + ingress rule) -> this. The script stops unless the server checkout already contains the deploy target.
# Usage: bash publish-0.1.4.sh publish <dir> <sha>   dir = folder holding exactly the five uploaded files (/tmp/knowslink-0.1.4), sha = the 40-hex commit given to deploy-fbce56ac.sh
#        bash publish-0.1.4.sh check <dir> <sha>     preconditions only, changes nothing
#        bash publish-0.1.4.sh verify                compare the published 0.1.4 with the expected hashes and content types (disk, local relay, public)
#        bash publish-0.1.4.sh abort                 only after a failed verify: rename install/0.1.4 to install/.0.1.4.failed-<time> (nothing is deleted)
# Upload and run as a file. Prints names, hashes and status codes only: no tokens, secrets or env values. Writes no temp files.
set -o errexit -o nounset -o pipefail -o errtrace
trap 'rc=$?; echo "ERROR: line $LINENO exited $rc: $BASH_COMMAND" >&2' ERR
MODE=${1:-publish}
SRC=${2:-/tmp/knowslink-0.1.4}
TARGET=${3:-}
D=${KNOWSLINK_DEPLOY:-/home/shin/deploy/knowslink}
STATE=${KNOWSLINK_STATE_DIR:-/home/shin/deploy/knowslink-state}
INSTALL=$STATE/install
PUBLIC=https://link.knowslog.com
VER=0.1.4
FILES="knowslink-setup.ps1 knowslink-claude-plugin.zip knowslink-codex-plugin.zip knowslink-setup.sh knowslink-orca-linux.tar.gz"
umask 022
# Expected bytes of 0.1.4 (scripts/package_plugin.py --release; the build is reproducible, two runs gave the same hashes).
NEW="82ce1e7b2b9291ffc2766d584613691b070208ec86204522cf8dcdbe54e4de63  knowslink-setup.ps1
83992f0b3f208bc05e4485279491abfd4f5059f59c0706c78f5274d66cba82e7  knowslink-claude-plugin.zip
ef84ade55e0b2f457d2932845810974459fd1a79ac6a4da5b68604d93ee0dc4a  knowslink-codex-plugin.zip
43388109fe31ba4864e8883f1f1c573992ee8165e9c34cdff474184ee71cd7c8  knowslink-setup.sh
fe07a22d9b8b5bc0cde40cb09c0c06f852a41929fc7c4f4c9271fa88ed5b6860  knowslink-orca-linux.tar.gz"
# Published 0.1.3 (SAR-PEER-NAME-DEPLOY-001-OPS report), 0.1.2 (D108, SAR-PLUGIN-RELEASE-012-OPS report) and 0.1.1 (SAR-AUTOSETUP-001-OPS report). All three must be exactly these before and after.
V13="edb8f639690528c8e3d8dac3e674a48f8165c061c0ea6a9ef3783f4f132376ad  knowslink-setup.ps1
6fdc59107b3a4c995d38a8659386f393de3fdb6e0593ed82bd555477421bc2c8  knowslink-claude-plugin.zip
279432cf8eb743c4eb07f432d4b46d7c7f311a98a3dc4e94e7a8a01a67010f7e  knowslink-codex-plugin.zip"
V12="21adc1e40ccf55811ade824e81b51e25bb3d023a11c9fdbeabfdee3cf248a320  knowslink-setup.ps1
2d1886db9983423fb8d59b96d809f64ddc218710dbf5fee001967c8465a4f61f  knowslink-claude-plugin.zip
037eb37130a9991b455619a82a25aaa98f72807dde9bd081e8e2a3d92ffa0991  knowslink-codex-plugin.zip"
V11="c4d6825dd5519cbd6166e588123e83d0624ab6a45db6239e1d2e47b1b91a4dfe  knowslink-setup.ps1
06b64bc2c2ed7584e711f33c10ccb40dac26607f62dbfe92914f3ebfb48bdb0b  knowslink-claude-plugin.zip
0eacd83ba3dc2235c3abb7a42882bc10dcc491dd0a71970776e6fbefddfe14ae  knowslink-codex-plugin.zip"
# Content types the relay sets per file name (internal/relay/install_files.go).
ctype_of() { case $1 in *.zip) echo application/zip ;; *.tar.gz) echo application/gzip ;; *) echo "text/plain; charset=utf-8" ;; esac; }
# 0.1.3, 0.1.2 and 0.1.1 are untouched: files, count and sha256.
older_ok() {
  sums_ok "$INSTALL/0.1.3" "$V13" && sums_ok "$INSTALL/0.1.2" "$V12" && sums_ok "$INSTALL/0.1.1" "$V11" || return 1
  [ "$(ls -A "$INSTALL/0.1.3" | wc -l)" = 3 ] && [ "$(ls -A "$INSTALL/0.1.2" | wc -l)" = 3 ] && [ "$(ls -A "$INSTALL/0.1.1" | wc -l)" = 3 ]
}

sums_ok() { (cd "$1" && printf '%s\n' "$2" | sha256sum --check --strict --quiet); } # $1 dir, $2 sums text
want() { printf '%s\n' "$2" | awk -v f="$1" '$2==f{print $1}'; }                   # $1 file, $2 sums text

precheck() {
  echo "--- precheck $(date -u +%FT%TZ)"
  command -v curl >/dev/null || { echo "ERROR: curl missing" >&2; exit 1; }
  case $TARGET in *[!0-9a-f]* | "") echo "ERROR: usage: $0 $MODE <dir> <40-hex deploy sha>" >&2; exit 1 ;; esac
  [ ${#TARGET} = 40 ] || { echo "ERROR: usage: $0 $MODE <dir> <40-hex deploy sha>" >&2; exit 1; }
  # 1. The Linux-allowlist relay is on the server: the target commit is an ancestor of (or equal to) the checkout HEAD. This is the order rule: deploy first, then publish.
  git -C "$D" cat-file -e "$TARGET^{commit}" 2>/dev/null || { echo "ERROR: server checkout does not know the target ${TARGET:0:8}: run deploy-fbce56ac.sh first" >&2; exit 1; }
  git -C "$D" merge-base --is-ancestor "$TARGET" HEAD || { echo "ERROR: server HEAD $(git -C "$D" rev-parse --short HEAD) does not contain ${TARGET:0:8}: run deploy-fbce56ac.sh first" >&2; exit 1; }
  echo "server HEAD $(git -C "$D" rev-parse --short HEAD) contains ${TARGET:0:8}"
  [ "$(docker inspect -f '{{.State.Health.Status}}' knowslink-relay-1)" = healthy ] || { echo "ERROR: relay is not healthy" >&2; exit 1; }
  echo "relay healthy"
  # 2. install/0.1.3, 0.1.2 and 0.1.1 are untouched and 0.1.4 does not exist yet.
  [ -d "$INSTALL/0.1.3" ] && [ -d "$INSTALL/0.1.2" ] && [ -d "$INSTALL/0.1.1" ] || { echo "ERROR: $INSTALL/0.1.3, 0.1.2 or 0.1.1 missing" >&2; exit 1; }
  older_ok || { echo "ERROR: install/0.1.3, 0.1.2 or 0.1.1 differs from the published hashes; stop and report" >&2; exit 1; }
  echo "install/0.1.3, 0.1.2 and 0.1.1 = published hashes"
  [ ! -e "$INSTALL/$VER" ] || { echo "ERROR: $INSTALL/$VER already exists; a published version never changes. Run verify." >&2; exit 1; }
  echo "install/$VER absent"
  # 3. Uploaded files: exactly the five expected, expected bytes, LF installers pinned to 0.1.4, the Windows one to both zips, the Linux one to the tarball.
  [ -d "$SRC" ] && [ "$(ls -A "$SRC" | wc -l)" = 5 ] || { echo "ERROR: $SRC must hold exactly the five bundle files" >&2; exit 1; }
  for f in $FILES; do [ -f "$SRC/$f" ] && [ ! -L "$SRC/$f" ] || { echo "ERROR: $SRC/$f missing or not a regular file" >&2; exit 1; }; done
  sums_ok "$SRC" "$NEW" || { echo "ERROR: uploaded files do not match the expected sha256" >&2; exit 1; }
  grep -q "^\$Version = '$VER'" "$SRC/knowslink-setup.ps1" && grep -q "^\$Base = '$PUBLIC/install/$VER'" "$SRC/knowslink-setup.ps1" || { echo "ERROR: Windows installer is not pinned to $VER" >&2; exit 1; }
  grep -q "^VERSION=\"$VER\"" "$SRC/knowslink-setup.sh" && grep -q "^BASE=\"$PUBLIC/install/$VER\"" "$SRC/knowslink-setup.sh" || { echo "ERROR: Linux installer is not pinned to $VER" >&2; exit 1; }
  ! grep -q $'\r' "$SRC/knowslink-setup.ps1" && ! grep -q $'\r' "$SRC/knowslink-setup.sh" || { echo "ERROR: an installer has CR" >&2; exit 1; }
  for f in knowslink-claude-plugin.zip knowslink-codex-plugin.zip; do
    grep -q "$(want "$f" "$NEW")" "$SRC/knowslink-setup.ps1" || { echo "ERROR: Windows installer does not pin the sha256 of $f" >&2; exit 1; }
  done
  grep -q "^BUNDLE_SHA=\"$(want knowslink-orca-linux.tar.gz "$NEW")\"" "$SRC/knowslink-setup.sh" || { echo "ERROR: Linux installer does not pin the sha256 of the tarball" >&2; exit 1; }
  echo "uploaded files: sha256 match, installers pinned to $VER and to their bundles"
}

# $1 = base URL; fetch each of the five files, compare sha256 and content-type, check a wrong name is 404, 0.1.3, 0.1.2 and 0.1.1 installers still unchanged.
serve_check() {
  local base=$1 f got ctype
  for f in $FILES; do
    got=$(curl -fsS --max-time 60 "$base/install/$VER/$f" | sha256sum | cut -d' ' -f1)
    [ "$got" = "$(want "$f" "$NEW")" ] || { echo "ERROR: $base $VER/$f sha256 ${got:0:8} differs" >&2; return 1; }
    ctype=$(curl -sI --max-time 30 "$base/install/$VER/$f" | tr -d '\r' | awk -F': ' 'tolower($1)=="content-type"{print $2}')
    [ "$ctype" = "$(ctype_of "$f")" ] || { echo "ERROR: $base $VER/$f content-type '$ctype', want '$(ctype_of "$f")'" >&2; return 1; }
    echo "$base $VER/$f 200 sha256 ok content-type $ctype"
  done
  [ "$(curl -s -o /dev/null -w '%{http_code}' "$base/install/$VER/notes.txt")" = 404 ] || { echo "ERROR: $base $VER/notes.txt must be 404" >&2; return 1; }
  for v in "0.1.3 V13" "0.1.2 V12" "0.1.1 V11"; do
    set -- $v
    got=$(curl -fsS --max-time 60 "$base/install/$1/knowslink-setup.ps1" | sha256sum | cut -d' ' -f1)
    [ "$got" = "$(want knowslink-setup.ps1 "${!2}")" ] || { echo "ERROR: $base $1 installer changed" >&2; return 1; }
  done
  echo "$base $VER/notes.txt 404, 0.1.3, 0.1.2 and 0.1.1 installers unchanged"
}

verify() {
  echo "--- verify $(date -u +%FT%TZ)"
  sums_ok "$INSTALL/$VER" "$NEW" || { echo "ERROR: install/$VER files differ" >&2; return 1; }
  [ "$(ls -A "$INSTALL/$VER" | wc -l)" = 5 ] || { echo "ERROR: install/$VER must hold exactly five files" >&2; return 1; }
  older_ok || { echo "ERROR: install/0.1.3, 0.1.2 or 0.1.1 changed" >&2; return 1; }
  echo "disk: install/$VER 5 files sha256 ok; install/0.1.3, 0.1.2 and 0.1.1 unchanged"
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
    echo "PUBLISHED $VER: $PUBLIC/install/$VER/knowslink-setup.ps1 and $PUBLIC/install/$VER/knowslink-setup.sh" ;;
  *) echo "usage: $0 publish|check <dir> <40-hex sha> | verify | abort" >&2; exit 1 ;;
esac

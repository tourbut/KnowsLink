#!/usr/bin/env bash
# KnowsLink Orca bot setup for Linux (SAR-ORCA-LINUX-BUNDLE-001): pinned bundle, Google connect, then `orca install`.
# Run as the bot's own user, never root: curl -fsSL __BASE__/knowslink-setup.sh | bash -s -- --bot <name>
# Prints only paths, IDs, the connect link and its fingerprint; keys stay in the agent folder.
set -euo pipefail

# The whole body is one function called on the last line: a download cut short by `curl | bash` runs nothing.
main() {

VERSION="__VERSION__"
BASE="__BASE__"
RELAY="__RELAY__"
BUNDLE="knowslink-orca-linux.tar.gz"
BUNDLE_SHA="__SHA_ORCA__"
# Used only when the system node is outside engines (>=22.22.2 <23); hashes from nodejs.org SHASUMS256.txt.
NODE_VERSION="22.22.2"
NODE_SHA_X64="978978a635eef872fa68beae09f0aad0bbbae6757e444da80b570964a97e62a3"
NODE_SHA_ARM64="b2f3a96f31486bfc365192ad65ced14833ad2a3c2e1bcefec4846902f264fa28"

die() { echo "knowslink-setup: $*" >&2; exit 1; }
usage() { die "usage: knowslink-setup.sh --bot <name> [--folder <agent folder>] [--lang ko|en] [--fresh]"; }

BOT="" FOLDER="" LANG_OPT="ko" FRESH=""
while [ $# -gt 0 ]; do
  case "$1" in
    --bot) [ $# -ge 2 ] || usage; BOT="$2"; shift 2 ;;
    --folder) [ $# -ge 2 ] || usage; FOLDER="$2"; shift 2 ;;
    --lang) [ $# -ge 2 ] || usage; LANG_OPT="$2"; shift 2 ;;
    --fresh) FRESH="--fresh"; shift ;;
    *) usage ;;
  esac
done
[ -n "$BOT" ] || usage
case "$LANG_OPT" in ko|en) ;; *) usage ;; esac
[ "$(uname -s)" = "Linux" ] || die "Linux only"
[ "$(id -u)" != "0" ] || die "run as the bot's own user, not root"
command -v curl >/dev/null || die "curl is required"
command -v tar >/dev/null || die "tar is required"

DATA="${XDG_DATA_HOME:-$HOME/.local/share}/knowslink"
FOLDER="${FOLDER:-$DATA/orca-agent}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }
fetch() { # url, file, sha256
  curl -fsSL --proto '=https,http' -o "$2" "$1" || die "download failed: $1"
  [ "$(sha256 "$2")" = "$3" ] || die "sha256 mismatch: $1"
}

# node: the system node within engines, else the pinned official build (kept only until install copies it).
NODE=""
if command -v node >/dev/null; then
  v="$(node --version 2>/dev/null || true)"
  if [[ "$v" =~ ^v22\.([0-9]+)\.([0-9]+)$ ]] && { [ "${BASH_REMATCH[1]}" -gt 22 ] || { [ "${BASH_REMATCH[1]}" -eq 22 ] && [ "${BASH_REMATCH[2]}" -ge 2 ]; }; }; then
    NODE="$(command -v node)"
  fi
fi
if [ -z "$NODE" ]; then
  case "$(uname -m)" in
    x86_64|amd64) arch=x64 sum="$NODE_SHA_X64" ;;
    aarch64|arm64) arch=arm64 sum="$NODE_SHA_ARM64" ;;
    *) die "no node $NODE_VERSION build for $(uname -m); install node 22.22.2+ (<23) and run again" ;;
  esac
  name="node-v$NODE_VERSION-linux-$arch"
  echo "node $NODE_VERSION ($arch) 받는 중"
  fetch "https://nodejs.org/dist/v$NODE_VERSION/$name.tar.gz" "$WORK/node.tar.gz" "$sum"
  tar -xzf "$WORK/node.tar.gz" -C "$WORK" "$name/bin/node"
  NODE="$WORK/$name/bin/node"
fi
echo "node: $NODE ($("$NODE" --version))"

fetch "$BASE/$BUNDLE" "$WORK/$BUNDLE" "$BUNDLE_SHA"
tar -xzf "$WORK/$BUNDLE" -C "$WORK"
PLUGIN="$WORK/knowslink/dist/plugin.js"
echo "KnowsLink Orca $VERSION 묶음 확인(sha256 $BUNDLE_SHA)"

# An already connected folder is only updated: no second connect, so no new agent.
if [ -f "$FOLDER/agent.json" ]; then
  echo "기존 agent 폴더를 갱신합니다: $FOLDER"
else
  mkdir -p "$(dirname "$FOLDER")"
  opened=""
  # Each line is one JSON event (state, url, fingerprint): no key or credential.
  "$NODE" "$PLUGIN" orca setup-connect "$RELAY" "$FOLDER" --lang "$LANG_OPT" ${FRESH:+"$FRESH"} | while IFS= read -r line; do
    echo "$line"
    url="$(printf '%s' "$line" | sed -n 's/.*"state":"waiting","url":"\(https\{0,1\}:\/\/[^"]*\)".*/\1/p')"
    if [ -n "$url" ] && [ -z "$opened" ]; then
      opened=1
      echo "브라우저에서 이 링크를 열어 Google 로그인·지문 확인·동의를 마치세요: $url"
      if [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ] && command -v xdg-open >/dev/null; then
        xdg-open "$url" </dev/null >/dev/null 2>&1 || true
      fi
    fi
  done || {
    # pipefail makes this setup-connect's code. 3 = unconfirmed: the same command would only recheck that attempt.
    [ "$?" -ne 3 ] || die "이전 연결을 확인하지 못했습니다. 웹에서 에이전트 연결 상태를 확인한 뒤 --fresh를 붙여 다시 실행하세요"
    die "Google 연결을 마치지 못했습니다. 같은 명령을 다시 실행하세요"
  }
fi

out="$("$NODE" "$PLUGIN" orca install "$FOLDER" --bot "$BOT")" || die "orca install failed"
echo "$out"
line="$(printf '%s\n' "$out" | tail -n 1 | "$NODE" -e 'const o=JSON.parse(require("fs").readFileSync(0,"utf8"));console.log([o.toolsAdd,o.systemd??""].join("\n"))')"
if [ "$(printf '%s\n' "$line" | sed -n 2p)" != "enabled" ]; then
  echo "systemd 사용자 서비스를 켜지 못해 watch를 지금만 띄웠습니다. 로그인 세션에서 'systemctl --user enable knowslink-orca.service'를 실행하면 다음 로그인부터 서비스가 watch를 맡습니다."
fi
if command -v loginctl >/dev/null && [ "$(loginctl show-user "$(id -un)" -p Linger --value 2>/dev/null || true)" != "yes" ]; then
  echo "로그아웃 중에도 받으려면 주인이 'loginctl enable-linger $(id -un)'을 직접 실행하세요(설치기는 하지 않습니다)."
fi
echo "봇 채팅에서 이 한 줄을 실행하세요:"
printf '%s\n' "$line" | sed -n 1p
}

main "$@"

#!/usr/bin/env python3
"""Pull published plugin releases from GitHub into <install>/<version>/ (SAR-PLUGIN-GH-RELEASE-001-OPS).

A version is placed only when the release SHA256SUMS, the record committed on main
(adapters/releases/<version>.sha256), the tag ancestry and the installers' pins all agree.
Existing version folders are never written. A rejected version leaves .<version>.failed-<time> and is
not tried again; network errors are retried next cycle. Nothing is deleted. No token is used.
"""
import argparse
import hashlib
import http.client
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

API = "https://api.github.com/repos/tourbut/KnowsLink"
PUBLIC = "https://link.knowslog.com"
WINDOWS, CLAUDE, CODEX = "knowslink-setup.ps1", "knowslink-claude-plugin.zip", "knowslink-codex-plugin.zip"
LINUX, ORCA = "knowslink-setup.sh", "knowslink-orca-linux.tar.gz"
FILES = (WINDOWS, CLAUDE, CODEX, LINUX, ORCA)  # internal/relay/install_files.go serves exactly these
SUMS = "SHA256SUMS"
TAG = re.compile(r"plugin-v([0-9]+\.[0-9]+\.[0-9]+)")
LINE = re.compile(r"([0-9a-f]{64}) [ *](\S+)")
LIMIT = 64 * 1024 * 1024
NETWORK = (OSError, http.client.HTTPException, ValueError, KeyError, TypeError)  # retried next cycle


class Rejected(Exception):
    pass


def say(text):
    print(time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), text, flush=True)


def get(url, accept="application/octet-stream"):
    request = urllib.request.Request(url, headers={"Accept": accept, "User-Agent": "knowslink-plugin-puller"})
    with urllib.request.urlopen(request, timeout=60) as response:
        data = response.read(LIMIT + 1)
        length = response.headers.get("Content-Length")
    if len(data) > LIMIT:
        raise Rejected(f"download over {LIMIT} bytes: {url}")
    # read(n) returns a cut transfer without an error; it must not count as a hash mismatch.
    if length and len(data) < int(length):
        raise OSError(f"incomplete download: {url}")
    return data


def required(url, what, accept):
    try:
        return get(url, accept)
    except urllib.error.HTTPError as error:
        if error.code == 404:
            raise Rejected(f"{what} not found") from None
        raise


def parse(data, what):
    found = {}
    for line in data.decode("ascii", "replace").splitlines():
        match = LINE.fullmatch(line)
        if not match or match[2] in found:
            raise Rejected(f"{what}: bad or repeated line")
        found[match[2]] = match[1]
    if set(found) != set(FILES):
        raise Rejected(f"{what}: must list exactly the {len(FILES)} bundle files")
    return found


def check_pins(version, public, stage, sums):
    base = f"{public}/install/{version}"
    pins = {
        WINDOWS: [f"$Version = '{version}'", f"$Base = '{base}'", f"$Relay = '{public}'",
                  f"$Sums = @{{ claude = '{sums[CLAUDE]}'; codex = '{sums[CODEX]}' }}"],
        LINUX: [f'VERSION="{version}"', f'BASE="{base}"', f'RELAY="{public}"', f'BUNDLE_SHA="{sums[ORCA]}"'],
    }
    for name, wanted in pins.items():
        data = (stage / name).read_bytes()
        lines = data.decode("utf-8", "replace").split("\n")
        if b"\r" in data or any(line not in lines for line in wanted):
            raise Rejected(f"{name} is not pinned to {version} and its bundles")


def fetch_release(release, version, stage, api, public):
    assets = {asset["name"]: asset["browser_download_url"] for asset in release["assets"]}
    missing = [name for name in (*FILES, SUMS) if name not in assets]
    if missing:
        raise Rejected("missing assets: " + ", ".join(missing))
    compare = required(f"{api}/compare/main...plugin-v{version}?per_page=1", "tag commit", "application/vnd.github+json")
    if json.loads(compare)["status"] not in ("identical", "behind"):
        raise Rejected("tag commit is not on main")
    # Second source: release assets alone are not an independent check, main needs push access to change.
    record = parse(required(f"{api}/contents/adapters/releases/{version}.sha256?ref=main",
                            "hash record on main", "application/vnd.github.raw+json"), "hash record on main")
    if parse(get(assets[SUMS]), SUMS) != record:
        raise Rejected(f"{SUMS} differs from the record on main")
    for name in FILES:
        data = get(assets[name])
        path = stage / name
        path.write_bytes(data)
        path.chmod(0o644)  # the relay reads as another user
        if hashlib.sha256(data).hexdigest() != record[name]:
            raise Rejected(f"sha256 mismatch: {name}")
    check_pins(version, public, stage, record)


def pull(install, api=API, public=PUBLIC):
    pulled, rejected, errors = [], [], 0
    # shortcut: first page only (100 releases of any kind); follow the Link header past that.
    releases = json.loads(get(f"{api}/releases?per_page=100", "application/vnd.github+json"))
    for release in releases:
        match = TAG.fullmatch(release["tag_name"])
        if not match or release["draft"] or release["prerelease"]:
            continue
        version = match[1]
        target = install / version
        if os.path.lexists(target) or any(install.glob(f".{version}.failed-*")):
            continue
        # Same filesystem as the target, so one rename publishes the whole folder. Reused after a network error.
        stage = install / f".{version}.pull"
        try:
            stage.mkdir(exist_ok=True)
            stage.chmod(0o755)
            fetch_release(release, version, stage, api, public)
            os.rename(stage, target)
            pulled.append(version)
            say(f"PULLED {version}")
        except Rejected as why:
            os.rename(stage, install / f".{version}.failed-{time.strftime('%Y%m%dT%H%M%SZ', time.gmtime())}")
            rejected.append(version)
            say(f"REJECTED {version}: {why}")
        except NETWORK as why:
            errors += 1
            say(f"RETRY {version}: {why!r}")
    return pulled, rejected, errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("install", type=Path, help="folder the relay serves as /install")
    parser.add_argument("--loop", type=int, metavar="SECONDS", help="keep checking at this interval")
    options = parser.parse_args()
    if not options.install.is_dir():
        parser.error(f"{options.install} is not a folder")
    api = os.environ.get("KNOWSLINK_PLUGIN_API", API)  # local fixtures only; compose does not set it
    while True:
        try:
            pulled, rejected, errors = pull(options.install, api)
        except (Rejected, *NETWORK) as why:
            pulled, rejected, errors = [], [], 1
            say(f"RETRY release list: {why!r}")
        say(f"cycle done: pulled={pulled} rejected={rejected} errors={errors}")
        if not options.loop:
            return 1 if rejected or errors else 0
        time.sleep(options.loop)


if __name__ == "__main__":
    sys.exit(main())

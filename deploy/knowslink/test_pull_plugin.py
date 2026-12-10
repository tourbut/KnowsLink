"""pull_plugin.py against a fake GitHub on loopback; no network and no Docker."""
import hashlib
import json
import os
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import pull_plugin as puller

PUBLIC = "https://link.knowslog.com"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def bundle(version, public=PUBLIC):
    files = {puller.CLAUDE: b"claude " + version.encode(), puller.CODEX: b"codex", puller.ORCA: b"orca"}
    base = f"{public}/install/{version}"
    files[puller.WINDOWS] = (f"# setup\n$Version = '{version}'\n$Base = '{base}'\n$Relay = '{public}'\n"
                             f"$Sums = @{{ claude = '{digest(files[puller.CLAUDE])}'; codex = '{digest(files[puller.CODEX])}' }}\n").encode()
    files[puller.LINUX] = f'VERSION="{version}"\nBASE="{base}"\nRELAY="{public}"\nBUNDLE_SHA="{digest(files[puller.ORCA])}"\n'.encode()
    return files


def sums(files):
    return "".join(f"{digest(files[name])}  {name}\n" for name in puller.FILES).encode()


class Fake(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self):
        super().__init__(("127.0.0.1", 0), Handler)
        self.url = f"http://127.0.0.1:{self.server_port}"
        self.releases, self.pages, self.cut, self.seen = [], {}, set(), []
        threading.Thread(target=self.serve_forever, daemon=True).start()

    def add(self, version, files=None, record=None, status="identical", assets=None, **flags):
        files = bundle(version) if files is None else files
        assets = {**files, puller.SUMS: sums(files), **(assets or {})}
        self.releases.append({"tag_name": f"plugin-v{version}", "draft": False, "prerelease": False, **flags,
                              "assets": [{"name": name, "browser_download_url": f"{self.url}/a/{version}/{name}"}
                                         for name, data in assets.items() if data is not None]})
        for name, data in assets.items():
            if data is not None:
                self.pages[f"/a/{version}/{name}"] = data
        self.pages[f"/compare/main...plugin-v{version}"] = json.dumps({"status": status}).encode()
        if record != b"":
            self.pages[f"/contents/adapters/releases/{version}.sha256"] = record or sums(files)


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        path = self.path.split("?")[0]
        self.server.seen.append(path)
        data = json.dumps(self.server.releases).encode() if path == "/releases" else self.server.pages.get(path)
        if not isinstance(data, bytes):
            self.send_error(data or 404)
            return
        self.send_response(200)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data[:1] if path in self.server.cut else data)


class PullTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.install = Path(temporary.name)
        self.github = Fake()
        self.addCleanup(self.github.server_close)
        self.addCleanup(self.github.shutdown)

    def pull(self):
        return puller.pull(self.install, self.github.url, PUBLIC)

    def names(self):
        return sorted(path.name for path in self.install.iterdir())

    def assert_rejected(self, version="0.2.0"):
        self.assertEqual(self.pull(), ([], [version], 0))
        [marker] = self.names()
        self.assertRegex(marker, rf"^\.{version}\.failed-\d{{8}}T\d{{6}}Z$")
        # Not tried again.
        self.github.seen.clear()
        self.assertEqual(self.pull(), ([], [], 0))
        self.assertEqual(self.github.seen, ["/releases"])

    def test_places_verified_release_once(self):
        self.github.add("0.2.0", status="behind")
        self.assertEqual(self.pull(), (["0.2.0"], [], 0))
        self.assertEqual(self.names(), ["0.2.0"])
        placed = self.install / "0.2.0"
        self.assertEqual({path.name: path.read_bytes() for path in placed.iterdir()}, bundle("0.2.0"))
        if os.name == "posix":
            self.assertEqual(placed.stat().st_mode & 0o777, 0o755)
            self.assertEqual({path.stat().st_mode & 0o777 for path in placed.iterdir()}, {0o644})
        self.assertEqual(self.pull(), ([], [], 0))

    def test_existing_version_is_never_touched(self):
        (self.install / "0.2.0").mkdir()
        (self.install / "0.2.0" / puller.CLAUDE).write_bytes(b"old")
        self.github.add("0.2.0")
        self.assertEqual(self.pull(), ([], [], 0))
        self.assertEqual((self.install / "0.2.0" / puller.CLAUDE).read_bytes(), b"old")
        self.assertEqual(self.github.seen, ["/releases"])

    def test_ignores_draft_prerelease_and_other_tags(self):
        self.github.add("0.2.0", draft=True)
        self.github.add("0.3.0", prerelease=True)
        self.github.releases.append({"tag_name": "v1.0.0"})
        self.github.releases.append({"tag_name": "plugin-v1.0.0/../x"})
        self.assertEqual(self.pull(), ([], [], 0))
        self.assertEqual(self.names(), [])

    def test_asset_differs_from_sums(self):
        files = bundle("0.2.0")
        self.github.add("0.2.0", files, assets={puller.CODEX: b"tampered"})
        self.assert_rejected()

    def test_sums_differ_from_record_on_main(self):
        other = bundle("0.2.0")
        other[puller.CODEX] = b"other"
        self.github.add("0.2.0", record=sums(other))
        self.assert_rejected()

    def test_no_record_on_main(self):
        self.github.add("0.2.0", record=b"")
        self.assert_rejected()

    def test_tag_not_on_main(self):
        self.github.add("0.2.0", status="diverged")
        self.assert_rejected()

    def test_missing_asset(self):
        self.github.add("0.2.0", assets={puller.ORCA: None})
        self.assert_rejected()

    def test_installer_pinned_to_another_version(self):
        self.github.add("0.2.0", bundle("0.1.9"))
        self.assert_rejected()

    def test_installer_pinned_to_another_server(self):
        self.github.add("0.2.0", bundle("0.2.0", "https://evil.example"))
        self.assert_rejected()

    def test_network_failures_are_retried(self):
        self.github.add("0.2.0")
        page = f"/a/0.2.0/{puller.CODEX}"
        body = self.github.pages[page]
        self.github.pages[page] = 503
        self.assertEqual(self.pull(), ([], [], 1))
        self.github.pages[page] = body
        self.github.cut.add(page)
        self.assertEqual(self.pull(), ([], [], 1))
        self.assertNotIn("0.2.0", self.names())
        self.github.cut.clear()
        self.assertEqual(self.pull(), (["0.2.0"], [], 0))
        self.assertEqual(self.names(), ["0.2.0"])

    def test_unreachable_github(self):
        self.github.shutdown()
        self.github.server_close()
        with self.assertRaises(OSError):
            self.pull()
        self.assertEqual(self.names(), [])


if __name__ == "__main__":
    unittest.main()

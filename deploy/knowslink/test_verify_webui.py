"""verify.py webui on against a fake relay on loopback: every reachable /assets file must be 200 with its type (WEB-VERIFY-ASSETS-001)."""
import io
import json
import threading
import unittest
from contextlib import redirect_stdout
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import verify

SHELL = ('<div id="root"></div><script type="module" crossorigin src="/assets/index-AAAAAAAA.js"></script>'
         '<link rel="stylesheet" href="/assets/index-BBBBBBBB.css">')
FILES = {
    "index-AAAAAAAA.js": 'const d=["assets/home-CCCCCCCC.js","assets/home-DDDDDDDD.css"];import("./container.stylex-nn97-ILe.js")',
    "index-BBBBBBBB.css": "body{}",
    "home-CCCCCCCC.js": 'import{t}from"./Card-EEEEEEEE.js"',
    "home-DDDDDDDD.css": "a{}",
    "container.stylex-nn97-ILe.js": "export{}",
    "Card-EEEEEEEE.js": "export const t=1",
}


class Relay(BaseHTTPRequestHandler):
    shell, files = SHELL, FILES

    def do_GET(self):
        if self.path == "/":
            self.reply(200, "text/html", self.shell, {"Content-Security-Policy": "default-src 'self'; script-src 'self'; style-src 'self'"})
        elif self.path == "/web/api/":
            self.reply(200, "application/json", json.dumps({"page": "start"}))
        elif self.path.startswith("/assets/") and self.path[8:] in self.files:
            name = self.path[8:]
            self.reply(200, "text/javascript" if name.endswith(".js") else "text/css", self.files[name])
        else:
            self.reply(404, "text/plain", "404")

    def reply(self, code, kind, body, headers=()):
        data = body.encode()
        self.send_response(code)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(data)))
        for key, value in dict(headers).items():
            self.send_header(key, value)
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


class WebuiAssets(unittest.TestCase):
    def run_webui(self, shell=SHELL, drop=()):
        handler = type("R", (Relay,), {"shell": shell, "files": {k: v for k, v in FILES.items() if k not in drop}})
        server = ThreadingHTTPServer(("127.0.0.1", 0), handler)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        try:
            out = io.StringIO()
            with redirect_stdout(out):
                verify.webui("local", "on", str(server.server_port))
            return out.getvalue()
        finally:
            server.shutdown()
            server.server_close()

    def test_all_assets_ok(self):
        self.assertIn(f"{len(FILES)} /assets files 200", self.run_webui())

    def test_missing_chunk_named(self):
        with self.assertRaises(SystemExit) as failed:
            self.run_webui(drop=["Card-EEEEEEEE.js"])
        self.assertIn("Card-EEEEEEEE.js 404", str(failed.exception))

    def test_dotted_name_listed(self):
        with self.assertRaises(SystemExit) as failed:
            self.run_webui(drop=["container.stylex-nn97-ILe.js"])
        self.assertIn("container.stylex-nn97-ILe.js 404", str(failed.exception))

    def test_empty_list_fails(self):
        with self.assertRaises(SystemExit):
            self.run_webui(shell='<div id="root"></div>')


if __name__ == "__main__":
    unittest.main()

"""Verify synthetic MVP in a private Compose project without touching existing services or Tunnel."""

import os
from pathlib import Path
import socket
import secrets
import shutil
import subprocess
import tempfile
import uuid

ROOT = Path(__file__).resolve().parents[1]


def run(command, environment):
    result = subprocess.run(command, cwd=ROOT, env=environment, text=True)
    print(f"command: {command}; exit: {result.returncode}", flush=True)
    if result.returncode:
        raise RuntimeError("synthetic verification command failed")


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]


def chromium():
    """The browser tests open the built React app in Chromium; a missing one fails the run instead of skipping them."""
    windows = [r"C:\Program Files\Google\Chrome\Application\chrome.exe", r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"]
    found = os.environ.get("TEST_BROWSER") or next(filter(None, map(shutil.which, ["chromium", "chromium-browser", "google-chrome", "chrome"])), None) or next(filter(os.path.exists, windows), None)
    if not found:
        raise RuntimeError("no Chromium found: install chromium or set TEST_BROWSER to its executable")
    if not (ROOT / "web" / "dist" / "index.html").exists():
        raise RuntimeError("web/dist/index.html missing: run npm run build in web (make verify-mvp does)")
    return found


def main():
    environment = dict(os.environ)
    browser = chromium()
    test_password = secrets.token_urlsafe(24)
    relay_port, database_port, redis_port = free_port(), free_port(), free_port()
    environment.update(POSTGRES_PASSWORD=test_password, DATABASE_URL=f"postgres://knowslink:{test_password}@postgres:5432/knowslink?sslmode=disable", RELAY_PORT=str(relay_port), TUNNEL_TOKEN="", COMPOSE_PROFILES="", KNOWSLINK_TEST_AGENTS="trial_codex,trial_grok", KNOWSLINK_SYNTHETIC_SIGNUP="1")
    project = os.environ.get("KNOWSLINK_MVP_PROJECT_PREFIX", "knowslink-mvp-") + uuid.uuid4().hex[:10]  # a session may need its own prefix to clean up by name
    with tempfile.TemporaryDirectory(prefix="knowslink-mvp-") as temporary:
        override = Path(temporary) / "test.yaml"
        override.write_text(f'services:\n  postgres:\n    ports: ["127.0.0.1:{database_port}:5432"]\n    networks: [database, ingress]\n'
                            f'  redis:\n    ports: ["127.0.0.1:{redis_port}:6379"]\n    networks: [database, ingress]\n')
        compose = ["docker", "compose", "--project-name", project, "--env-file", ".env.example", "-f", "compose.yaml", "-f", str(override)]
        try:
            run(compose + ["up", "--build", "--wait", "relay"], environment)
            tests = dict(environment, TEST_BROWSER=browser, TEST_SYNTHETIC_DATABASE="1", TEST_DATABASE_URL=f"postgres://knowslink:{test_password}@127.0.0.1:{database_port}/knowslink?sslmode=disable",
                         TEST_REDIS_URL=f"redis://127.0.0.1:{redis_port}/0")
            # Go tests own the database: the relay's 1s cleanup sweep with its own allowlist would revoke their trial leases.
            run(compose + ["stop", "relay"], environment)
            run(["go", "test", "-tags=integration,browser", "-race", "-count=1", "-v", "./internal/relay"], tests)
            run(compose + ["up", "--wait", "relay"], environment)
            run(["node", "adapters/dist/synthetic.js", f"http://127.0.0.1:{relay_port}"], environment)
            run(["node", "adapters/dist/synthetic.js", f"http://127.0.0.1:{relay_port}", "--seed"], environment)
            run(["node", "adapters/dist/trial-check.js", f"http://127.0.0.1:{relay_port}"], environment)
        finally:
            run(compose + ["down", "--volumes"], environment)
    print("PASS: isolated Compose migration, Postgres races and Redis message store, TS adapter, Go owner UI and React app in Chromium; Tunnel unused")


if __name__ == "__main__":
    main()

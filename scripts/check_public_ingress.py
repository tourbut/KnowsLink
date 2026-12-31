"""Check the render-only Google member ingress fragment without changing Cloudflare or deployment state."""
from pathlib import Path
import re
import sys

source = (Path(__file__).resolve().parents[1] / "deploy/knowslink/tunnel/public-ingress.yml").read_text()
rules = re.findall(r"^  path: '(.+)'\n  service: (\S+)$", source, re.M)
# /mcp goes to the Rust mcp service first (SAR-MCP-RUST-001); the relay rule keeps /mcp so rollback drops one rule.
assert [service for _, service in rules] == ["http://mcp:8090", "http://relay:8080"], "mcp rule must precede the relay rule"
mcp = re.compile(rules[0][0])
assert mcp.fullmatch("/mcp") and not any(mcp.fullmatch(p) for p in ("/mcp/", "/mcp/x", "/.well-known/oauth-protected-resource/mcp", "/internal/mcp/auth"))
public = re.compile(rules[1][0])
for path in ("/", "/privacy", "/terms", "/auth/google", "/auth/google/callback", "/auth/reauth",
             "/auth/start", "/auth/verify", "/auth/logout", "/auth/logout-all", "/home", "/home/device-confirm",
             "/connect/" + "a" * 43, "/v1/connect/start", "/v1/connect/poll", "/v1/connect/info", "/v1/connect/prepare", "/v1/connect/complete",
             "/lang/ko", "/lang/en", "/v1/text/send", "/v1/text/pull", "/v1/text/persist", "/v1/text/ack", "/v1/text/events", "/v1/text/seen", "/v1/files/send", "/v1/files/list", "/v1/files/receive", "/v1/files/ack", "/files/" + "aZ0_-" * 60, "/v1/contacts", "/v1/contacts/agent_a", "/v1/keys/agent_a/key_a", "/v1/receipts/00000000-0000-7000-8000-000000000001",
             "/mcp", "/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp",
             "/.well-known/oauth-authorization-server", "/remote/oauth/register", "/remote/oauth/authorize",
             "/remote/oauth/token", "/remote/oauth/revoke", "/remote/consent/" + "a" * 43,
             "/install/0.1.0/knowslink-setup.ps1", "/install/0.1.0/knowslink-claude-plugin.zip",
             "/install/0.1.0/knowslink-codex-plugin.zip",
             "/install/0.1.4/knowslink-setup.sh", "/install/0.1.4/knowslink-orca-linux.tar.gz",
             # Web app (KNOWSLINK_WEB_UI=1): hashed build files and the /web/api mirror of the page and action routes.
             "/assets/index-DIHz9_Xo.js", "/assets/index-B6U9Vkbt.css", "/assets/rolldown-runtime-Dl_DZoUm.js",
             "/web/api/", "/web/api/lang/ko", "/web/api/auth/start", "/web/api/auth/verify", "/web/api/auth/google",
             "/web/api/auth/logout-all", "/web/api/home", "/web/api/home/friends", "/web/api/home/friends/agent_a",
             "/web/api/home/friends/decision", "/web/api/home/gates/g_1/deny", "/web/api/home/connections/" + "a" * 43,
             "/web/api/home/conversation/send", "/web/api/home/memory", "/web/api/home/memory/delete", "/web/api/home/memory/clear", "/web/api/home/grant-create", "/web/api/home/device-confirm",
             "/web/api/connect/" + "a" * 43, "/web/api/remote/consent/" + "a" * 43):
    assert public.fullmatch(path), f"member path blocked: {path}"
for path in ("/owner", "/owner/gates/x", "/v1/owners", "/v1/agents", "/v1/keys", "/v1/key-revoke",
             "/v1/owner-revoke", "/lang", "/lang/", "/lang/fr", "/lang/ko/x", "/lang/KO", "/v1/contacts/", "/v1/contactsx", "/v1/contacts-all", "/V1/contacts", "/v1/contacts/agent/extra", "/v1/contacts/Agent", "/v1/text/seen/extra", "/v1/files", "/v1/files/other", "/files/", "/files/short", "/files/" + "a" * 600, "/files/" + "a" * 300 + "/x", "/v1/authorize", "/v1/test/pull", "/healthz", "/_probe", "/homepage",
             "/privacy/", "/privacy/x", "/privacyx", "/terms/", "/terms.html",
             "/connect/short", "/v1/connect/unknown", "/v1/keys/agent/key/extra", "/mcp/extra",
             "/remote/oauth/unknown", "/remote/consent/short", "/.well-known/other",
             "/assets/", "/assets/x.html", "/assets/index.js", "/assets/index-DIHz9_Xo.js.map", "/assets/../healthz",
             "/assets/a/index-DIHz9_Xo.js", "/assets/index-DIHz9_Xo.JS", "/assets/index-short.js", "/assets/index-DIHz9_Xo.svg",
             "/web/api", "/web/api/unknown", "/web/api/owner", "/web/api/healthz", "/web/api/v1/agents", "/web/api/privacy",
             "/web/api/auth/google/callback", "/web/api/auth/unknown", "/web/api/lang/fr", "/web/api/home/unknown", "/web/api/home/memory/x",
             "/web/api/home/friends/a/b", "/web/api/home/gates/a/b", "/web/api/home/../owner", "/web/api/home/",
             "/web/api/connect/short", "/web/api/remote/consent/short", "/web/api/mcp", "/web/api/web/api/home",
             "/install/", "/install/0.1.0/", "/install/0.1/knowslink-setup.ps1", "/install/0.1.0/a/knowslink-setup.ps1", "/install/0.1.0/other.txt",
             # Exact names only: other knowslink-* names and the other extensions of the five names stay closed.
             "/install/0.1.0/knowslink-other.ps1", "/install/0.1.0/knowslink-other.zip", "/install/0.1.0/knowslink-setup.zip", "/install/0.1.0/knowslink-setup.tar.gz",
             "/install/0.1.0/knowslink-claude-plugin.ps1", "/install/0.1.0/knowslink-grok-plugin.zip", "/install/0.1.0/knowslink-orca-linux.zip",
             "/install/0.1.0/knowslink-orca-linux.sh", "/install/0.1.0/knowslink-orca-linux.tar.gz.sig", "/install/0.1.0/evil.sh", "/install/0.1.4/knowslink-setup.SH"):
    assert not public.fullmatch(path), f"protected path exposed: {path}"
# Every POST /home route the relay registers must reach it through /web/api (INGRESS-CLAUDE-ROUTINE-001).
routes, unread = [], []
for go in sorted((Path(__file__).resolve().parents[1] / "internal/relay").glob("*.go")):
    if go.name.endswith("_test.go"):
        continue
    text = go.read_text(encoding="utf-8")
    for hit in re.finditer(r'"POST (/home[^"]*)"(\+(\w+))?', text):
        if not hit.group(2):
            routes.append(re.sub(r"\{\w+\}", "g_1", hit.group(1)))
            continue
        loops = list(re.finditer(r"for _, (\w+) := range \[\]string\{([^}]*)\} \{", text[:hit.start()]))
        if loops and loops[-1].group(1) == hit.group(3) and "}" not in text[loops[-1].end():hit.start()]:
            routes += [hit.group(1) + name for name in re.findall(r'"([^"]+)"', loops[-1].group(2))]
        else:
            unread.append(f"{go.name}:{text.count(chr(10), 0, hit.start()) + 1}")
assert not unread, f"POST /home registration this check cannot read: {unread}"
assert len(routes) > 20, f"too few POST /home routes found: {len(routes)}"
missing = [r for r in routes if not public.fullmatch("/web/api" + r)]
assert not missing, f"web paths the relay registers but the ingress blocks: {missing}"
for path in ("/web/api/home/claude-routine-x", "/web/api/home/claude-routine-set/x", "/web/api/home/routine-setx"):
    assert not public.fullmatch(path), f"protected path exposed: {path}"
assert "hostname: link.knowslog.com" in source and "service: http://relay:8080" in source
assert "required: false" in source
# --dist <web/dist>: every built file must be one the public rule serves, and every name the page and chunks load must exist
# (WEB-ASSET-404-001: container.stylex-*.js was built, embedded and 404 outside). A missing build fails, never passes.
if len(sys.argv) == 3 and sys.argv[1] == "--dist":
    dist = Path(sys.argv[2])
    assert (dist / "index.html").is_file(), f"no web build at {dist}: run npm run build in web/ first"
    built = sorted(f.relative_to(dist).as_posix() for f in dist.rglob("*") if f.is_file() and f.name != "index.html")
    assert built, f"no built assets under {dist}"
    blocked = [f for f in built if not public.fullmatch("/" + f)]
    assert not blocked, f"built files the public ingress answers 404 for: {blocked}"
    page = (dist / "index.html").read_text(encoding="utf-8")
    loaded = set(re.findall(r'(?:src|href)="/(assets/[^"]+)"', page))
    for f in built:
        if f.endswith(".js"):
            loaded |= {"assets/" + m for m in re.findall(r'["\'`](?:\./|/?assets/)([^"\'`/]+\.(?:js|css))["\'`]', (dist / f).read_text(encoding="utf-8"))}
    assert len(loaded) > 1, "found no file names the page loads; check the reference scan"
    missing = sorted(loaded - set(built))
    assert not missing, f"names the page or chunks load that the build lacks: {missing}"
    print(f"Web build: {len(built)} files, all served by the public ingress; {len(loaded)} loaded names all present")
elif sys.argv[1:]:
    raise SystemExit("usage: check_public_ingress.py [--dist <web/dist>]")
print("Public ingress: Google/member and policy paths only; owner, administrative APIs and trial remain outside this rule")

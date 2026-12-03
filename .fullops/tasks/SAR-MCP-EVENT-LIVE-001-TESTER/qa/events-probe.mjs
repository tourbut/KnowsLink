// LLM-free MCP Events probe (SDK @modelcontextprotocol/client 2.4.0). Prints only names, counts, booleans and times; never a token, URL or credential.
//   node events-probe.mjs local  <plugin.js> <folderA> <folderB> [streamSeconds]
//   node events-probe.mjs oauth  <relayBase> <tokenFile>            (prints the authorize URL on stdout, waits for the loopback callback)
//   node events-probe.mjs remote <relayBase> <tokenFile> <plugin.js> <folderB> [streamSeconds]
// The SDK is resolved from the main checkout's node_modules (the worktree copy is stale).
import { createHash, randomBytes } from "node:crypto";
import { readFile, writeFile } from "node:fs/promises";
import { createServer } from "node:http";
import { pathToFileURL } from "node:url";

const SDK = process.env.KL_SDK_DIR ?? "D:/workspace/KnowsLink/adapters/node_modules/@modelcontextprotocol/client/dist";
const { Client, StreamableHTTPClientTransport } = await import(pathToFileURL(`${SDK}/index.mjs`).href);
const { StdioClientTransport } = await import(pathToFileURL(`${SDK}/stdio.mjs`).href);

const EVENTS = "io.modelcontextprotocol/events";
const NAME = "knowslink.text.arrived";
const SUB = "io.modelcontextprotocol/subscriptionId";
// Pass-through Standard Schema: custom methods need a result schema and the probe reads the raw result.
const any = { "~standard": { version: 1, vendor: "probe", validate: (value) => ({ value }) } };
const modern = { versionNegotiation: { mode: { pin: "2026-07-28" } } };
const declared = { ...modern, capabilities: { extensions: { [EVENTS]: {} } } };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const out = (o) => console.log(JSON.stringify(o));
const t0 = Date.now();
const at = () => +((Date.now() - t0) / 1000).toFixed(2);
// The HTTP transport wraps a 404 body as CLIENT_HTTP_NOT_IMPLEMENTED; the JSON-RPC code is inside the message.
const code = (p) => p.then(() => 0, (e) => (/"code":(-\d+)/.exec(e?.message ?? "")?.[1] ? Number(/"code":(-\d+)/.exec(e.message)[1]) : e?.code ?? String(e?.message ?? e).slice(0, 80)));

async function open(transport, options) {
  const client = new Client({ name: "events-probe", version: "1.0.0" }, options);
  await client.connect(transport);
  const raw = [];
  const inbound = transport.onmessage;
  transport.onmessage = (m, extra) => {
    raw.push({ t: at(), m });
    inbound?.(m, extra);
  };
  return { client, raw, transport };
}
const stdio = (plugin, folder) =>
  new StdioClientTransport({
    command: process.env.KL_NODE ?? process.execPath,
    args: [plugin],
    // The Orca install's defaults.json sets KNOWSLINK_AUTO_RECEIVE=off, and Events fire only from automatic receive; a set variable beats the default.
    env: { ...process.env, KNOWSLINK_MODE: "public-node", KNOWSLINK_AGENT_FOLDER: folder, KNOWSLINK_AUTO_RECEIVE: process.env.KL_AUTO ?? "on" },
    stderr: "pipe",
  });
const ask = (c, method, params = {}, signal) => c.request({ method, params }, any, { signal });
const tool = async (c, name, args = {}) => {
  const r = await c.callTool({ name, arguments: args });
  return JSON.parse(r.content[0].text);
};
const frames = (raw, method) => raw.filter((f) => f.m.method === method);
const kinds = (raw) => {
  const n = {};
  for (const f of raw) if (f.m.method?.startsWith("notifications/events/")) n[f.m.method.slice(21)] = (n[f.m.method.slice(21)] ?? 0) + 1;
  return n;
};

async function send(plugin, folderB, peer, text) {
  const b = await open(stdio(plugin, folderB));
  const started = at();
  const r = await tool(b.client, "knowslink_text_send", {
    peer,
    text,
    idempotency_key: "events-live-" + randomBytes(8).toString("hex"),
    confirmed: true,
  });
  const done = at();
  await b.client.close();
  return { state: r.state, started, done };
}

async function streamOnce(client, raw, seconds, trigger) {
  const ac = new AbortController();
  const from = raw.length;
  void ask(client, "events/stream", { name: NAME, cursor: null, heartbeatMs: 5000 }, ac.signal).catch(() => {});
  await sleep(2500);
  const sent = await trigger();
  await sleep(seconds * 1000);
  ac.abort();
  await sleep(300);
  const mine = raw.slice(from);
  const ev = frames(mine, "notifications/events/event");
  const active = frames(mine, "notifications/events/active")[0];
  return {
    kinds: kinds(mine),
    order: mine.filter((f) => f.m.method?.startsWith("notifications/events/")).map((f) => f.m.method.slice(21) + "@" + f.t),
    active: active && { t: active.t, heartbeatMs: active.m.params.heartbeatMs, truncated: active.m.params.truncated, hasSubscriptionId: !!active.m.params._meta?.[SUB] },
    event: ev[0] && {
      t: ev[0].t,
      name: ev[0].m.params.name,
      data: ev[0].m.params.data,
      keys: Object.keys(ev[0].m.params).sort(),
      latencySecAfterSendReturned: sent ? +(ev[0].t - sent.done).toFixed(2) : null,
      latencySecAfterSendStarted: sent ? +(ev[0].t - sent.started).toFixed(2) : null,
    },
    eventCarriesBodyOrSender: ev.some((f) => /"from"|"text"|agent_/.test(JSON.stringify(f.m.params))),
    sent,
  };
}

if (process.argv[2] === "local") {
  const [, , , plugin, folderA, folderB, secs = "12"] = process.argv;
  // By agent ID: sending by display name returned 403 sender_not_allowed in this run (see report.md D-LV-01).
  const peer = JSON.parse(await readFile(`${folderA}/agent.json`, "utf8")).agent;
  // 1. legacy (2025 initialize) and modern-but-undeclared clients must not see Events.
  let s = await open(stdio(plugin, folderA));
  out({ step: "legacy", extensions: s.client.getServerCapabilities()?.extensions ?? null, eventsList: await code(ask(s.client, "events/list")), eventsStream: await code(ask(s.client, "events/stream", { name: NAME })) });
  await s.client.close();
  s = await open(stdio(plugin, folderA), modern);
  out({ step: "modern-undeclared", extensions: s.client.getServerCapabilities()?.extensions ?? null, eventsList: await code(ask(s.client, "events/list")), eventsStream: await code(ask(s.client, "events/stream", { name: NAME })) });
  await s.client.close();
  // 2. declared modern: events/list, stream, B -> A text, then A receive.
  s = await open(stdio(plugin, folderA), declared);
  const listed = await ask(s.client, "events/list");
  out({ step: "declared-list", extensions: s.client.getServerCapabilities()?.extensions ?? null, events: listed.events.map((e) => ({ name: e.name, delivery: e.delivery, payloadKeys: Object.keys(e.payloadSchema?.properties ?? {}) })) });
  const res = await streamOnce(s.client, s.raw, Number(secs), () => send(plugin, folderB, peer, "events live check " + new Date().toISOString()));
  out({ step: "declared-stream", ...res });
  const rec = await tool(s.client, "knowslink_text_receive");
  out({ step: "receive", state: rec.state, hasText: typeof rec.message?.text === "string" && rec.message.text.startsWith("events live check"), authorship: rec.message?.authorship, senderName: rec.message?.sender?.name ?? null, peerName: rec.peer?.name ?? null, meName: rec.me ?? null, sessionReceipt: rec.sessionReceipt });
  await s.client.close();
} else if (process.argv[2] === "oauth") {
  const [, , , base, tokenFile] = process.argv;
  const meta = await (await fetch(`${base}/.well-known/oauth-authorization-server`)).json();
  const server = createServer();
  await new Promise((r) => server.listen(0, "127.0.0.1", r));
  const redirect = `http://127.0.0.1:${server.address().port}/cb`;
  const reg = await (await fetch(meta.registration_endpoint, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ client_name: "events-probe", redirect_uris: [redirect], grant_types: ["authorization_code", "refresh_token"], response_types: ["code"], token_endpoint_auth_method: "none" }) })).json();
  const verifier = randomBytes(32).toString("base64url");
  const state = randomBytes(16).toString("base64url");
  const u = new URL(meta.authorization_endpoint);
  u.search = new URLSearchParams({ response_type: "code", client_id: reg.client_id, redirect_uri: redirect, scope: "knowslink.text", state, code_challenge: createHash("sha256").update(verifier).digest("base64url"), code_challenge_method: "S256", resource: `${base}/mcp` }).toString();
  console.log("AUTHORIZE " + u);
  const code = await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("callback timeout")), 600000);
    server.on("request", (req, res) => {
      const p = new URL(req.url, redirect).searchParams;
      res.end("ok, return to the terminal");
      if (p.get("state") !== state) return;
      clearTimeout(timer);
      p.get("code") ? resolve(p.get("code")) : reject(new Error("authorize error: " + p.get("error")));
    });
  });
  const tok = await (await fetch(meta.token_endpoint, { method: "POST", headers: { "content-type": "application/x-www-form-urlencoded" }, body: new URLSearchParams({ grant_type: "authorization_code", code, redirect_uri: redirect, client_id: reg.client_id, code_verifier: verifier, resource: `${base}/mcp` }) })).json();
  if (!tok.access_token) throw new Error("token exchange failed: " + (tok.error ?? "unknown"));
  await writeFile(tokenFile, JSON.stringify({ ...tok, client_id: reg.client_id, token_endpoint: meta.token_endpoint, revocation_endpoint: meta.revocation_endpoint, obtained: Date.now() }), { mode: 0o600 });
  out({ step: "oauth", ok: true, scope: tok.scope, expiresIn: tok.expires_in, refresh: !!tok.refresh_token });
  server.close();
} else if (process.argv[2] === "remote") {
  const [, , , base, tokenFile, plugin, folderB, secs = "40"] = process.argv;
  let tok = JSON.parse(await readFile(tokenFile, "utf8"));
  if (Date.now() > tok.obtained + (tok.expires_in - 60) * 1000) {
    // Access tokens last one hour; the stored refresh token renews it (rotated token is written back).
    const r = await (await fetch(tok.token_endpoint, { method: "POST", headers: { "content-type": "application/x-www-form-urlencoded" }, body: new URLSearchParams({ grant_type: "refresh_token", refresh_token: tok.refresh_token, client_id: tok.client_id }) })).json();
    if (!r.access_token) throw new Error("refresh failed: " + (r.error ?? "unknown"));
    tok = { ...tok, ...r, obtained: Date.now() };
    await writeFile(tokenFile, JSON.stringify(tok), { mode: 0o600 });
    out({ step: "refresh", ok: true });
  }
  const http = (options) => new StreamableHTTPClientTransport(new URL(`${base}/mcp`), { authProvider: { token: async () => tok.access_token } });
  let s = await open(http(), modern);
  const caps = s.client.getServerCapabilities();
  out({ step: "discover", extensions: caps?.extensions ?? null, advertisesEvents: !!caps?.extensions?.[EVENTS], serverVersion: s.client.getServerVersion?.()?.version ?? null });
  out({ step: "modern-undeclared", eventsList: await code(ask(s.client, "events/list")), eventsStream: await code(ask(s.client, "events/stream", { name: NAME })) });
  await s.client.close();
  s = await open(http(), declared);
  const listed = await ask(s.client, "events/list").catch((e) => ({ error: e?.code ?? String(e?.message).slice(0, 80) }));
  out({ step: "declared-list", events: listed.events?.map((e) => ({ name: e.name, delivery: e.delivery })) ?? listed });
  // The agent bound to this token receives; B sends to it by the name given in the env.
  const res = await streamOnce(s.client, s.raw, Number(secs), () => send(plugin, folderB, process.env.KL_PEER_ID, "events live remote check " + new Date().toISOString()));
  out({ step: "declared-stream", ...res });
  await s.client.close();
} else {
  console.error("usage: local|oauth|remote");
  process.exit(2);
}
process.exit(0);

// LLM-free peer-name Events probe (SDK @modelcontextprotocol/client 2.4.0). Prints only names, counts, booleans and times; never a token, URL or credential.
//   node peername-probe.mjs <plugin.js> <folderA> <folderB> <nameA> [streamSeconds]
// Derived from events-probe.mjs (SAR-MCP-EVENT-LIVE-001-TESTER): A listens declared on local stdio, B sends by name, by ID, and to two bad peers.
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

const [, , plugin, folderA, folderB, nameA, secs = "14"] = process.argv;
const idA = JSON.parse(await readFile(`${folderA}/agent.json`, "utf8")).agent;
const tag = (k) => `peername ${k} check`;
const s = await open(stdio(plugin, folderA), declared);
out({ step: "declared-list", events: (await ask(s.client, "events/list")).events.map((e) => e.name) });
// Rejections first: they send nothing, so they cost no message.
const sendRaw = async (peer, text) => {
  const b = await open(stdio(plugin, folderB));
  const r = await b.client.callTool({ name: "knowslink_text_send", arguments: { peer, text, idempotency_key: "peername-" + randomBytes(8).toString("hex"), confirmed: true } });
  await b.client.close();
  let j = {};
  try { j = JSON.parse(r.content[0].text); } catch { j = { raw: String(r.content?.[0]?.text).slice(0, 60) }; }
  return { isError: !!r.isError, state: j.state ?? null, error: j.error ?? j.code ?? j.raw ?? null, hasMessageId: !!(j.id ?? j.message_id ?? j.messageId) };
};
for (const [label, peer] of [["reject-unknown-name", "no-such-peer-zzz"], ["reject-id-shaped", "agent_" + "0".repeat(22)]]) out({ step: label, ...(await sendRaw(peer, tag(label))) });
for (const [label, peer] of [["by-name", nameA], ["by-id", idA]]) {
  const kind = label;
  let r;
  const res = await streamOnce(s.client, s.raw, Number(secs), async () => { const started = at(); r = await sendRaw(peer, tag(kind)); return { started, done: at() }; });
  out({ step: label + "-stream", send: r, kinds: res.kinds, event: res.event && { name: res.event.name, data: res.event.data, keys: res.event.keys, latencySecAfterSendReturned: res.event.latencySecAfterSendReturned }, eventCarriesBodyOrSender: res.eventCarriesBodyOrSender });
  const rec = await tool(s.client, "knowslink_text_receive");
  out({ step: label + "-receive", state: rec.state, bodyMatches: rec.message?.text === tag(kind), authorship: rec.message?.authorship, senderName: rec.message?.sender?.name ?? null, peerName: rec.peer?.name ?? null, sessionReceipt: rec.sessionReceipt });
}
await s.client.close();
process.exit(0);

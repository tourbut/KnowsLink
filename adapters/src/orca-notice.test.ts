// Arrival-only Orca watch against a fake relay on 127.0.0.1: approval, one ring per message across streams and restarts,
// refresh, one notice per fault, and no request that could pull a message.
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdtemp, readdir, rm, writeFile } from "node:fs/promises";
import { mkdirSync, readFileSync } from "node:fs";
import { createServer, type ServerResponse } from "node:http";
import { connect, type AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { AutoReceiver, Inbox } from "./inbox.js";
import { OFFLINE_MS, WatchFaults, type FaultKind } from "./orca-fault.js";
import {
  noticeConnect,
  noticeFolder,
  noticeWatch,
  readGrant,
} from "./orca-notice.js";
import { reopenPrivateDirectory } from "./private-files.js";
import type { TextTransport } from "./text.js";

const root = await mkdtemp(join(tmpdir(), "knowslink-notice-"));
const until = async (f: () => boolean, what: string) => {
  for (let i = 0; i < 500 && !f(); i++)
    await new Promise((r) => setTimeout(r, 10));
  assert(f(), what);
};
const settle = () => new Promise((r) => setTimeout(r, 150));

// Fake relay. Token values carry "tok-" so a leak is easy to find; live is the one access token streams accept.
const calls: { path: string; body: string; headers: object }[] = [];
let streams: ServerResponse[] = [];
let queue = "";
let live = "tok-access-1";
let tokens = 0;
let refuse = false;
let storedFirst = true; // Each accepted stream found its own token on disk already.
const stored = () =>
  JSON.parse(
    readFileSync(join(root, "notice", "events-grant.json"), "utf8"),
  ) as { access_token: string };
const server = createServer((req, res) => {
  let body = "";
  req.on("data", (c) => (body += c));
  req.on("end", () => {
    const path = req.url!;
    calls.push({ path, body, headers: req.headers });
    const json = (status: number, value: object) =>
      res
        .writeHead(status, { "content-type": "application/json" })
        .end(JSON.stringify(value));
    if (path === "/remote/oauth/register")
      return json(201, { client_id: "client-1" });
    if (path === "/remote/oauth/token") {
      // As the relay: a refresh token works once.
      const spent = new URLSearchParams(body).get("refresh_token");
      if (refuse || (spent && spent !== `tok-refresh-${tokens}`))
        return json(400, { error: "invalid_grant" });
      live = `tok-access-${++tokens}`;
      return json(200, {
        access_token: live,
        refresh_token: `tok-refresh-${tokens}`,
      });
    }
    if (path !== "/v1/text/events") return json(404, {});
    if (req.headers.authorization !== `Bearer ${live}`)
      return json(401, { error: "invalid_auth" });
    storedFirst &&= stored().access_token === live;
    res.writeHead(200, { "content-type": "text/event-stream" });
    res.write("event: ready\ndata: {}\n\n");
    if (queue) res.write(frame());
    streams.push(res);
  });
});
const frame = () =>
  `event: arrival\ndata: {"queue":"0123456789abcdef"}\nqueued: ${queue}\n\n`;
const of = (path: string) => calls.filter((c) => c.path === path);
// The relay ends each stream after about 55 s; the next one repeats the waiting set.
const nextStream = async () => {
  const n = of("/v1/text/events").length;
  const old = streams;
  streams = [];
  for (const s of old) s.end();
  await until(() => of("/v1/text/events").length > n, "next stream");
  await settle();
};
await new Promise<void>((ok) => server.listen(0, "127.0.0.1", ok));
const relay = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;

const out: object[] = [];
const log = (e: object) => void out.push(e);
const running: AbortController[] = [];
try {
  // 1. Approval: PKCE and state checked, arrival scope only, a wrong callback does not end the flow.
  const folder = join(root, "notice");
  const done = noticeConnect(relay, folder, log);
  await until(() => out.length === 1, "approval URL");
  const url = new URL((out[0] as { url: string }).url);
  const q = url.searchParams;
  assert.equal(q.get("scope"), "knowslink.events");
  assert.equal(q.get("resource"), `${relay}/mcp`);
  const back = (state: string) =>
    fetch(
      `${q.get("redirect_uri")}?code=code-1&state=${state}&iss=${encodeURIComponent(relay)}`,
    );
  assert.equal((await back("wrong")).status, 404);
  // A browser's spare socket must not keep the command waiting.
  const spare = connect(
    Number(new URL(q.get("redirect_uri")!).port),
    "127.0.0.1",
  );
  const closed = new Promise((ok) => spare.once("close", ok));
  spare.on("error", () => {});
  assert.equal((await back(q.get("state")!)).status, 200);
  await done;
  await closed;
  const form = new URLSearchParams(of("/remote/oauth/token")[0]!.body);
  assert.equal(form.get("scope"), "knowslink.events");
  assert.equal(
    createHash("sha256").update(form.get("code_verifier")!).digest("base64url"),
    q.get("code_challenge"),
  );
  assert.equal((await readGrant(folder)).refresh_token, "tok-refresh-1");
  assert(await noticeFolder(folder));
  assert.deepEqual(await readdir(folder), ["events-grant.json"]);
  // A folder that already holds an agent's key stays as it is.
  const used = join(root, "agent");
  await reopenPrivateDirectory(used);
  await writeFile(join(used, "agent.json"), "{}");
  await assert.rejects(
    noticeConnect(relay, used, log),
    /^Error: notice_folder_in_use$/,
  );

  // 2. One ring per message: a repeat, a smaller queue and a restart stay silent; a failed ring comes back.
  const rings: [number, number][] = [];
  const notices: FaultKind[] = [];
  let accept = true;
  const run = (idleMs?: number) => {
    const c = new AbortController();
    running.push(c);
    const ended = noticeWatch(
      folder,
      async (fresh, waiting) => {
        rings.push([fresh, waiting]);
        return accept;
      },
      new WatchFaults(
        folder,
        async (kind) => {
          notices.push(kind);
          return true;
        },
        log,
      ),
      c.signal,
      10,
      idleMs,
    );
    return async () => {
      c.abort();
      await ended;
      streams = [];
    };
  };
  let stop = run();
  await until(() => streams.length === 1, "stream");
  assert.match(
    JSON.stringify(of("/v1/text/events")[0]!.headers),
    /"x-knowslink-arrival-marks":"1"/,
  );
  queue = "aaaaaaaa,bbbbbbbb";
  streams[0]!.write(frame());
  await until(() => rings.length === 1, "first ring");
  assert.deepEqual(rings, [[2, 2]]);
  await settle();
  await nextStream();
  queue = "bbbbbbbb";
  streams[0]!.write(frame());
  await settle();
  await stop();
  stop = run();
  await until(() => streams.length === 1, "stream after a restart");
  await settle();
  assert.equal(rings.length, 1, "repeat, shrink and restart stay silent");
  accept = false;
  queue = "bbbbbbbb,cccccccc";
  streams[0]!.write(frame());
  await until(() => rings.length === 2, "ring for the new one");
  accept = true;
  await settle();
  await nextStream();
  assert.deepEqual(rings.slice(1), [
    [1, 2],
    [1, 2],
  ]);
  await nextStream();
  assert.equal(rings.length, 3, "rung once Orca took it");

  // 3. An expired access token refreshes once and stores the new pair before use.
  live = "gone";
  await nextStream();
  await until(() => streams.length === 1, "stream after a refresh");
  assert.equal((await readGrant(folder)).refresh_token, "tok-refresh-2");
  assert(storedFirst, "stored before use");
  assert.deepEqual(notices, []);

  // 3a. A stream that goes silent without closing is given up after the idle time, not when the socket dies.
  await stop();
  stop = run(300);
  await until(() => streams.length === 1, "stream with a short idle time");
  await until(() => streams.length === 2, "reconnected after the silence");
  await stop();

  // 3b. Broken or unwritable state on disk neither stops the watch nor rings twice.
  const seenFile = join(folder, "notice-seen.json");
  await writeFile(seenFile, "");
  await writeFile(join(folder, "watch-fault.json"), "");
  const rung = rings.length;
  stop = run();
  await until(() => rings.length === rung + 1, "rings with a broken file");
  await stop();
  await rm(seenFile);
  mkdirSync(seenFile);
  stop = run();
  await until(() => rings.length === rung + 2, "rings with no writable file");
  await nextStream();
  await nextStream();
  assert.equal(rings.length, rung + 2, "once per run at most");
  await rm(seenFile, { recursive: true });

  // 4. A revoked grant: one notice for the fault, also across a restart; the refused token is sent once per run; a new
  // approval takes over by itself.
  const before = of("/remote/oauth/token").length;
  live = "gone";
  refuse = true;
  await nextStream();
  await until(() => notices.length === 1, "auth notice");
  await settle();
  assert.equal(of("/remote/oauth/token").length, before + 1);
  await stop();
  stop = run();
  await until(
    () => of("/remote/oauth/token").length === before + 2,
    "tried after a restart",
  );
  await settle();
  assert.deepEqual(notices, ["auth"]);
  refuse = false;
  live = "tok-access-9";
  const g = await readGrant(folder);
  await writeFile(
    join(folder, "events-grant.json"),
    JSON.stringify({ ...g, refresh_token: "tok-r9", access_token: live }),
  );
  await until(() => streams.length === 1, "stream after a new approval");
  await settle();
  assert(out.some((e) => JSON.stringify(e).includes("recovered")));
  await stop();

  // 5. Only the grant and arrival routes were ever asked, and nothing printed holds a token.
  assert.deepEqual([...new Set(calls.map((c) => c.path))].sort(), [
    "/remote/oauth/register",
    "/remote/oauth/token",
    "/v1/text/events",
  ]);
  assert.doesNotMatch(JSON.stringify(out), /tok-|code-1/);

  // 6. A lost relay: silent under OFFLINE_MS, then once; a failed notice is retried; a restart keeps the state; a fault
  // that heals and returns within the hour stays silent.
  let now = 1e12;
  let sent = 0;
  let orca = false;
  const faults = () =>
    new WatchFaults(
      root,
      async () => {
        sent++;
        return orca;
      },
      () => {},
      () => now,
    );
  let f = faults();
  await f.failed("offline", "ECONNREFUSED");
  now += OFFLINE_MS - 1;
  await f.failed("offline", "ECONNREFUSED");
  assert.equal(sent, 0);
  now += 1;
  await f.failed("offline", "ECONNREFUSED");
  orca = true;
  await f.failed("offline", "ECONNREFUSED");
  assert.equal(sent, 2, "retried until Orca took it");
  f = faults();
  now += 10 * OFFLINE_MS;
  await f.failed("offline", "timeout");
  assert.equal(sent, 2, "same fault after a restart");
  await f.ok();
  await f.failed("offline", "timeout");
  now += OFFLINE_MS;
  await f.failed("offline", "timeout");
  assert.equal(sent, 2, "back within the hour");
  now += 3600000;
  await f.failed("offline", "timeout");
  assert.equal(sent, 3, "still down after it");
  // A network loss during a days-old refusal starts its own five minutes.
  await f.ok();
  await f.failed("auth", "invalid_grant");
  assert.equal(sent, 4);
  now += 3 * 86400000;
  await faults().failed("offline", "ENOTFOUND");
  assert.equal(sent, 4, "first network error after the refusal");
  await faults().failed("auth", "invalid_grant");
  now += 86400000;
  await faults().failed("offline", "ENOTFOUND");
  assert.equal(sent, 4, "and again after the next restart");

  // 7. The pulling watch reports each pull's health, so a refused key is no longer silent.
  const inboxFolder = join(root, "inbox");
  await reopenPrivateDirectory(inboxFolder);
  let error: string | null = "relay HTTP 401 invalid_auth";
  const auto = new AutoReceiver(
    {
      receive: async () => {
        if (error) throw new Error(error);
        return null;
      },
    } as unknown as TextTransport,
    await Inbox.open(inboxFolder),
    async () => {},
    null,
    10,
    "poll",
  );
  const health: (string | null)[] = [];
  auto.onHealth = async (e) => void health.push(e);
  auto.start();
  await until(() => health.length > 0, "health");
  assert.equal(health[0], "relay HTTP 401 invalid_auth");
  error = null;
  await until(() => health.includes(null), "recovered");
  auto.stop();
  process.stdout.write(
    "PASS: orca notice approval, ring once across streams and restarts, refresh, one notice per fault, no pull route\n",
  );
} finally {
  for (const c of running) c.abort();
  server.closeAllConnections();
  server.close();
  await rm(root, { recursive: true, force: true });
}

// Arrival-only Orca watch: for a bot that reads through the KnowsLink remote MCP connector. It holds an OAuth grant with
// scope knowslink.events, which opens GET /v1/text/events and nothing else, so it can never pull, read or ACK a message.
// Logs and notices carry counts and codes only: no token, message text, sender or ID.
import { createHash, randomBytes } from "node:crypto";
import { mkdir, readFile } from "node:fs/promises";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { dirname, join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { relayBase } from "./core.js";
import type { WatchFaults } from "./orca-fault.js";
import {
  PrivateFolderError,
  exists,
  privatePaths,
  reopenPrivateDirectory,
  writeWhole,
} from "./private-files.js";

const SCOPE = "knowslink.events";
const GRANT = "events-grant.json";
const SEEN = "notice-seen.json";
const IDLE_MS = 65000; // The relay sends a heartbeat every 15 s; silence past this means a dead connection.
const SEEN_MS = 7200000; // Longer than any message waits (1 hour).
const APPROVE_MS = 600000;

type Grant = {
  relay: string;
  client_id: string;
  refresh_token: string;
  access_token: string;
};
// The owner must approve again, or the relay no longer accepts this grant.
class Refused extends Error {}

export async function readGrant(folder: string): Promise<Grant> {
  await privatePaths([
    [folder, true],
    [join(folder, GRANT), false],
  ]);
  const g = JSON.parse(await readFile(join(folder, GRANT), "utf8")) as Grant;
  for (const k of ["client_id", "refresh_token", "access_token"] as const)
    if (typeof g[k] !== "string") throw new Error("invalid events grant");
  return { ...g, relay: relayBase(g.relay) };
}
// Which kind of watch a folder holds: notice-connect made it, or setup-connect (agent.json).
export const noticeFolder = (folder: string) => exists(join(folder, GRANT));
const save = (folder: string, name: string, value: object) =>
  writeWhole(
    join(folder, name),
    join(folder, `${name}.${process.pid}.tmp`),
    JSON.stringify(value),
  );

async function token(
  relay: string,
  client: string,
  form: Record<string, string>,
): Promise<Grant> {
  const r = await fetch(`${relay}/remote/oauth/token`, {
    method: "POST",
    headers: { accept: "application/json" },
    body: new URLSearchParams({
      ...form,
      client_id: client,
      resource: `${relay}/mcp`,
      scope: SCOPE,
    }),
    redirect: "error",
    signal: AbortSignal.timeout(30000),
  });
  const b = (await r.json().catch(() => ({}))) as Record<string, unknown>;
  if (r.status === 400 && b.error === "invalid_grant")
    throw new Refused("invalid_grant");
  if (
    !r.ok ||
    typeof b.access_token !== "string" ||
    typeof b.refresh_token !== "string"
  )
    throw new Error(`token HTTP ${r.status}`);
  return {
    relay,
    client_id: client,
    refresh_token: b.refresh_token,
    access_token: b.access_token,
  };
}

// Refresh spends the old refresh token and a spent one ends the grant, so the new one is stored before it is used.
// shortcut: an answer lost after the relay rotated still ends the grant and needs a new approval; the relay would have
// to accept the previous token once to close that.
async function refresh(folder: string, g: Grant): Promise<Grant> {
  const next = await token(g.relay, g.client_id, {
    grant_type: "refresh_token",
    refresh_token: g.refresh_token,
  });
  // A connect that finished meanwhile stored a newer grant: keep that one.
  const disk = await readGrant(folder).catch(() => g);
  if (disk.refresh_token !== g.refresh_token) return disk;
  // The old token is spent: a file another program holds for a moment (Windows) must not cost the grant.
  for (let i = 0; ; i++)
    try {
      await save(folder, GRANT, next);
      return next;
    } catch (e) {
      if (i === 9) throw e;
      await sleep(500);
    }
}

// mail(fresh, waiting) rings the bot; waiting 0 means the relay gave no count.
export type Mail = (fresh: number, waiting: number) => Promise<boolean>;

type Seen = Record<string, number>; // Mark to the time it rang.
const readSeen = (folder: string): Promise<Seen> =>
  readFile(join(folder, SEEN), "utf8")
    .then((t) => JSON.parse(t) as Seen)
    .catch(() => ({}));

// Each stream repeats the whole waiting set as short per-message marks, so only a mark not rung before is new. Marks
// count after a successful ring: a crash in between rings twice rather than never, and a failed ring is tried again on
// the next stream, about a minute later. The file is for the next start only, so failing to write it does not ring again.
async function arrival(folder: string, seen: Seen, frame: string, mail: Mail) {
  const line = /^queued: ?([0-9a-f]{8}(?:,[0-9a-f]{8})*)$/m.exec(frame)?.[1];
  // The relay leaves the marks out past 256 waiting messages: one ring then stands for all of them.
  const marks = line?.split(",") ?? ["many"];
  const now = Date.now();
  const fresh = marks.filter((m) => !(now - (seen[m] ?? 0) < SEEN_MS));
  if (!fresh.length || !(await mail(fresh.length, line ? marks.length : 0)))
    return;
  for (const m of fresh) seen[m] = now;
  for (const m in seen) if (!(now - seen[m]! < SEEN_MS)) delete seen[m];
  await save(folder, SEEN, seen).catch(() => undefined);
}

async function stream(
  g: Grant,
  signal: AbortSignal | undefined,
  idleMs: number,
  onEvent: (kind: string, frame: string) => Promise<void>,
): Promise<number> {
  const c = new AbortController();
  const stop = () => c.abort();
  // Raced with each read: fetch alone may not end a read that hangs on a dead connection (as in text-events.ts).
  const aborted = new Promise<never>((_ok, no) =>
    c.signal.addEventListener("abort", () => no(c.signal.reason as Error)),
  );
  aborted.catch(() => undefined);
  signal?.addEventListener("abort", stop, { once: true });
  let idle = setTimeout(stop, idleMs);
  let reader: ReadableStreamDefaultReader<Uint8Array> | undefined;
  try {
    const r = await fetch(`${g.relay}/v1/text/events`, {
      headers: {
        Authorization: `Bearer ${g.access_token}`,
        Accept: "text/event-stream",
        "X-Knowslink-Arrival": "queue",
        "X-Knowslink-Arrival-Marks": "1",
      },
      redirect: "error",
      signal: c.signal,
    });
    if (
      r.status !== 200 ||
      !r.body ||
      !r.headers.get("content-type")?.startsWith("text/event-stream")
    ) {
      await r.body?.cancel();
      return r.status === 200 ? 502 : r.status;
    }
    const decoder = new TextDecoder();
    let buffer = "";
    reader = r.body.getReader();
    while (true) {
      const chunk = await Promise.race([reader.read(), aborted]);
      if (chunk.done) return 200;
      clearTimeout(idle);
      idle = setTimeout(stop, idleMs);
      buffer += decoder.decode(chunk.value, { stream: true });
      for (let i; (i = buffer.indexOf("\n\n")) >= 0; ) {
        const frame = buffer.slice(0, i);
        buffer = buffer.slice(i + 2);
        await onEvent(/^event: ?(.*)$/m.exec(frame)?.[1] ?? "", frame);
      }
      if (buffer.length > 4096) throw new Error("arrival frame too large");
    }
  } finally {
    clearTimeout(idle);
    void reader?.cancel().catch(() => undefined);
    signal?.removeEventListener("abort", stop);
  }
}

// Runs until signal aborts. The grant is read from disk each round, so a new approval takes over without a restart.
export async function noticeWatch(
  folder: string,
  mail: Mail,
  faults: WatchFaults,
  signal?: AbortSignal,
  waitMs = 1000,
  idleMs = IDLE_MS,
): Promise<void> {
  const seen = await readSeen(folder);
  let failures = 0;
  let ready: boolean;
  let dead = ""; // The refresh token the relay refused; sending it again cannot help.
  const onEvent = async (kind: string, frame: string) => {
    if (kind === "ready") {
      ready = true;
      await faults.ok().catch(() => undefined);
    } else if (kind === "arrival") await arrival(folder, seen, frame, mail);
  };
  while (!signal?.aborted) {
    ready = false;
    try {
      let g = await readGrant(folder);
      if (g.refresh_token === dead) throw new Refused("invalid_grant");
      let status = await stream(g, signal, idleMs, onEvent);
      if (status === 401) {
        try {
          g = await refresh(folder, g);
        } catch (e) {
          if (e instanceof Refused) dead = g.refresh_token;
          throw e;
        }
        status = await stream(g, signal, idleMs, onEvent);
      }
      if (status === 401 || status === 403)
        throw new Refused(`stream HTTP ${status}`);
      if (status !== 200) throw new Error(`stream HTTP ${status}`);
      if (!ready) throw new Error("stream closed");
      failures = 0;
    } catch (e) {
      if (signal?.aborted) return;
      failures++;
      const code = errorCode(e);
      await faults
        .failed(
          e instanceof Refused || code === "no_grant" ? "auth" : "offline",
          code,
        )
        .catch(() => undefined); // A full disk must not end the watch.
    }
    // The relay ends each stream after about 55 s: reconnect at once, back off up to 60 s after failures.
    await sleep(
      failures
        ? Math.min(60 * waitMs, waitMs * 2 ** Math.min(failures - 1, 6))
        : Math.random() * (waitMs / 2),
      undefined,
      { signal },
    ).catch(() => undefined);
  }
}
// Fixed texts of this file and socket codes only; anything else could quote a URL or a header.
function errorCode(e: unknown): string {
  const { name, message, cause } = e as Error & { cause?: { code?: unknown } };
  if (name === "AbortError" || name === "TimeoutError") return "timeout";
  if (e instanceof PrivateFolderError) return "private_folder";
  if ((e as NodeJS.ErrnoException).code === "ENOENT") return "no_grant";
  if (/^(invalid_grant|stream closed|(token|stream) HTTP \d{3})$/.test(message))
    return message;
  return typeof cause?.code === "string" && /^[A-Z_]{1,40}$/.test(cause.code)
    ? cause.code
    : "failed";
}

// The owner approves in the browser and picks the agent that is already connected through the remote connector. The
// approval makes no new agent, key or connection.
export async function noticeConnect(
  relay: string,
  folder: string,
  show: (event: object) => void,
): Promise<void> {
  relay = relayBase(relay);
  if (await exists(join(folder, "agent.json")))
    throw new Error("notice_folder_in_use");
  await mkdir(dirname(folder), { recursive: true, mode: 0o700 });
  await reopenPrivateDirectory(folder);
  const verifier = randomBytes(32).toString("base64url");
  const state = randomBytes(16).toString("base64url");
  const server = createServer();
  await new Promise<void>((ok, no) =>
    server.once("error", no).listen(0, "127.0.0.1", ok),
  );
  try {
    const redirect = `http://127.0.0.1:${(server.address() as AddressInfo).port}/callback`;
    const r = await fetch(`${relay}/remote/oauth/register`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        client_name: "KnowsLink Orca notices",
        redirect_uris: [redirect],
        grant_types: ["authorization_code", "refresh_token"],
        response_types: ["code"],
        token_endpoint_auth_method: "none",
      }),
      redirect: "error",
      signal: AbortSignal.timeout(30000),
    });
    const { client_id: client } = (await r.json().catch(() => ({}))) as {
      client_id?: unknown;
    };
    if (!r.ok || typeof client !== "string")
      throw new Error(`relay HTTP ${r.status}`);
    const url = new URL(`${relay}/remote/oauth/authorize`);
    url.search = new URLSearchParams({
      response_type: "code",
      client_id: client,
      redirect_uri: redirect,
      code_challenge: createHash("sha256").update(verifier).digest("base64url"),
      code_challenge_method: "S256",
      state,
      resource: `${relay}/mcp`,
      scope: SCOPE,
    }).toString();
    const grant = new Promise<Grant>((ok, no) => {
      setTimeout(() => no(new Error("login expired")), APPROVE_MS).unref();
      let used = false;
      server.on("request", (req, res) => {
        const u = new URL(req.url ?? "/", redirect);
        const q = u.searchParams;
        // Not this approval's callback: keep waiting for the real one.
        if (used || u.pathname !== "/callback" || q.get("state") !== state)
          return void res.writeHead(404).end();
        used = true;
        const code = q.get("iss") === relay && !q.get("error") && q.get("code");
        (code
          ? token(relay, client, {
              grant_type: "authorization_code",
              code,
              redirect_uri: redirect,
              code_verifier: verifier,
            })
          : Promise.reject(new Error("login cancelled"))
        )
          .then(async (g) => {
            await save(folder, GRANT, g);
            return g;
          })
          .then(
            (g) => page(true, () => ok(g)),
            (e: Error) => page(false, () => no(e)),
          );
        const page = (done: boolean, sent: () => void) => {
          if (res.destroyed) return sent(); // The browser left during the exchange.
          res
            .once("close", sent)
            .writeHead(done ? 200 : 400, {
              "content-type": "text/html; charset=utf-8",
              "cache-control": "no-store",
            })
            .end(
              `<!doctype html><meta charset="utf-8"><title>KnowsLink</title><p>${
                done
                  ? "KnowsLink 알림 연결이 끝났습니다. 이 창을 닫으세요."
                  : "KnowsLink 알림 연결에 실패했습니다. 명령을 다시 실행하세요."
              }</p>`,
            );
        };
      });
    });
    show({ event: "approve", url: url.href, minutes: APPROVE_MS / 60000 });
    await grant;
    show({ event: "connected", scope: SCOPE });
  } finally {
    server.close();
    server.closeAllConnections(); // A browser keeps spare sockets open.
  }
}

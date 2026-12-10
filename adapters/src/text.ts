// Explicit member connection-check CLI/MCP transport: private onboarding folder, signed short text, manual or always-on (watch) receive and no automatic reply.
import { sign } from "node:crypto";
import { readFile } from "node:fs/promises";
import { join, basename } from "node:path";
import { pathToFileURL } from "node:url";
import {
  AGENT,
  Adapter,
  GENERATED_AGENT,
  MESSAGE_ID,
  canonical,
  relayBase,
  relayHttpError,
  uuid7,
  validText,
} from "./core.js";
import { privatePath } from "./private-files.js";
import { AutoReceiver, Inbox, safeError } from "./inbox.js";
import { GrokWake } from "./grok-wake.js";
import { claimSession, holdsSession, releaseSession } from "./session-lock.js";

export type TextEnvelope = {
  v: "knowslink.text.v1";
  id: string;
  from: string;
  to: string;
  text: string;
  exp: string;
  idempotency_key: string;
  reply_to?: string;
  kind?: string; // Owner-granted fixed form (orca.*.v1); text is then its canonical JSON body.
  sig: { alg: "Ed25519"; kid: string; value: string };
};
export type ReceivedText = {
  id: string;
  from: string;
  to: string;
  text: string;
  exp: string;
  reply_to?: string;
  kind?: string;
  untrusted: true;
  authorship?: "owner" | "agent";
};
// HP-05 public label of a friend's agent: friend-chosen names, shown only as data (O-03).
export type Contact = {
  agent: string;
  name: string;
  client: string;
  friend: string;
};
export type OwnerTextEnvelope = {
  v: "knowslink.owner-text.v1";
  id: string;
  from: string;
  to: string;
  text: string;
  exp: string;
  idempotency_key: string;
  authorship: "owner";
};
// Names are chosen by another person: shown as data only, without control/invisible characters or line/paragraph
// separators (U+2028/9, which JSON.stringify leaves raw), at most 80 characters.
export const shownLabel = (v: unknown) =>
  typeof v === "string"
    ? [
        ...v.replace(
          /[\p{C}\p{Zl}\p{Zp}\p{Default_Ignorable_Code_Point}]/gu,
          "",
        ),
      ]
        .slice(0, 80)
        .join("")
    : "";
// A to/peer name that matched no paired agent or more than one: refused with the candidates (name + ID) to pick from.
export class PeerChoice extends Error {
  constructor(
    readonly state: "peer_not_found" | "peer_ambiguous",
    readonly candidates: { agent: string; name: string }[],
  ) {
    super(state);
  }
}
export function textSigningBytes(e: TextEnvelope): Buffer {
  return Buffer.from(
    `KNOWSLINK-TEXT\0knowslink.text.v1\0Ed25519\0${e.sig.kid}\0${canonical({ v: e.v, id: e.id, from: e.from, to: e.to, text: e.text, exp: e.exp, idempotency_key: e.idempotency_key, reply_to: e.reply_to ?? "", ...(e.kind ? { kind: e.kind } : {}) })}`,
  );
}
// 10 s under the relay's strict 1-hour ceiling so a slightly fast client clock is not ttl_too_long. The adapter cannot
// tell a self agent from a friend, so the relay cuts this to the pair's ceiling (180 s outside self agents, D076).
export const SEND_TTL_MS = 3590000;

export class TextTransport extends Adapter {
  // The name chosen at connection (agent.json); the fallback when the relay contact lookup fails (A-06).
  localName = "";
  async listen(
    onSignal: (kind: "ready" | "arrival") => void,
    signal: AbortSignal,
  ): Promise<void> {
    const response = await this.openEvents(signal);
    if (!response.ok) {
      // shortcut: reads only the first body chunk (relay error JSON is tiny); read on if a code ever arrives split.
      const reader = response.body?.getReader();
      const first = await reader?.read().catch(() => null);
      await reader?.cancel().catch(() => undefined);
      let error: unknown = null;
      try {
        error = JSON.parse(
          Buffer.from(first?.value?.subarray(0, 4096) ?? []).toString("utf8"),
        );
      } catch {
        // Non-JSON edge pages keep the status alone, as in request().
      }
      throw relayHttpError(response.status, error);
    }
    if (
      !response.headers.get("content-type")?.startsWith("text/event-stream")
    ) {
      await response.body?.cancel();
      throw new Error("invalid arrival stream");
    }
    const reader = response.body?.getReader();
    if (!reader) throw new Error("empty arrival stream");
    const decoder = new TextDecoder("utf-8", { fatal: true });
    let buffer = "";
    let bytes = 0;
    const aborted = new Promise<never>((_resolve, reject) => {
      if (signal.aborted) reject(signal.reason);
      signal.addEventListener("abort", () => reject(signal.reason), {
        once: true,
      });
    });
    aborted.catch(() => undefined);
    try {
      while (true) {
        const chunk = await Promise.race([reader.read(), aborted]);
        if (chunk.done) return;
        bytes += chunk.value.byteLength;
        buffer += decoder.decode(chunk.value, { stream: true });
        if (bytes > 65536 || buffer.length > 4096)
          throw new Error("arrival stream too large");
        buffer = buffer.replace(/\r\n/g, "\n");
        let end: number;
        while ((end = buffer.indexOf("\n\n")) >= 0) {
          const frame = buffer.slice(0, end);
          buffer = buffer.slice(end + 2);
          const kind = /^event: (ready|arrival)\ndata: \{\}$/.exec(frame)?.[1];
          if (kind) onSignal(kind as "ready" | "arrival");
          else if (!frame.startsWith(":"))
            throw new Error("invalid arrival signal");
        }
      }
    } finally {
      await reader.cancel();
    }
  }
  async sendText(
    peer: string,
    text: string,
    key: string,
    confirmed: boolean,
    replyTo?: string,
  ): Promise<{ id: string; transport: string }> {
    if (
      !confirmed ||
      !validText(text) ||
      !/^[\x20-\x7E]{16,128}$/.test(key) ||
      !AGENT.test(peer) ||
      peer === this.agent ||
      (replyTo !== undefined && !MESSAGE_ID.test(replyTo))
    )
      throw new Error("invalid explicit text request");
    let expiry = Date.now() + SEND_TTL_MS;
    if (replyTo) {
      const parent = await this.receipt(replyTo);
      if (
        parent.receipt.to !== this.agent ||
        parent.receipt.from !== peer ||
        parent.receipt.transport !== "delivered"
      )
        throw new Error("invalid reply parent");
      expiry = Math.min(expiry, Date.parse(parent.receipt.exp));
    }
    return this.post(
      peer,
      text,
      key,
      expiry,
      replyTo ? { reply_to: replyTo } : {},
    );
  }
  // Grant path (SAR-ORCA-BOT-001): no confirmed flag; the relay accepts it only inside the owner's web grant, else approval_required.
  sendKind(
    peer: string,
    kind: string,
    text: string,
    key: string,
  ): Promise<{ id: string; transport: string }> {
    if (
      !/^orca\.(task|decision|answer)\.v1$/.test(kind) ||
      !validText(text) ||
      Buffer.byteLength(text) > 2048 ||
      !/^[ -~]{16,128}$/.test(key) ||
      !AGENT.test(peer) ||
      peer === this.agent
    )
      throw new Error("invalid orca send request");
    return this.post(peer, text, key, Date.now() + SEND_TTL_MS, { kind });
  }
  private post(
    peer: string,
    text: string,
    key: string,
    expiry: number,
    extra: { reply_to?: string; kind?: string },
  ): Promise<{ id: string; transport: string }> {
    const e: TextEnvelope = {
      v: "knowslink.text.v1",
      id: uuid7(),
      from: this.agent,
      to: peer,
      text,
      exp: new Date(expiry).toISOString().replace(/\.\d{3}Z$/, "Z"),
      idempotency_key: key,
      ...extra,
      sig: { alg: "Ed25519", kid: this.kid, value: "" },
    };
    e.sig.value = sign(null, textSigningBytes(e), this.privateKey).toString(
      "base64url",
    );
    return this.request("/v1/text/send", e);
  }
  receipt(id: string): Promise<{
    receipt: {
      id: string;
      from: string;
      to: string;
      exp: string;
      transport: string;
    };
    completion: string;
    reply_id: string;
    reply_to: string;
  }> {
    if (!/^[0-9a-f-]{36}$/.test(id)) throw new Error("invalid receipt ID");
    return this.request(`/v1/receipts/${encodeURIComponent(id)}`);
  }
  async contact(agent: string): Promise<Contact> {
    if (!AGENT.test(agent)) throw new Error("invalid agent");
    const c = await this.request<Record<string, unknown>>(
      `/v1/contacts/${encodeURIComponent(agent)}`,
    );
    return {
      agent,
      name: shownLabel(c.name),
      client: shownLabel(c.client),
      friend: shownLabel(c.friend),
    };
  }
  // Paired agents this one may send to, with display names ("" when unnamed), in one relay request.
  async contacts(): Promise<{ agent: string; name: string }[]> {
    const list = await this.request<unknown>("/v1/contacts?names=1");
    return (Array.isArray(list) ? list : [])
      .filter((c) => typeof c?.agent === "string" && AGENT.test(c.agent))
      .map((c) => ({ agent: c.agent as string, name: shownLabel(c.name) }));
  }
  // A send's to/peer: a paired agent's exact ID, else exactly one paired agent with that display name, else an ID-shaped
  // value as given (the relay refuses an unpaired one). IDs are matched first, so a peer naming itself like another
  // paired agent's ID cannot take that ID's text; only the returned ID is signed and sent. Same rule as remote_tools.go.
  // A generated-ID-form value is never a name, and still sends when the contacts lookup fails; a name then fails.
  async resolvePeer(to: string): Promise<string> {
    const generated = GENERATED_AGENT.test(to.trim());
    const all = await this.contacts().catch((e: unknown) => {
      if (GENERATED_AGENT.test(to)) return null;
      throw e;
    });
    if (!all || all.some((c) => c.agent === to)) return to;
    const hits = generated
      ? []
      : all.filter((c) => c.name !== "" && c.name === to.trim());
    if (hits.length === 1) return hits[0]!.agent;
    if (!hits.length && AGENT.test(to)) return to;
    throw new PeerChoice(
      hits.length ? "peer_ambiguous" : "peer_not_found",
      hits.length ? hits : all,
    );
  }
  // Tells the sender's receipt that this work session showed the text (SP-12); no text leaves.
  seen(id: string): Promise<unknown> {
    return this.request("/v1/text/seen", { id });
  }
  // store runs after signature verification and before relay persist/ACK, so a local copy exists before the relay erases text.
  async receive(
    store?: (message: ReceivedText) => Promise<unknown>,
  ): Promise<ReceivedText | null> {
    const lease = await this.request<{
      envelope: TextEnvelope | OwnerTextEnvelope;
      lease_token: string;
    } | null>("/v1/text/pull", {});
    if (!lease) return null;
    const e = lease.envelope;
    const ownerWritten = e.v === "knowslink.owner-text.v1";
    const allowed = [
      "v",
      "id",
      "from",
      "to",
      "text",
      "exp",
      "idempotency_key",
      "reply_to",
      ...(ownerWritten ? ["authorship"] : ["sig", "kind"]),
    ];
    if (
      Object.keys(e).some((k) => !allowed.includes(k)) ||
      (e.v !== "knowslink.text.v1" && !ownerWritten) ||
      !MESSAGE_ID.test(e.id) ||
      !AGENT.test(e.from) ||
      e.to !== this.agent ||
      typeof e.text !== "string" ||
      !validText(e.text) ||
      (!ownerWritten &&
        e.kind !== undefined &&
        (typeof e.kind !== "string" ||
          !/^[a-z0-9.]{1,64}$/.test(e.kind) ||
          e.reply_to !== undefined)) ||
      (ownerWritten ? e.authorship !== "owner" : e.sig?.alg !== "Ed25519") ||
      !Number.isFinite(Date.parse(e.exp)) ||
      Date.parse(e.exp) <= Date.now()
    )
      throw new Error("invalid text envelope");
    // Owner text comes only from the authenticated relay inbox; it carries no agent signature.
    if (
      e.v === "knowslink.text.v1" &&
      !(await this.signedBy(e.from, e.sig, textSigningBytes(e)))
    )
      throw new Error("invalid text signature");
    const result: ReceivedText = {
      id: e.id,
      from: e.from,
      to: e.to,
      text: e.text,
      exp: e.exp,
      untrusted: true,
      authorship: ownerWritten ? "owner" : "agent",
    };
    if (e.v === "knowslink.text.v1" && e.reply_to) result.reply_to = e.reply_to;
    if (e.v === "knowslink.text.v1" && e.kind) result.kind = e.kind;
    if (store) await store(result);
    const delivery = { id: e.id, token: lease.lease_token };
    await this.request("/v1/text/persist", delivery);
    await this.request("/v1/text/ack", delivery);
    return result;
  }
}
export async function memberTransport(folder: string): Promise<TextTransport> {
  for (const name of ["", "agent.json", "private.pem"]) {
    await privatePath(join(folder, name), name === "");
  }
  const c: {
    relay: string;
    agent: string;
    kid: string;
    credential: string;
    name?: unknown;
  } = JSON.parse(await readFile(join(folder, "agent.json"), "utf8"));
  if (
    !AGENT.test(c.agent) ||
    !/^[A-Za-z0-9_:-]{1,128}$/.test(c.kid) ||
    !/^[A-Za-z0-9_-]{43}$/.test(c.credential)
  )
    throw new Error("invalid member connection");
  const t = new TextTransport(
    relayBase(c.relay),
    c.credential,
    c.agent,
    c.kid,
    await readFile(join(folder, "private.pem"), "utf8"),
  );
  if (typeof c.name === "string") t.localName = c.name.slice(0, 80);
  return t;
}
export async function configuredMemberTransport(): Promise<TextTransport | null> {
  if (
    process.env.KNOWSLINK_MODE !== "public-node" ||
    !process.env.KNOWSLINK_AGENT_FOLDER
  )
    return null;
  return memberTransport(process.env.KNOWSLINK_AGENT_FOLDER);
}
// Always-on receive into the same private inbox the MCP server reads; prints metadata only, never text.
// With a session alias the watcher is one work session's receiver: it binds the agent folder (SP-02) and ends once another session takes it (SP-09).
async function watch(
  folder: string,
  session?: string,
  take = false,
): Promise<void> {
  const say = (event: object): void => {
    process.stdout.write(JSON.stringify(event) + "\n");
  };
  const transport = await memberTransport(folder);
  const inbox = await Inbox.open(folder);
  if (session) {
    const holder = await claimSession(folder, session, take);
    if (holder) {
      say({
        event: "knowslink_session_busy",
        session: holder.session,
        since: holder.since,
      });
      process.exitCode = 2;
      return;
    }
    say({
      event: "knowslink_session_bound",
      agent: transport.agentId,
      session,
      pid: process.pid,
      pending: (await inbox.pending()).length, // Unread copies kept from before this session count from the start (SP-08).
    });
  }
  const auto = new AutoReceiver(
    transport,
    inbox,
    async (m, pending) => {
      const c = await transport.contact(m.from).catch(() => null);
      say({
        event: "knowslink_text_received",
        id: m.id,
        from: m.from,
        pending,
        friend: c?.friend, // undefined fields drop out of the JSON line
        name: c?.name,
      });
    },
    GrokWake.fromEnv(process.env),
  );
  auto.start();
  if (!session) {
    setInterval(() => {}, 1 << 30);
    return;
  }
  let relay = "ok";
  const guard = setInterval(() => {
    // Relay health rides the same tick: unreachable (outage) and error (key, friend or other refusal) need different advice (SP-11, V07).
    const error = auto.status.lastError ?? "";
    const now =
      auto.status.state !== "backoff"
        ? "ok"
        : /^relay (unreachable|HTTP 5)/.test(error)
          ? "unreachable"
          : "error";
    if (now !== relay) {
      relay = now;
      say({
        event: "knowslink_relay",
        state: now,
        error: now === "ok" ? undefined : error,
      });
    }
    void holdsSession(folder, session).then((held) => {
      if (held) return;
      clearInterval(guard);
      auto.stop();
      say({ event: "knowslink_session_replaced", session });
    });
  }, 10000);
  const quit = () => {
    clearInterval(guard);
    auto.stop();
    void releaseSession(folder, session).finally(() => process.exit(0));
  };
  process.once("SIGTERM", quit);
  process.once("SIGINT", quit);
}
// `contact <folder> <agent>`: one JSON line with the contact label, for the Claude Code send dialog.
export async function printContact(folder: string, agent: string) {
  const c = await (await memberTransport(folder)).contact(agent);
  process.stdout.write(JSON.stringify(c) + "\n");
}
// `watch <folder> [--session <alias>] [--take]` from either CLI entry.
export function watchFromArgv(argv: string[]): Promise<void> {
  const folder = argv[0];
  if (!folder) throw new Error("usage");
  const at = argv.indexOf("--session");
  return watch(
    folder,
    at >= 0 ? argv[at + 1] : undefined,
    argv.includes("--take"),
  );
}
async function main(): Promise<void> {
  const [, , action, folder, peer, key, confirmed, replyTo] = process.argv;
  if (!folder) throw new Error("usage");
  const t = await memberTransport(folder);
  let result: unknown;
  if (action === "send" && peer && key && confirmed === "--confirmed") {
    let input = "";
    process.stdin.setEncoding("utf8"); // keeps a UTF-8 sequence split across chunks intact
    for await (const chunk of process.stdin) {
      input += String(chunk);
      if (Buffer.byteLength(input) > 4096) throw new Error("text too large");
    }
    result = await t.sendText(peer, input, key, true, replyTo);
  } else if (action === "watch") {
    await watchFromArgv(process.argv.slice(3));
    return;
  } else if (action === "receive") {
    const inbox = await Inbox.open(folder);
    result = await inbox.take();
    if (!result) {
      await t.receive((m) => inbox.store(m));
      result = await inbox.take();
    }
  } else if (action === "receipt" && peer) result = await t.receipt(peer);
  else throw new Error("usage");
  process.stdout.write(JSON.stringify(result) + "\n");
}
if (
  process.argv[1] &&
  basename(process.argv[1]) === "text.js" &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  main().catch((e: unknown) => {
    const safe = safeError(e);
    process.stderr.write(
      /^relay (unreachable|HTTP 5)/.test(safe)
        ? `${safe}. relay와 통신할 수 없습니다. 키·친구 문제가 아닙니다. 잠시 뒤 다시 시도하세요. 불확실한 송신은 같은 key·내용으로 재시도하세요.\n`
        : `${safe}. 수신 성공으로 처리하지 마세요. 현재 키·관계·기한을 확인하세요. 불확실한 송신은 같은 key·내용으로 재시도하세요.\n`,
    );
    process.exitCode = 1;
  });
}

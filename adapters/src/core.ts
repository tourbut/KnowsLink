// One synthetic pull adapter verifies signatures, persists a shared inbox, ACKs, then claims before judgment.
import {
  createHash,
  createPublicKey,
  randomBytes,
  sign,
  verify,
} from "node:crypto";
import { readFile } from "node:fs/promises";

type JSONValue =
  | null
  | boolean
  | number
  | string
  | JSONValue[]
  | { [key: string]: JSONValue };
export function canonical(value: JSONValue): string {
  if (value === null || typeof value !== "object") return JSON.stringify(value);
  if (Array.isArray(value)) return `[${value.map(canonical).join(",")}]`;
  return `{${Object.keys(value)
    .sort()
    .map((key) => `${JSON.stringify(key)}:${canonical(value[key]!)}`)
    .join(",")}}`;
}
export function uuid7(): string {
  const bytes = randomBytes(16);
  bytes.writeUIntBE(Date.now(), 0, 6);
  bytes[6] = (bytes[6]! & 15) | 112;
  bytes[8] = (bytes[8]! & 63) | 128;
  const hex = bytes.toString("hex");
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}
export type Envelope = {
  v: string;
  id: string;
  from: string;
  to: string;
  intent: string;
  body: Record<string, JSONValue>;
  deliver: string;
  exp: string;
  idempotency_key: string;
  reply_to?: string;
  sig: { alg: string; kid: string; value: string };
};
export function signingBytes(envelope: Envelope): Buffer {
  const { sig, ...unsigned } = envelope;
  return Buffer.from(
    `SILENT-AGENT-RELAY\0relay.v1\0Ed25519\0${sig.kid}\0${canonical(unsigned)}`,
  );
}
// Must match internal/relay/protocol.go agentPattern/uuidPattern; no g/y flags, so shared .test() stays stateless.
export const AGENT = /^[a-z][a-z0-9_:-]*$/;
// Must match internal/relay/protocol.go generatedAgentID: a relay-made agent ID, never resolved as a display name.
export const GENERATED_AGENT = /^agent_[0-9a-f]{22}$/;
export const MESSAGE_ID =
  /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export function validText(text: string): boolean {
  return (
    /[^\p{White_Space}]/u.test(text) && // Same blank rule as Go's strings.TrimSpace.
    Buffer.byteLength(text) <= 4096 &&
    !/[\uD800-\uDFFF]/u.test(text)
  );
}
// Public relay error codes: the only body text copied into "relay HTTP <status>[ <code>][ retry_at=…]" (publicFailure reads it back).
const RELAY_CODES = new Set([
  "invalid_auth",
  "sender_not_allowed",
  "human_invite_required",
  "invalid_signature",
  "key_exists",
  "expired",
  "ttl_too_long",
  "idempotency_conflict",
  "id_collision",
  "duplicate_result",
  "invalid_lease",
  "capacity",
  "rate_limited",
  "agent_rate",
  "service_capacity",
  "invalid_schema",
  "approval_required",
  "invalid_json",
  "unavailable",
  "file_too_large",
  "file_name_invalid",
  "file_quota",
  "file_not_found",
  "file_link_invalid",
  "file_size_mismatch",
  "file_digest_mismatch",
  "storage_unavailable",
]);
export function relayHttpError(status: number, body: unknown): Error {
  const e =
    body && typeof body === "object"
      ? (body as {
          error?: unknown;
          retry_at?: unknown;
          error_description?: unknown;
        })
      : {};
  const code =
    typeof e.error === "string" && RELAY_CODES.has(e.error)
      ? ` ${e.error}`
      : "";
  const retry =
    typeof e.retry_at === "string" &&
    /^\d{4}-\d\d-\d\dT\d\d:\d\d(:\d\d(\.\d+)?)?Z$/.test(e.retry_at)
      ? ` retry_at=${e.retry_at}`
      : "";
  // The relay's cause and next step for a known code rides beside the message, which other readers parse; no control or invisible format characters (bidi overrides and the like).
  const description =
    code &&
    typeof e.error_description === "string" &&
    /^[^\p{Cc}\p{Cf}]{1,400}$/u.test(e.error_description)
      ? e.error_description
      : undefined;
  return Object.assign(new Error(`relay HTTP ${status}${code}${retry}`), {
    description,
  });
}
// A relay time as a person reads it: 2026-10-27 01:02 UTC.
export const utcTime = (t: string) => `${t.slice(0, 16).replace("T", " ")} UTC`;
// "[code] cause and next step" when the relay explained its refusal, else "": shown with a failure, never instead of it.
// The relay's "the time shown" names the retry_at relayHttpError already checked, so it follows the text; only these
// codes' texts name a time (capacity says "a few minutes" beside a retry_at 1 s away).
const TIMED = new Set(["rate_limited", "agent_rate"]);
export function relayDetail(e: unknown): string {
  const d = (e as { description?: unknown } | null)?.description;
  const m = String((e as Error)?.message);
  const code = / ([a-z_]+)(?: |$)/.exec(m)?.[1];
  const retry = / retry_at=(\S+)$/.exec(m)?.[1];
  if (typeof d !== "string" || !code) return "";
  return `[${code}] ${d}${retry && TIMED.has(code) ? ` (${utcTime(retry)})` : ""}`;
}
export class Adapter {
  constructor(
    private readonly base: string,
    private readonly credential: string,
    protected readonly agent: string,
    protected readonly kid: string,
    protected readonly privateKey: string,
    private readonly accessHeaders: Record<string, string> = {},
    private readonly timeoutMs = 10000,
  ) {}
  // The agent address is public to friends (HP-05); credential and key stay private.
  get agentId(): string {
    return this.agent;
  }
  request<T>(path: string, body?: unknown, claim?: string): Promise<T> {
    return this.timed(this.timeoutMs, async (signal) => {
      const raw = await this.exchange(path, signal, 65536, {
        method: body === undefined ? "GET" : "POST",
        headers: {
          Authorization: `Bearer ${this.credential}`,
          ...(claim ? { "X-Execution-Claim": claim } : {}),
          "Content-Type": "application/json",
        },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
      return JSON.parse(raw.toString("utf8")) as T;
    });
  }
  // Raw file bytes over a one-time link: always this relay, never with the agent credential. Reads at most max bytes.
  transfer(
    path: string,
    max: number,
    upload?: Buffer<ArrayBuffer>,
  ): Promise<Buffer> {
    if (!/^\/files\/[A-Za-z0-9_-]+$/.test(path))
      return Promise.reject(new Error("file_link_invalid"));
    return this.timed(120000, (signal) =>
      this.exchange(path, signal, max, {
        method: upload ? "PUT" : "GET",
        headers: upload ? { "Content-Type": "application/octet-stream" } : {},
        body: upload,
      }),
    );
  }
  private async timed<T>(
    ms: number,
    task: (signal: AbortSignal) => Promise<T>,
  ): Promise<T> {
    // The timer holds the controller strongly; an inline AbortSignal.timeout() can be garbage-collected and never fire.
    const controller = new AbortController();
    const timer = setTimeout(
      () =>
        controller.abort(
          new DOMException("relay request timed out", "TimeoutError"),
        ),
      ms,
    );
    try {
      return await task(controller.signal);
    } finally {
      clearTimeout(timer);
    }
  }
  // SSE carries only doorbells. Body retrieval keeps the signed JSON request path.
  protected openEvents(signal: AbortSignal): Promise<Response> {
    return fetch(`${this.base}/v1/text/events`, {
      redirect: "error",
      signal,
      headers: {
        ...this.accessHeaders,
        Authorization: `Bearer ${this.credential}`,
        Accept: "text/event-stream",
      },
    });
  }
  private async exchange(
    path: string,
    signal: AbortSignal,
    max: number,
    init: {
      method: string;
      headers: Record<string, string>;
      body?: string | Buffer<ArrayBuffer>;
    },
  ): Promise<Buffer> {
    const response = await fetch(`${this.base}${path}`, {
      ...init,
      redirect: "error",
      signal,
      headers: { ...this.accessHeaders, ...init.headers },
    }).catch((e: unknown) => {
      // No HTTP answer (refused, reset, DNS, refused redirect) is a relay outage, not a key or friend problem (SP-11, V07).
      throw e instanceof TypeError ? new Error("relay unreachable") : e;
    });

    const reader = response.body?.getReader();
    if (!reader) throw new Error("empty relay response");
    // undici reaches the body through a WeakRef to Response, so abort alone may never fail a stalled read.
    const aborted = new Promise<never>((_resolve, reject) => {
      if (signal.aborted) reject(signal.reason);
      signal.addEventListener("abort", () => reject(signal.reason), {
        once: true,
      });
    });
    aborted.catch(() => undefined);
    const chunks: Uint8Array[] = [];
    let size = 0;
    try {
      while (true) {
        const chunk = await Promise.race([reader.read(), aborted]);
        if (chunk.done) break;
        size += chunk.value.byteLength;
        if (size > (response.ok ? max : 65536))
          throw new Error("relay response too large");
        chunks.push(chunk.value);
      }
      const raw = Buffer.concat(chunks);
      if (!response.ok) {
        let error: unknown = null;
        try {
          error = JSON.parse(raw.toString("utf8"));
        } catch {
          // Edge/tunnel pages (cloudflared 502, Cloudflare 530) are not JSON; the status alone still names the outage.
        }
        throw relayHttpError(response.status, error);
      }
      return raw;
    } finally {
      await reader.cancel();
    }
  }
  async send(
    parent: Envelope,
    intent: string,
    body: Record<string, JSONValue>,
    claim: string,
  ): Promise<{ id: string }> {
    const envelope: Envelope = {
      v: "relay.v1",
      id: uuid7(),
      from: this.agent,
      to: intent === "relay.approval.request" ? this.agent : parent.from,
      intent,
      body,
      deliver: intent === "relay.approval.request" ? "human" : "agent",
      exp: parent.exp,
      idempotency_key: randomBytes(24).toString("base64url"),
      reply_to: parent.id,
      sig: { alg: "Ed25519", kid: this.kid, value: "" },
    };
    envelope.sig.value = sign(
      null,
      signingBytes(envelope),
      this.privateKey,
    ).toString("base64url");
    return this.request("/v1/send", envelope, claim);
  }
  protected async verifyRegistry(): Promise<void> {
    const registry = await this.request<{ sha256: string; manifest: string }>(
      "/v1/registry",
    );
    if (
      registry.sha256 !==
        "2b25c6b58fb6b6973de1c9bac19162834cfc9b678a0416ad39e2cffab3cde1e2" ||
      createHash("sha256").update(registry.manifest).digest("hex") !==
        registry.sha256
    )
      throw new Error("invalid registry revision");
  }
  protected async verifyMessage(message: Envelope): Promise<void> {
    if (
      message.to !== this.agent ||
      message.v !== "relay.v1" ||
      message.sig.alg !== "Ed25519"
    )
      throw new Error("invalid envelope");
    if (
      !(await this.signedBy(message.from, message.sig, signingBytes(message)))
    )
      throw new Error("invalid signature");
  }
  protected async signedBy(
    from: string,
    sig: { kid: string; value: string },
    bytes: Buffer,
  ): Promise<boolean> {
    const { public: key } = await this.request<{ public: string }>(
      `/v1/keys/${encodeURIComponent(from)}/${encodeURIComponent(sig.kid)}`,
    );
    const publicKey = createPublicKey({
      key: Buffer.concat([
        Buffer.from("302a300506032b6570032100", "hex"),
        Buffer.from(key, "base64url"),
      ]),
      type: "spki",
      format: "der",
    });
    return verify(null, bytes, publicKey, Buffer.from(sig.value, "base64url"));
  }
  async once(
    gate: boolean,
    onGate: (id: string) => void = (id) =>
      console.info(JSON.stringify({ state: "waiting", gate: id })),
  ): Promise<boolean> {
    await this.verifyRegistry();
    const lease = await this.request<{
      envelope: Envelope;
      lease_token: string;
    } | null>("/v1/pull", {});
    if (!lease) return false;
    const message = lease.envelope;
    await this.verifyMessage(message);
    const delivery = { id: message.id, token: lease.lease_token };
    // Relay's shared Postgres inbox stores the verified immutable bytes before ACK.
    await this.request("/v1/persist", delivery);
    await this.request("/v1/ack", delivery);
    if (message.intent === "relay.result") return true; // Never execute or auto-reply to control results.
    const claim = await this.request<{ claim: string }>("/v1/claim", {
      id: message.id,
    });
    if (gate) {
      const receipt = await this.request<{ receipt: { digest: string } }>(
        `/v1/receipts/${message.id}`,
      );
      const approval = await this.send(
        message,
        "relay.approval.request",
        {
          reason: "judgment_required",
          request_digest: receipt.receipt.digest,
        },
        claim.claim,
      );
      onGate(approval.id);
      while (Date.now() < Date.parse(message.exp)) {
        const result = await this.request<{ state: string }>(
          `/v1/gates/${approval.id}`,
        );
        if (result.state === "approved") {
          await this.request("/v1/gate-consume", {
            id: approval.id,
            claim: claim.claim,
          });
          break;
        }
        if (result.state !== "pending") break;
        await new Promise((resolve) => setTimeout(resolve, 2000));
      }
    }
    await this.request("/v1/authorize", { id: message.id, claim: claim.claim });
    // No disclosure policy and commit stub: approve cannot turn either into an effect.
    await this.send(message, "relay.result", { status: "denied" }, claim.claim);
    return true;
  }
}
export async function localAdapter(): Promise<Adapter | null> {
  const { RELAY_URL, AGENT_CREDENTIAL, AGENT_ID, AGENT_KID, AGENT_KEY_FILE } =
    process.env;
  if (
    !RELAY_URL ||
    !AGENT_CREDENTIAL ||
    !AGENT_ID ||
    !AGENT_KID ||
    !AGENT_KEY_FILE
  ) {
    return null;
  }
  const base = relayBase(RELAY_URL);
  if (!base.startsWith("http:"))
    throw new Error("synthetic adapter requires loopback relay");
  return new Adapter(
    base,
    AGENT_CREDENTIAL,
    AGENT_ID,
    AGENT_KID,
    await readFile(AGENT_KEY_FILE, "utf8"),
  );
}

// localAdapter, setupTrial and testTransport read an http: result as loopback-only; keep that if this ever loosens.
export function relayBase(raw: string): string {
  const u = new URL(raw);
  if (
    u.username ||
    u.password ||
    u.pathname !== "/" ||
    u.search ||
    u.hash ||
    !(
      u.protocol === "https:" ||
      (u.protocol === "http:" &&
        ["localhost", "127.0.0.1", "[::1]"].includes(u.hostname))
    )
  )
    throw new Error("invalid relay URL");
  return u.origin;
}

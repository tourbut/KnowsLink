// Automatic member text receive: one serialized pull loop per process, private local inbox written before relay persist/ACK, metadata-only host notice.
import {
  open,
  readdir,
  readFile,
  rename,
  rm,
  stat,
  writeFile,
} from "node:fs/promises";
import { join } from "node:path";
import type { WakeResult } from "./grok-wake.js";
import { MESSAGE_ID } from "./core.js";
import { exists, reopenPrivateDirectory, writeWhole } from "./private-files.js";
import type { ReceivedText, TextTransport } from "./text.js";

const KEEP_READ_MS = 24 * 3600 * 1000; // Relay TTL is at most 1 hour, so a read marker only needs to outlive any re-lease of the same ID.
// In-flight stores by file path, module-wide because every caller opens its own Inbox on the same folder.
const storing = new Map<string, Promise<boolean>>();

export class Inbox {
  private constructor(private readonly dir: string) {}
  static async open(folder: string): Promise<Inbox> {
    const dir = join(folder, "inbox");
    await reopenPrivateDirectory(dir);
    return new Inbox(dir);
  }
  // Returns false for an ID already stored or already read, so a re-leased message is ACKed again but never re-announced (the first notice follows this store, not the ACK).
  async store(m: ReceivedText): Promise<boolean> {
    if (!MESSAGE_ID.test(m.id)) throw new Error("invalid message ID");
    const file = join(this.dir, `${m.id}.json`);
    // A parallel store of the same ID shares the first write: it answers false (no second notice, no late rename reviving a taken .json) or rethrows its failure so nothing is ACKed unstored.
    const running = storing.get(file);
    if (running) return running.then(() => false);
    const run = this.write(m, file);
    storing.set(file, run);
    try {
      return await run;
    } finally {
      storing.delete(file);
    }
  }
  private async write(m: ReceivedText, file: string): Promise<boolean> {
    if ((await exists(file)) || (await exists(join(this.dir, `${m.id}.read`))))
      return false;
    // A leftover tmp would make every re-lease fail on open(wx) until prune, so the relay would drop the message; writeWhole removes it.
    await writeWhole(file, `${file}.${process.pid}.tmp`, JSON.stringify(m));
    return true;
  }
  // Wake marker: exclusive creation is the claim, so MCP and watcher processes never ring the same ID twice.
  async claimWake(id: string): Promise<boolean> {
    try {
      await (await open(join(this.dir, `${id}.wake`), "wx", 0o600)).close();
      return true;
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code === "EEXIST") return false;
      throw e;
    }
  }
  releaseWake(id: string): Promise<void> {
    return rm(join(this.dir, `${id}.wake`), { force: true });
  }
  // The marker keeps the per-ID result (no text or token) so the owner can match a sender's message ID to its wake.
  markWake(id: string, result: object): Promise<void> {
    return writeFile(join(this.dir, `${id}.wake`), JSON.stringify(result), {
      mode: 0o600,
    });
  }
  // One stored unread message without claiming it (null once taken), so a doorbell can route by kind.
  peek(id: string): Promise<ReceivedText | null> {
    return readFile(join(this.dir, `${id}.json`), "utf8").then(
      (t) => JSON.parse(t) as ReceivedText,
      () => null,
    );
  }
  async pending(): Promise<string[]> {
    return (await readdir(this.dir))
      .filter((name) => /^[0-9a-f-]{36}\.json$/.test(name))
      .sort(); // UUIDv7 names sort by send time.
  }
  // Oldest unread message. The rename is the claim, so two MCP processes never return the same message.
  async take(): Promise<(ReceivedText & { expired: boolean }) | null> {
    const pending = await this.pending();
    // Housekeeping must fail before claiming text, or a failed receive would lose its unread body.
    if (pending.length) await this.prune();
    for (const name of pending) {
      const marker = join(this.dir, name.replace(/\.json$/, ".read"));
      try {
        await rename(join(this.dir, name), marker);
      } catch {
        continue;
      }
      const m = JSON.parse(await readFile(marker, "utf8")) as ReceivedText;
      await writeFile(marker, "", { mode: 0o600 }); // Keep only the ID marker after display.
      return { ...m, expired: Date.parse(m.exp) <= Date.now() };
    }
    return null;
  }
  private async prune(): Promise<void> {
    for (const name of await readdir(this.dir)) {
      if (!/\.(read|tmp|wake)$/.test(name)) continue; // An unread message rings again after its wake marker ages out.
      const path = join(this.dir, name);
      const st = await stat(path).catch((e: NodeJS.ErrnoException) => {
        if (e.code !== "ENOENT") throw e;
        return null; // Another receiver may have renamed a temporary file or pruned a marker.
      });
      if (!st) continue;
      const age = Date.now() - st.mtimeMs;
      if (age > (name.endsWith(".tmp") ? 3600000 : KEEP_READ_MS))
        await rm(path, { force: true });
    }
  }
}

export function safeError(e: unknown): string {
  if (e instanceof Error && e.name === "TimeoutError")
    return "relay unreachable";
  return e instanceof Error &&
    /^(relay HTTP [0-9]{3}(?: [a-z_]+)?(?: retry_at=[0-9TZ:.-]+)?|relay unreachable|invalid text (envelope|signature))$/.test(
      e.message,
    )
    ? e.message
    : "failed";
}

// A doorbell: GrokWake or OrcaWake. retry lists IDs certainly not rung when only some of a ring failed.
export type Wake = {
  ring(
    ids: string[],
    pending: number,
  ): Promise<{ state: WakeResult; error?: string; retry?: string[] }>;
};

export type AutoStatus = {
  state: "running" | "backoff";
  receiveMode: "poll" | "sse";
  signalState: "off" | "connecting" | "connected" | "backoff";
  lastSuccessAt?: string;
  lastError?: string;
  lastErrorAt?: string;
  nextPollAt?: string;
  lastReceivedId?: string;
  // sent_unverified: the MCP notification left this process; it does not prove the host showed it or started a turn.
  hostNotice: "none" | "sent_unverified" | "failed";
  // accepted_unverified: the gateway accepted the doorbell prompt; it does not prove the agent read or answered.
  hostWake: {
    state: "off" | "invalid_config" | "idle" | WakeResult;
    lastAt?: string;
    lastError?: string;
  };
};

export class AutoReceiver {
  readonly status: AutoStatus;
  // Told after every pull: null once it worked, else the safeError text.
  onHealth?: (error: string | null) => Promise<void>;
  private chain: Promise<unknown> = Promise.resolve();
  private failures = 0;
  private timer?: ReturnType<typeof setTimeout>;
  private reconnect?: ReturnType<typeof setTimeout>;
  private stream?: AbortController;
  private stopped = true;
  private ticking = false;
  private signaled = false;
  private streamFailures = 0;
  constructor(
    private readonly transport: TextTransport,
    readonly inbox: Inbox,
    private readonly notify: (
      m: ReceivedText,
      pending: number,
    ) => Promise<void>,
    private readonly wake: Wake | "invalid" | null = null,
    private readonly idleMs = 10000,
    private readonly receiveMode: "poll" | "sse" = process.env
      .KNOWSLINK_RECEIVE_MODE === "sse"
      ? "sse"
      : "poll",
  ) {
    this.status = {
      state: "running",
      receiveMode,
      signalState: receiveMode === "sse" ? "connecting" : "off",
      hostNotice: "none",
      hostWake: {
        state: !wake ? "off" : wake === "invalid" ? "invalid_config" : "idle",
      },
    };
  }
  // Every relay pull in this process goes through here, so auto ticks and manual receive never lease in parallel.
  serial<T>(f: () => Promise<T>): Promise<T> {
    const run = this.chain.then(f, f);
    this.chain = run.catch(() => {});
    return run;
  }
  start(): void {
    if (!this.stopped) return;
    this.stopped = false;
    this.schedule(0);
    if (this.receiveMode === "sse") void this.connectStream();
  }
  stop(): void {
    this.stopped = true;
    clearTimeout(this.timer);
    clearTimeout(this.reconnect);
    this.stream?.abort();
  }
  private signal(): void {
    if (this.stopped || this.status.state === "backoff") return;
    if (this.ticking) this.signaled = true;
    else this.schedule(0);
  }
  private async connectStream(): Promise<void> {
    if (this.stopped) return;
    const controller = new AbortController();
    this.stream = controller;
    const timeout = setTimeout(() => controller.abort(), 65000);
    timeout.unref();
    this.status.signalState = "connecting";
    try {
      await this.transport.listen(() => {
        this.streamFailures = 0;
        this.status.signalState = "connected";
        this.signal();
      }, controller.signal);
    } catch {
      this.streamFailures++;
    } finally {
      clearTimeout(timeout);
      this.stream = undefined;
    }
    if (this.stopped) return;
    this.status.signalState = "backoff";
    // Poll remains active during outages and heals missing notifications.
    const delay = Math.min(60000, 1000 * 2 ** Math.min(this.streamFailures, 6));
    this.reconnect = setTimeout(() => void this.connectStream(), delay);
    this.reconnect.unref();
  }
  private schedule(ms: number): void {
    if (this.stopped) return;
    clearTimeout(this.timer);
    this.status.nextPollAt = new Date(Date.now() + ms).toISOString();
    this.timer = setTimeout(() => void this.tick(), ms);
    this.timer.unref();
  }
  private async tick(): Promise<void> {
    if (this.stopped || this.ticking) return;
    this.ticking = true;
    this.signaled = false;
    let delay = this.idleMs;
    const fresh: { m?: ReceivedText } = {};
    try {
      const leased = await this.serial(() =>
        this.transport.receive(async (m) => {
          if (await this.inbox.store(m)) fresh.m = m;
        }),
      );
      this.failures = 0;
      this.status.state = "running";
      this.status.lastSuccessAt = new Date().toISOString();
      if (leased) delay = 0; // Drain queued messages; each one was ACKed, so this ends.
    } catch (e) {
      this.failures++;
      this.status.state = "backoff";
      this.status.lastError = safeError(e);
      this.status.lastErrorAt = new Date().toISOString();
      delay = Math.min(300000, this.idleMs * 2 ** this.failures);
      const retryAt = /retry_at=(\S+)$/.exec(this.status.lastError)?.[1];
      if (retryAt)
        delay = Math.max(delay, Date.parse(retryAt) - Date.now() || 0);
    }
    await this.onHealth?.(
      this.status.state === "running" ? null : this.status.lastError!,
    ).catch(() => {});
    // Announce a locally stored message even if persist/ACK failed; a re-lease finds it stored and stays silent.
    if (fresh.m) {
      this.status.lastReceivedId = fresh.m.id;
      try {
        await this.notify(fresh.m, (await this.inbox.pending()).length);
        this.status.hostNotice = "sent_unverified";
      } catch {
        this.status.hostNotice = "failed"; // The message stays in the local inbox for manual receive.
      }
    }
    // Ring independently of relay health, so messages kept across a restart or a gateway outage still ring once.
    if (this.wake && this.wake !== "invalid")
      await this.ring(this.wake).catch(() => {
        this.status.hostWake = { state: "retry", lastError: "failed" };
      });
    this.ticking = false;
    this.schedule(this.signaled && this.status.state !== "backoff" ? 0 : delay);
  }
  // One doorbell per batch of unread IDs that have not rung yet.
  private async ring(wake: Wake): Promise<void> {
    const pending = (await this.inbox.pending()).map((n) => n.slice(0, 36));
    const ids: string[] = [];
    for (const id of pending) if (await this.inbox.claimWake(id)) ids.push(id);
    if (!ids.length) return;
    const r = await wake.ring(ids, pending.length);
    const result = {
      state: r.state,
      lastAt: new Date().toISOString(),
      lastError: r.error,
    };
    for (const id of ids)
      await (r.state === "retry" || r.retry?.includes(id)
        ? this.inbox.releaseWake(id)
        : this.inbox.markWake(id, result));
    this.status.hostWake = result;
  }
}

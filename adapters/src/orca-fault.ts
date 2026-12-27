// Watch faults in the log and as one Orca notice each: a refused key or grant at once, a lost relay after OFFLINE_MS.
// Holds only the fault kind, a short error code and times.
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { writeWhole } from "./private-files.js";

export type FaultKind = "auth" | "offline";
export const OFFLINE_MS = 300000; // Relay restarts and short network losses heal on their own.
const AGAIN_MS = 3600000; // A fault that keeps healing and returning notifies at most once an hour.

type Saved = {
  since: Partial<Record<FaultKind, number>>; // Start of each fault that lasts now.
  open: FaultKind[]; // Noticed kinds of the fault that lasts now.
  noticed: Partial<Record<FaultKind, number>>;
};

export class WatchFaults {
  private saved?: Saved;
  private code = "";
  private readonly file: string;
  constructor(
    folder: string,
    private readonly notice: (kind: FaultKind) => Promise<boolean>,
    private readonly log: (event: object) => void,
    private readonly now: () => number = Date.now,
  ) {
    this.file = join(folder, "watch-fault.json");
  }
  // On disk, so a restart or reboot during the same fault stays silent.
  private async state(): Promise<Saved> {
    return (this.saved ??= await readFile(this.file, "utf8")
      .then((t) => JSON.parse(t) as Saved)
      .catch(() => ({ since: {}, open: [], noticed: {} })));
  }
  private save = (s: Saved) =>
    writeWhole(this.file, `${this.file}.${process.pid}.tmp`, JSON.stringify(s));

  async failed(kind: FaultKind, code: string): Promise<void> {
    const s = await this.state();
    if (this.code !== `${kind} ${code}`) {
      this.code = `${kind} ${code}`;
      this.log({ event: "knowslink_watch_fault", kind, code, at: this.at() });
    }
    // A refusal is an answer, so the relay was reached: a lost connection before it is over.
    if (kind === "auth" && s.since.offline) {
      delete s.since.offline;
      s.open = s.open.filter((k) => k !== "offline");
      await this.save(s);
    }
    if (!s.since[kind]) {
      s.since[kind] = this.now();
      await this.save(s);
    }
    if (
      s.open.includes(kind) ||
      (kind === "offline" && this.now() - s.since[kind]! < OFFLINE_MS) ||
      this.now() - (s.noticed[kind] ?? 0) < AGAIN_MS
    )
      return;
    // A failed notice stays open, so the next failure of this fault tries it again.
    if (!(await this.notice(kind))) return;
    s.open.push(kind);
    s.noticed[kind] = this.now();
    await this.save(s);
  }
  async ok(): Promise<void> {
    const s = await this.state();
    this.code = "";
    if (!Object.keys(s.since).length) return;
    s.since = {};
    s.open = [];
    this.log({ event: "knowslink_watch_recovered", at: this.at() });
    await this.save(s);
  }
  private at = () => new Date(this.now()).toISOString();
}

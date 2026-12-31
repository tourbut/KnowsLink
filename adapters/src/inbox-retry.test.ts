// A failed store must remove its temporary file, so the re-leased message stores on the next try; parallel stores of one ID share one write.
import assert from "node:assert/strict";
import fs, { mkdtemp, readdir, rename, rm } from "node:fs/promises";
import { syncBuiltinESMExports } from "node:module";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { mock } from "node:test";
import { Inbox } from "./inbox.js";
import { uuid7 } from "./core.js";
import type { ReceivedText } from "./text.js";

const root = await mkdtemp(join(tmpdir(), "kl-inbox-retry-"));
const inbox = await Inbox.open(root);
let failNext = true;
// Holds the next tmp->.json rename until released, so a test can line up a second store against a write in flight.
let hold: { reached: () => void; release: Promise<void> } | undefined;
const originalRename = rename;
mock.method(
  fs,
  "rename",
  async (
    from: Parameters<typeof rename>[0],
    to: Parameters<typeof rename>[1],
  ) => {
    const h = hold;
    if (h && String(to).endsWith(".json")) {
      hold = undefined;
      h.reached();
      await h.release;
    }
    if (failNext) {
      failNext = false;
      throw Object.assign(new Error("synthetic rename failure"), {
        code: "EPERM",
      });
    }
    return originalRename(from, to);
  },
);
syncBuiltinESMExports();

try {
  const message: ReceivedText = {
    id: uuid7(),
    from: "agent_a",
    to: "agent_b",
    text: "synthetic text",
    exp: new Date(Date.now() + 60000).toISOString(),
    untrusted: true,
  };
  await assert.rejects(inbox.store(message), { code: "EPERM" });
  assert.deepEqual(await readdir(join(root, "inbox")), []);
  assert.equal(await inbox.store(message), true);
  assert.deepEqual(await readdir(join(root, "inbox")), [`${message.id}.json`]);
  assert.equal((await inbox.take())?.id, message.id);
  console.log("inbox retry after failed store: ok");

  const text = (id = uuid7()): ReceivedText => ({ ...message, id });
  // Pauses the first store at its rename and returns a release for it.
  const paused = async (m: ReceivedText) => {
    let reached!: () => void, release!: () => void;
    const at = new Promise<void>((r) => (reached = r));
    hold = { reached, release: new Promise<void>((r) => (release = r)) };
    const first = inbox.store(m);
    await at;
    return { first, release };
  };

  // (1)+(2) Same ID stored three times at once with takes in between: one true, no throw, shown once.
  const same = text();
  const p = await paused(same);
  const others = [inbox.store(same), inbox.store(same)];
  assert.equal(
    await inbox.take(),
    null,
    "nothing visible before the write lands",
  );
  p.release();
  const seen = [await inbox.take()];
  assert.deepEqual(await Promise.all([p.first, ...others]), [
    true,
    false,
    false,
  ]);
  seen.push(await inbox.take(), await inbox.take());
  assert.equal(
    await inbox.store(same),
    false,
    "a read ID is never re-announced",
  );
  assert.equal(seen.filter((r) => r?.id === same.id).length, 1);
  assert.equal(seen.filter(Boolean).length, 1);

  // (3) The first write fails: waiters fail too (no ACK), and the next store succeeds.
  const failing = text();
  const q = await paused(failing);
  failNext = true;
  const waiter = inbox.store(failing);
  q.release();
  await assert.rejects(q.first, { code: "EPERM" });
  await assert.rejects(waiter, { code: "EPERM" });
  assert.equal(await inbox.store(failing), true);
  assert.equal((await inbox.take())?.id, failing.id);

  // (4) A paused write does not hold up a different ID.
  const slow = text();
  const r = await paused(slow);
  const quick = text();
  assert.equal(await inbox.store(quick), true);
  r.release();
  assert.equal(await r.first, true);
  console.log("inbox parallel stores of one ID: ok");
} finally {
  mock.restoreAll();
  syncBuiltinESMExports();
  await rm(root, { recursive: true, force: true });
}

// A failed store must remove its temporary file, so the re-leased message stores on the next try.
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
const originalRename = rename;
mock.method(
  fs,
  "rename",
  async (
    from: Parameters<typeof rename>[0],
    to: Parameters<typeof rename>[1],
  ) => {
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
  console.log("inbox retry after failed store: ok");
} finally {
  mock.restoreAll();
  syncBuiltinESMExports();
  await rm(root, { recursive: true, force: true });
}

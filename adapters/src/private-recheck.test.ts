// Windows only: a private file or folder that already passed the ACL check is rejected again once only its ACL changes (RSI-78).
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtemp, rm, stat, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import {
  PrivateFolderError,
  privateDirectory,
  privatePath,
} from "./private-files.js";
import { configuredMemberTransport } from "./text.js";

if (process.platform !== "win32") {
  console.log("skip: Windows ACL recheck runs on Windows only");
} else {
  const root = await mkdtemp(join(tmpdir(), "kl-acl-recheck-"));
  try {
    const folder = join(root, "agent");
    const pem = join(folder, "private.pem");
    await privateDirectory(folder);
    await writeFile(
      join(folder, "agent.json"),
      JSON.stringify({
        relay: "http://127.0.0.1:1",
        agent: "agent_b",
        kid: "k1",
        credential: "a".repeat(43),
      }),
      { mode: 0o600 },
    );
    await writeFile(pem, "key", { mode: 0o600 });
    process.env.KNOWSLINK_MODE = "public-node";
    process.env.KNOWSLINK_AGENT_FOLDER = folder;
    const icacls = (...args: string[]) =>
      execFileSync("icacls.exe", args, { stdio: "ignore" });
    const rejects = async (check: () => Promise<unknown>, path: string) =>
      assert.rejects(
        check,
        (e) => e instanceof PrivateFolderError && e.path === path,
      );

    // The status path passes twice, so the second run may use what the first proved.
    for (let i = 0; i < 2; i++) assert(await configuredMemberTransport());
    await privatePath(pem);

    // Everyone gets read on the key: same content, size and mtime, only the ACL differs.
    const before = await stat(pem);
    icacls(pem, "/grant", "*S-1-1-0:(R)");
    const after = await stat(pem);
    assert.equal(after.size, before.size);
    assert.equal(after.mtimeMs, before.mtimeMs);
    await rejects(() => configuredMemberTransport(), pem);
    await rejects(() => privatePath(pem), pem);
    icacls(pem, "/remove:g", "*S-1-1-0");
    assert(await configuredMemberTransport());

    // Another account (BUILTIN\Users) on the folder itself.
    icacls(folder, "/grant", "*S-1-5-32-545:(R)");
    await rejects(() => configuredMemberTransport(), folder);
    await rejects(() => privatePath(folder, true), folder);
    icacls(folder, "/remove:g", "*S-1-5-32-545");
    assert(await configuredMemberTransport());

    // Everyone inherited from the folder reaches agent.json without anyone touching the file.
    icacls(folder, "/grant", "*S-1-1-0:(OI)(R)");
    await rejects(() => configuredMemberTransport(), folder);
    await rejects(
      () => privatePath(join(folder, "agent.json")),
      join(folder, "agent.json"),
    );
    console.log("ok: Windows ACL changes are rechecked");
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

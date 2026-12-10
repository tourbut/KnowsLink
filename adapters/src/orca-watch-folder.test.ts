// RSI-64: a lock pid running another folder's watch does not hold this folder. Fixed probes; no process is touched.
import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { liveWatch, watchLock } from "./orca-host.js";

const root = await mkdtemp(join(tmpdir(), "knowslink-folder-"));
try {
  const folder = join(root, "My Agents", "agent one");
  await mkdir(folder, { recursive: true });
  const lock = { pid: process.ppid, since: new Date().toISOString() };
  await writeFile(watchLock(folder), JSON.stringify(lock));
  const check = (args: string) =>
    liveWatch(folder, async () => ({
      exe: "/usr/bin/node",
      cmd: `/usr/bin/node /k/plugin.js orca watch${args}`,
    }));

  // 1. Another folder, quoted or not, also one that only shares a prefix.
  for (const f of [
    join(root, "other"),
    `"${join(root, "other agent")}"`,
    `"${folder} two"`,
  ])
    assert.equal(await check(` ${f} --bot b`), null, f);

  // 2. This folder: quoted, other casing, and unquoted with spaces as /proc and ps join it.
  for (const f of [
    `"${folder}"`,
    `"${folder.toUpperCase()}"`,
    folder,
    folder.toUpperCase(),
    join(folder, "/"),
  ])
    assert.deepEqual(await check(` ${f} --bot b`), lock, f);

  // 3. A command line with no readable or only a relative folder is judged as before.
  for (const args of ["", " x --bot b", " ./agent"])
    assert.deepEqual(await check(args), lock, args);
} finally {
  await rm(root, { recursive: true, force: true });
}

// RSI-55: on Linux a watch folder comes from /proc/<pid>/cmdline, so spaces and quotes in it survive.
import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { isWatch, processInfo, watchFolders } from "./orca-host.js";

const noPs = async (): Promise<string> => assert.fail("ps was run");
const watch = (node: string, folder: string) => [
  node,
  "/opt/k/dist/plugin.js",
  "orca",
  "watch",
  folder,
  "--bot",
  "my bot",
];
const spaced = "/home/a/My Agents/agent one";
const quoted = `/home/a/the "best" agent's`;

const proc = await mkdtemp(join(tmpdir(), "knowslink-proc-"));
try {
  const add = async (pid: string, argv: string[]) => {
    await mkdir(join(proc, pid));
    await writeFile(
      join(proc, pid, "cmdline"),
      argv.map((a) => a + "\0").join(""),
    );
  };
  await add("11", watch("/usr/bin/node", spaced));
  await add("12", watch("/home/a/my tools/node", quoted));
  await add("13", ["/usr/bin/node", "/opt/other.js", "--watch", "src"]);
  await add("14", watch("/usr/bin/sh", "/not/node"));
  await add("15", []); // kernel thread
  await mkdir(join(proc, "16", "cmdline"), { recursive: true }); // unreadable
  await mkdir(join(proc, "17")); // gone
  await add("self", watch("/usr/bin/node", "/not/a/pid"));

  assert.deepEqual((await watchFolders(proc, "linux", noPs)).sort(), [
    spaced,
    quoted,
  ]);

  const info = await processInfo(12, proc, "linux", noPs);
  assert.equal(info?.exe, "/home/a/my tools/node");
  assert.ok(isWatch(info));
  assert.equal(await processInfo(15, proc, "linux", noPs), null);

  // No /proc: the ps path, as before.
  const none = join(proc, "none");
  const line = "/usr/bin/node /opt/k/dist/plugin.js orca watch /srv/a --bot b";
  assert.deepEqual(
    await watchFolders(none, "linux", async (args) => {
      assert.deepEqual(args, ["-eo", "args="]);
      return `ps\n${line}\n`;
    }),
    ["/srv/a"],
  );
  assert.equal(
    (await processInfo(1, none, "linux", async () => `${line}\n`))?.cmd,
    line,
  );
} finally {
  await rm(proc, { recursive: true, force: true });
}
console.log("orca watch /proc: ok");

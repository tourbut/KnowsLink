// knowslink_status reports the running plugin version in every mode, equal to the claude plugin.json (RSI-66).
import assert from "node:assert/strict";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { Client } from "@modelcontextprotocol/client";
import { StdioClientTransport } from "@modelcontextprotocol/client/stdio";

const expected: string = JSON.parse(
  await readFile(
    new URL("../.claude-plugin/plugin.json", import.meta.url),
    "utf8",
  ),
).version;
const plugin = fileURLToPath(new URL("./plugin.js", import.meta.url));
const root = await mkdtemp(join(tmpdir(), "knowslink-status-version-"));
// public-node runs without a folder and with receive off, so status needs no relay.
const modes: [Record<string, string>, string][] = [
  [{}, "held"],
  [{ KNOWSLINK_MODE: "synthetic-loopback" }, "synthetic_only"],
  [{ KNOWSLINK_MODE: "test-loopback" }, "trial_configured_unverified"],
  [
    {
      KNOWSLINK_MODE: "public-node",
      KNOWSLINK_AUTO_RECEIVE: "off",
      RELAY_URL: "http://127.0.0.1:9",
    },
    "public_node_configured_unverified",
  ],
];
try {
  for (const [env, state] of modes) {
    const client = new Client({ name: "status-version-test", version: "1" });
    await client.connect(
      new StdioClientTransport({
        command: process.execPath,
        args: [plugin],
        env: { LOCALAPPDATA: root, HOME: root, USERPROFILE: root, ...env },
        stderr: "ignore",
      }),
    );
    try {
      const r = await client.callTool({ name: "knowslink_status" });
      const value = JSON.parse((r.content as { text: string }[])[0]!.text);
      assert.equal(value.state, state);
      assert.equal(value.version, expected, `${state} version`);
      assert.deepEqual(r.structuredContent, value);
    } finally {
      await client.close();
    }
  }
} finally {
  await rm(root, { recursive: true, force: true });
}
console.log(
  `knowslink_status reports version ${expected} in ${modes.length} modes`,
);

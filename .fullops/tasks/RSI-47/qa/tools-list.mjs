// RSI-47: serialize the built plugin's MCP tools/list (raw JSON-RPC over stdio, no reordering) for three env configs.
// Usage: node tools-list.mjs <adapters/dist/plugin.js> <out.json>
import { spawn } from "node:child_process";
import { writeFileSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const [plugin, out] = process.argv.slice(2);
const folder = join(mkdtempSync(join(tmpdir(), "rsi47-")), "agent");
const configs = {
  default: {},
  codex: {
    KNOWSLINK_MODE: "public-node",
    KNOWSLINK_AGENT_FOLDER: folder,
    KNOWSLINK_AUTO_RECEIVE: "off",
    KNOWSLINK_SESSION_HOST: "codex",
  },
  orca: {
    KNOWSLINK_MODE: "public-node",
    KNOWSLINK_AGENT_FOLDER: folder,
    KNOWSLINK_AUTO_RECEIVE: "off",
    KNOWSLINK_HOST: "orca",
  },
};

function list(env) {
  return new Promise((resolve, reject) => {
    const p = spawn(process.execPath, [plugin], {
      env: { PATH: process.env.PATH, SystemRoot: process.env.SystemRoot, ...env },
      stdio: ["pipe", "pipe", "inherit"],
    });
    let buf = "";
    const timer = setTimeout(() => (p.kill(), reject(new Error("timeout"))), 15000);
    const send = (m) => p.stdin.write(JSON.stringify({ jsonrpc: "2.0", ...m }) + "\n");
    p.stdout.on("data", (d) => {
      buf += d;
      let i;
      while ((i = buf.indexOf("\n")) >= 0) {
        const msg = JSON.parse(buf.slice(0, i));
        buf = buf.slice(i + 1);
        if (msg.id === 1) {
          send({ method: "notifications/initialized" });
          send({ id: 2, method: "tools/list", params: {} });
        } else if (msg.id === 2) {
          clearTimeout(timer);
          p.stdin.end();
          p.kill();
          resolve(msg.result.tools);
        }
      }
    });
    send({
      id: 1,
      method: "initialize",
      params: {
        protocolVersion: "2025-06-18",
        capabilities: {},
        clientInfo: { name: "rsi47-tools-list", version: "1.0.0" },
      },
    });
  });
}

const result = {};
for (const [name, env] of Object.entries(configs)) result[name] = await list(env);
writeFileSync(out, JSON.stringify(result, null, 2) + "\n");
console.log(Object.entries(result).map(([k, v]) => `${k}: ${v.map((t) => t.name).join(",")}`).join("\n"));

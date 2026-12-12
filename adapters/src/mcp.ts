// MCP connector stays held by default; explicit local trial, synthetic or member-folder modes enable the tools, and a connected public-node folder also receives automatically unless KNOWSLINK_AUTO_RECEIVE=off.
// Entry point: builds the server from the tool modules (mcp-*.ts) and dispatches the bundle's CLI modes.
import { McpServer } from "@modelcontextprotocol/server";
import { serveStdio } from "@modelcontextprotocol/server/stdio";
import { printContact, watchFromArgv } from "./text.js";
import { GrokWake } from "./grok-wake.js";
import { setupConnect } from "./setup-connect.js";
import { orcaMain } from "./orca.js";
import { registerOrcaTools } from "./orca-mcp.js";
import { codexHost, publicFailure, state } from "./mcp-shared.js";
import { EVENTS, registerEventHandlers, stopSignals } from "./mcp-events.js";
import { APPROVAL_SECONDS, stateCodec } from "./mcp-approval.js";
import { registerSessionTool, startAuto } from "./mcp-receive.js";
import { registerConnectTools } from "./mcp-connect.js";
import { registerTrialTools } from "./mcp-trial.js";
import { registerTextTools } from "./mcp-text.js";
import { registerFileTools } from "./mcp-files.js";
import { serveChannel } from "./channel.js";

// The connection ends with stdin, not with an instance: a discarded era probe must not stop receive.
const ended = () => {
  state.auto?.stop();
  stopSignals();
  void state.session?.off();
};
process.stdin.once("end", ended).once("close", ended);
// The only copy of the plugin version in code; knowslink_status reports it too (RSI-66).
const info = { name: "knowslink", version: "0.1.11" };
function build(modern: boolean): McpServer {
  const s = new McpServer(info, {
    capabilities: {
      logging: {},
      ...(modern ? { extensions: { [EVENTS]: {} } } : {}),
    },
    requestState: { verify: stateCodec.verify },
    inputRequired: { roundTimeoutMs: APPROVAL_SECONDS * 1000 },
  });
  if (modern) registerEventHandlers(s);
  registerConnectTools(s, info.version);
  registerTrialTools(s);
  registerTextTools(s);
  if (process.env.KNOWSLINK_MODE === "public-node") registerFileTools(s);
  // The Orca host also gets the remote /mcp fixed-form send and the doorbell inbox receive (SAR-ORCA-HOST-001).
  if (
    process.env.KNOWSLINK_HOST === "orca" &&
    process.env.KNOWSLINK_MODE === "public-node" &&
    process.env.KNOWSLINK_AGENT_FOLDER
  )
    registerOrcaTools(s, process.env.KNOWSLINK_AGENT_FOLDER, publicFailure);
  if (codexHost) registerSessionTool(s);
  return s;
}
// `plugin.js watch <folder> [--session <alias>] [--take]` runs the always-on receiver from the single shipped bundle instead of the MCP server.
// `plugin.js wake-check` verifies the loopback gateway, token and agent ID with read-only listAgents before wake is enabled.
const wakeCheck = GrokWake.fromEnv(process.env, true);
if (process.argv[2] === "wake-check")
  void (
    wakeCheck instanceof GrokWake
      ? wakeCheck.check()
      : Promise.resolve({ state: "invalid_config" })
  ).then((r) => {
    process.stdout.write(JSON.stringify(r) + "\n");
    if (r.state !== "ok") process.exitCode = 1;
  });
else if (process.argv[2] === "contact" && process.argv[3] && process.argv[4])
  printContact(process.argv[3], process.argv[4]).catch(() => {
    console.error("KnowsLink contact lookup failed");
    process.exitCode = 1;
  });
// `plugin.js setup-connect <relay> <private folder> [--fresh] [--host claude|codex|grok|orca] [--lang ko|en]` is the installer's
// Google connection step (JSON lines); host names the default agent (A-04) and lang picks the reason text (E).
else if (
  process.argv[2] === "setup-connect" &&
  process.argv[3] &&
  process.argv[4]
) {
  for (const [flag, key] of [
    ["--host", "KNOWSLINK_HOST"],
    ["--lang", "KNOWSLINK_LANG"],
  ] as const) {
    const at = process.argv.indexOf(flag);
    if (at > 4 && process.argv[at + 1]) process.env[key] = process.argv[at + 1];
  }
  void setupConnect(
    process.argv[3],
    process.argv[4],
    process.argv.includes("--fresh"),
    (event) => process.stdout.write(JSON.stringify(event) + "\n"),
  )
    .then((outcome) => {
      if (outcome !== "connected")
        process.exitCode = outcome === "unconfirmed" ? 3 : 2;
    })
    .catch(() => {
      console.error("KnowsLink setup-connect failed");
      process.exitCode = 1;
    });
} else if (process.argv[2] === "orca")
  // `plugin.js orca setup-connect|watch|receive|send ...`: the Orca bot host (orca.ts); it reports its own errors.
  void orcaMain(process.argv.slice(3));
// `plugin.js channel`: the Claude Code channel server (channel.ts), a separate MCP server entry of the Claude plugin.
else if (process.argv[2] === "channel")
  serveChannel().catch(() => {
    console.error("KnowsLink channel startup failed");
    process.exitCode = 1;
  });
else if (process.argv[2] === "watch" && process.argv[3])
  watchFromArgv(process.argv.slice(3)).catch(() => {
    console.error("KnowsLink watch startup failed");
    process.exitCode = 1;
  });
// serveStdio answers a 2026-07-28 server/discover and a 2025 initialize alike, pinning one instance per connection.
else
  serveStdio(
    ({ era }) => {
      state.server = build(era === "modern");
      void startAuto();
      return state.server;
    },
    { onerror: () => console.error("KnowsLink MCP error") },
  );

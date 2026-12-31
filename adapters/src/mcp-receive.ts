// Automatic receive and the Codex work-session link (split from mcp.ts, RSI-47).
import type { McpServer } from "@modelcontextprotocol/server";
import { z } from "zod";
import { memberTransport } from "./text.js";
import { AutoReceiver, Inbox } from "./inbox.js";
import { GrokWake } from "./grok-wake.js";
import { CodexSession } from "./codex-session.js";
import { announce, stopSignals } from "./mcp-events.js";
import { approving, InputNeeded, ownerAccepts } from "./mcp-approval.js";
import {
  codexHost,
  publicFailure,
  result,
  state,
  trialResult,
} from "./mcp-shared.js";

// One shared creation promise: parallel first calls must not each build a CodexSession, or off misses the bound one (D-CR-01).
let sessionInit: Promise<CodexSession | null> | null = null;
export function codexSession(): Promise<CodexSession | null> {
  const folder = process.env.KNOWSLINK_AGENT_FOLDER;
  if (process.env.KNOWSLINK_MODE !== "public-node" || !folder)
    return Promise.resolve(null);
  sessionInit ??= memberTransport(folder).then(
    (t) =>
      (state.session = new CodexSession(folder, t, ownerAccepts, announce)),
    (e: unknown) => {
      sessionInit = null;
      throw e;
    },
  );
  return sessionInit;
}
// Automatic receive is on for a connected public-node folder unless KNOWSLINK_AUTO_RECEIVE=off. It only stores and announces text.
// Starts run one at a time and a manual receive waits for them, so it never leases beside a loop that is just starting:
// both would get the same message and race on its local copy (SCORE-BOOST-007).
let starting: Promise<void> = Promise.resolve();
export function startAuto(): Promise<void> {
  starting = starting.then(beginAuto);
  return starting;
}
export const autoStarted = (): Promise<void> => starting;
async function beginAuto(): Promise<void> {
  const folder = process.env.KNOWSLINK_AGENT_FOLDER;
  if (
    state.auto ||
    codexHost ||
    process.env.KNOWSLINK_MODE !== "public-node" ||
    !folder ||
    process.env.KNOWSLINK_AUTO_RECEIVE === "off"
  )
    return;
  try {
    const transport = await memberTransport(folder);
    const inbox = await Inbox.open(folder);
    if (state.auto) return; // A concurrent call already started this process's one loop.
    state.auto = new AutoReceiver(
      transport,
      inbox,
      announce,
      GrokWake.fromEnv(process.env),
    );
    state.autoError = null;
    state.auto.start();
    stopSignals(); // Automatic receive now announces each arrival itself.
  } catch {
    state.autoError = "unconfigured"; // Not connected yet or unsafe folder; knowslink_connect success retries.
  }
}
export function registerSessionTool(s: McpServer) {
  s.registerTool(
    "knowslink_session",
    {
      description:
        "Codex work-session link: on binds this session as the one receiver of this agent after the owner accepts a KnowsLink dialog (take also moves it from another live session); off stops receive and send here; status reports it. Only call on/take when the owner asked for it.",
      inputSchema: z.object({
        action: z.enum(["on", "off", "status"]),
        take: z.boolean().optional(),
      }),
      annotations: {
        destructiveHint: false,
        idempotentHint: false,
        openWorldHint: true,
      },
    },
    approving(s, async ({ action, take }) => {
      try {
        const cs = await codexSession();
        if (!cs) return result("held", true);
        const r =
          action === "on"
            ? await cs.on(take === true)
            : action === "off"
              ? await cs.off()
              : await cs.status();
        return trialResult(r, r.state !== "bound" && action === "on");
      } catch (e) {
        if (e instanceof InputNeeded) throw e;
        return publicFailure(e);
      }
    }),
  );
}

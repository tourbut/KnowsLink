// Connection and readiness tools: knowslink_connect, knowslink_connect_status, knowslink_status (split from mcp.ts, RSI-47).
import type { McpServer } from "@modelcontextprotocol/server";
import { join } from "node:path";
import { z } from "zod";
import { defaultFolder } from "./defaults.js";
import { trialMode } from "./test-transport.js";
import { configuredMemberTransport } from "./text.js";
import { approvedAttempt, finishLogin } from "./login.js";
import { exists } from "./private-files.js";
import { setupConnect, type SetupEvent } from "./setup-connect.js";
import { failureOf, lang, type Reason } from "./reasons.js";
import { startAuto } from "./mcp-receive.js";
import {
  localAgent,
  result,
  state,
  status,
  synthetic,
  trialResult,
} from "./mcp-shared.js";

async function connected(folder: string, fingerprint?: string) {
  void startAuto();
  return trialResult({
    state: "connected",
    fingerprint,
    me: await localAgent(folder),
  });
}
const again =
  "Show message to the user. After the user agrees, call knowslink_connect with confirmed:true again.";
const later =
  "Show message to the user. Call knowslink_connect again only after retry_at, with the user's agreement.";
const NEXT: Record<Reason, string> = {
  expired: again,
  cancelled: again,
  unreachable: again,
  server_unavailable:
    "Show message to the user. Call knowslink_connect again later with the user's agreement.",
  unexpected:
    "Show message to the user. After the user agrees, call knowslink_connect with confirmed:true again; if the same message returns, tell the user to report it.",
  unconfirmed:
    "Show message, agent and name to the user. Calling knowslink_connect again checks this attempt first; pass fresh:true only if the user, after checking My agents on the web, chooses a new agent.",
  private_folder:
    "Show message to the user. Remove KNOWSLINK_AGENT_FOLDER from this server's settings so the default location is used, restart the server, then call knowslink_connect again.",
  rate_limited: later,
  agent_rate: later,
  service_capacity:
    "Show message to the user. Existing agents keep working; call knowslink_connect again later with the user's agreement.",
};
// Every connect failure carries a D02 E reason, its member-language message and one next action; never a reason-less failed.
const connectFailure = (f: SetupEvent) =>
  trialResult({ ...f, next: NEXT[f.reason as Reason] }, true);
const connectResult = (folder: string, e: SetupEvent) =>
  e.state === "connected"
    ? connected(folder, e.fingerprint)
    : e.state === "waiting"
      ? trialResult(e)
      : connectFailure(e);
// T-04: Grok Bots on one computer get no launch signal that tells them apart, so default settings share one agent.
const shared = () =>
  defaultFolder && process.env.KNOWSLINK_HOST === "grok"
    ? lang() === "en"
      ? "Every Grok Bot on this computer that uses the default settings shares this agent."
      : "이 컴퓨터에서 기본 설정을 쓰는 Grok Bot은 모두 이 에이전트를 함께 씁니다."
    : undefined;
export function registerConnectTools(s: McpServer, version: string) {
  s.registerTool(
    "knowslink_connect",
    {
      description:
        "Start connecting this client to your Google account after explicit user approval. Open returned URL in your own browser and compare the fingerprint before consent. Credentials save locally automatically; never paste keys or tokens. Requires public-node mode and RELAY_URL; the agent folder is KNOWSLINK_AGENT_FOLDER or an automatic default. A stored agent is reused, a waiting attempt resumes and dead leftovers are moved aside. fresh:true only when the user chose a new agent after an unconfirmed result.",
      inputSchema: z.object({
        confirmed: z.literal(true),
        fresh: z.literal(true).optional(),
      }),
      annotations: {
        destructiveHint: false,
        idempotentHint: false,
        openWorldHint: true,
      },
    },
    async ({ fresh }) => {
      const folder = process.env.KNOWSLINK_AGENT_FOLDER;
      const base = process.env.RELAY_URL;
      if (process.env.KNOWSLINK_MODE !== "public-node" || !folder || !base)
        return result("held", true);
      if (state.busy) return result("busy", true);
      state.busy = true;
      state.login = { state: "waiting" };
      // The installer's start/resume/set-aside rules (R-01); the tool answers at the first event while polling continues.
      return new Promise((answer) => {
        let first = true;
        const reply = (r: ReturnType<typeof trialResult>) => {
          if (first) answer(r);
          first = false;
        };
        void setupConnect(
          base,
          folder,
          fresh === true,
          (event) => {
            state.login = event;
            if (event.state === "waiting") reply(trialResult(event));
          },
          10000,
        )
          .then(async () => reply(await connectResult(folder, state.login!)))
          .finally(() => {
            state.busy = false;
          });
      });
    },
  );
  s.registerTool(
    "knowslink_connect_status",
    {
      description:
        "Check client connection progress. If this MCP process restarted, resume one private-key-bound poll and save an approved credential. Failures carry a reason, message and next action. No secrets returned.",
      inputSchema: z.object({}),
      annotations: {
        destructiveHint: false,
        idempotentHint: false,
        openWorldHint: true,
      },
    },
    async () => {
      const folder = process.env.KNOWSLINK_AGENT_FOLDER;
      if (process.env.KNOWSLINK_MODE !== "public-node" || !folder)
        return result("held", true);
      if (state.login)
        return state.login.state === "waiting"
          ? result("waiting")
          : connectResult(folder, state.login);
      if (state.busy) return result("busy", true);
      state.busy = true;
      try {
        if (await exists(join(folder, "agent.json")))
          return await connected(folder);
        // Nothing started yet: only knowslink_connect makes the first relay request.
        if (
          !(await exists(join(folder, "login.json"))) &&
          !(await approvedAttempt(folder))
        )
          return result("idle");
        return (await finishLogin(folder)) === "connected"
          ? await connected(folder)
          : result("waiting");
      } catch (e) {
        return connectFailure(await failureOf(e, folder));
      } finally {
        state.busy = false;
      }
    },
  );
  s.registerTool(
    "knowslink_status",
    {
      description:
        "Report KnowsLink connector readiness, this agent's ID and display name, automatic receive state (last success/error, pending local messages, host notice), contacts: the paired agents (name and ID) a send may name, and version: the running plugin version. Never returns credentials; contacts is omitted when the relay lookup fails. host notice sent_unverified does not mean the host started a turn.",
      inputSchema: z.object({}),
      annotations: { readOnlyHint: true, openWorldHint: true },
    },
    async () => {
      if (process.env.KNOWSLINK_MODE !== "public-node")
        return trialResult({
          ...status(
            trialMode()
              ? "trial_configured_unverified"
              : synthetic
                ? "synthetic_only"
                : "held",
          ),
          version,
        });
      const base = status("public_node_configured_unverified");
      const autoReceive = state.auto
        ? {
            ...state.auto.status,
            pending: (await state.auto.inbox.pending()).length,
          }
        : {
            state:
              process.env.KNOWSLINK_AUTO_RECEIVE === "off" ? "off" : "stopped",
            lastError: state.autoError ?? undefined,
          };
      const folder = process.env.KNOWSLINK_AGENT_FOLDER;
      const me = folder ? await localAgent(folder) : null;
      const contacts = await configuredMemberTransport()
        .then((t) => t?.contacts())
        .catch(() => undefined);
      return trialResult({
        ...base,
        version,
        ...(me ? { me, sharedAgent: shared() } : {}),
        autoReceive,
        ...(contacts ? { contacts } : {}),
      });
    },
  );
}

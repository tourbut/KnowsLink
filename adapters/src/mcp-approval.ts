// The owner answers in the Codex UI. Codex in full-auto (YOLO) mode accepts an elicitation without showing it,
// so a bare accept is not approval: the owner must type the one-time code shown in the dialog. No client elicitation means no bind or send.
// 2026-07-28 clients get the dialog as an input_required result and retry the call; for 2025 clients the SDK's legacy shim sends the
// same elicitation/create and re-enters the handler, so one gate serves both. The code stays in this process: requestState carries only
// a random nonce, HMAC-signed with a per-process key, and each nonce answers once, so a forged, replayed or expired state never approves.
import {
  createRequestStateCodec,
  inputRequired,
  inputResponse,
  type McpServer,
  type ServerContext,
} from "@modelcontextprotocol/server";
import { AsyncLocalStorage } from "node:async_hooks";
import { randomBytes, randomInt } from "node:crypto";
import type { trialResult } from "./mcp-shared.js";

export const APPROVAL_SECONDS = 300;
const approvals = new Map<
  string,
  { code: string; question: string; exp: number }
>();
export const stateCodec = createRequestStateCodec<{ n: string }>({
  key: randomBytes(32),
  ttlSeconds: APPROVAL_SECONDS,
});
// Thrown from inside a tool call to answer it with the owner dialog instead of a result.
export class InputNeeded {
  constructor(readonly result: ReturnType<typeof inputRequired>) {}
}
const CAPABILITIES = "io.modelcontextprotocol/clientCapabilities";
const call = new AsyncLocalStorage<{ ctx: ServerContext; elicit: boolean }>();
export const ownerAccepts = async (message: string): Promise<boolean> => {
  const current = call.getStore();
  if (!current) return false;
  const { ctx } = current;
  const state = ctx.mcpReq.requestState<{ n: string }>();
  if (state) {
    const asked = approvals.get(state.n);
    approvals.delete(state.n);
    const r = inputResponse(ctx.mcpReq.inputResponses, "owner");
    return (
      asked !== undefined &&
      asked.exp > Date.now() &&
      asked.question === message &&
      r.kind === "elicit" &&
      r.action === "accept" &&
      String(r.content?.code ?? "").trim() === asked.code
    );
  }
  if (!current.elicit) return false;
  const now = Date.now();
  for (const [n, a] of approvals) if (a.exp <= now) approvals.delete(n);
  const n = randomBytes(16).toString("base64url");
  const code = String(randomInt(1000, 10000));
  approvals.set(n, {
    code,
    question: message,
    exp: now + APPROVAL_SECONDS * 1000,
  });
  throw new InputNeeded(
    inputRequired({
      inputRequests: {
        owner: inputRequired.elicit({
          message: `${message}

승인하려면 확인 코드 ${code} 를 입력하세요. 승인하지 않으려면 거절하거나 취소하세요.`,
          requestedSchema: {
            type: "object",
            properties: { code: { type: "string", title: "확인 코드" } },
            required: ["code"],
          },
        }),
      },
      requestState: await stateCodec.mint({ n }),
    }),
  );
};
// Runs a tool that may ask the owner: the gate reads this call's context, and a pending dialog becomes the call's answer.
export function approving<A>(
  s: McpServer,
  handler: (args: A) => Promise<ReturnType<typeof trialResult>>,
) {
  return (args: A, ctx: ServerContext) => {
    const caps = ((
      ctx.mcpReq.envelope as Record<string, unknown> | undefined
    )?.[CAPABILITIES] ?? s.server.getClientCapabilities()) as
      | { elicitation?: object }
      | undefined;
    return call
      .run({ ctx, elicit: caps?.elicitation !== undefined }, () =>
        handler(args),
      )
      .catch((e: unknown) => {
        if (e instanceof InputNeeded) return e.result;
        throw e;
      });
  };
}

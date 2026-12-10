// Exercise the actual SDK stdio handshake, default hold, URL guard, and redirect rejection.
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { once } from "node:events";
import { Client } from "@modelcontextprotocol/client";
import { StdioClientTransport } from "@modelcontextprotocol/client/stdio";
import { fileURLToPath } from "node:url";
import { readFile } from "node:fs/promises";
import { createHash, generateKeyPairSync, sign } from "node:crypto";
import { Adapter, signingBytes, uuid7, type Envelope } from "./core.js";
import { TestTransport } from "./test-transport.js";
import { SEND_TTL_MS, TextTransport } from "./text.js";
import { listenLocal } from "./test-listen.js";

async function textBoundaries() {
  const { privateKey } = generateKeyPairSync("ed25519");
  const pem = privateKey.export({ format: "pem", type: "pkcs8" }).toString();
  const trial = new TestTransport(
    "http://127.0.0.1",
    "",
    "a",
    "key1",
    pem,
    "b",
  );
  const member = new TextTransport("http://127.0.0.1", "", "a", "key1", pem);
  const key = "synthetic-text-boundary";
  const originalFetch = globalThis.fetch;
  let requests = 0;
  let lastExp = "";
  try {
    globalThis.fetch = async (_url, init) => {
      requests++;
      lastExp = JSON.parse(String(init?.body ?? "{}")).exp ?? lastExp;
      return new Response("{}");
    };
    for (const text of [
      "x".repeat(4096),
      "한".repeat(1365) + "x",
      "😀".repeat(1024),
    ]) {
      await trial.sendText(text, key);
      await member.sendText("b", text, key, true);
    }
    assert.equal(requests, 6, "both transports accept 4096 UTF-8 bytes");
    // SAR-MSG-TTL-1H-001: member text expires just under the relay's 1-hour ceiling.
    assert.equal(SEND_TTL_MS, 3590000);
    const ttl = Date.parse(lastExp) - Date.now();
    assert.ok(ttl > 3580000 && ttl <= SEND_TTL_MS, `send TTL ${ttl}`);
    for (const text of [
      "",
      " \n",
      "x".repeat(4097),
      "한".repeat(1366),
      "\ud800",
      "\udfff",
    ]) {
      await assert.rejects(trial.sendText(text, key), /invalid trial text/);
      await assert.rejects(
        member.sendText("b", text, key, true),
        /invalid explicit text request/,
      );
    }
    await assert.rejects(
      member.sendText("b", "ok", key, false),
      /invalid explicit text request/,
    );
    assert.equal(
      requests,
      6,
      "invalid or unconfirmed text must never contact relay",
    );
    // SAR-ORCA-MCP-SEND-001: the Orca fixed-form send (MCP and CLI) asks the same TTL; a 170 s bundle lost unread decisions.
    await member.sendKind("b", "orca.decision.v1", '{"bot":"x"}', key);
    const kindTtl = Date.parse(lastExp) - Date.now();
    assert.ok(kindTtl > 3580000 && kindTtl <= SEND_TTL_MS, `TTL ${kindTtl}`);
  } finally {
    globalThis.fetch = originalFetch;
  }
}

async function failureBoundaries() {
  // The relay serves the committed LF bytes (.gitattributes eol=lf); a checkout made before that rule keeps CRLF on disk,
  // which once failed this check right after /v1/registry (C-10). Use the committed form and prove it is the pinned one.
  const manifest = (
    await readFile(
      new URL("../../internal/relay/registry.json", import.meta.url),
      "utf8",
    )
  ).replace(/\r\n/g, "\n");
  assert.equal(
    createHash("sha256").update(manifest).digest("hex"),
    "2b25c6b58fb6b6973de1c9bac19162834cfc9b678a0416ad39e2cffab3cde1e2",
    "registry fixture must be the pinned registry",
  );
  const { publicKey, privateKey } = generateKeyPairSync("ed25519");
  const message: Envelope = {
    v: "relay.v1",
    id: uuid7(),
    from: "synthetic_a",
    to: "synthetic_b",
    intent: "schedule.query",
    body: {
      window: { start: "2026-10-03T10:00:00Z", end: "2026-10-03T11:00:00Z" },
      granularity_min: 30,
    },
    deliver: "agent",
    exp: new Date(Date.now() + 60000).toISOString(),
    idempotency_key: "synthetic-test-key",
    sig: { alg: "Ed25519", kid: "key1", value: "" },
  };
  const signature = sign(null, signingBytes(message), privateKey).toString(
    "base64url",
  );
  const originalFetch = globalThis.fetch;
  try {
    for (const failure of [
      "signature",
      "/v1/persist",
      "/v1/ack",
      "/v1/claim",
    ]) {
      const paths: string[] = [];
      message.sig.value =
        failure === "signature"
          ? Buffer.alloc(64).toString("base64url")
          : signature;
      globalThis.fetch = async (input) => {
        const url =
          typeof input === "string"
            ? input
            : input instanceof URL
              ? input.href
              : input.url;
        const path = new URL(url).pathname;
        paths.push(path);
        if (path === failure) return new Response("{}", { status: 403 });
        let data: unknown = {};
        if (path === "/v1/registry")
          data = {
            manifest,
            sha256: createHash("sha256").update(manifest).digest("hex"),
          };
        if (path === "/v1/pull")
          data = { envelope: message, lease_token: "synthetic-lease" };
        if (path.startsWith("/v1/keys/"))
          data = {
            public: publicKey
              .export({ format: "der", type: "spki" })
              .subarray(-32)
              .toString("base64url"),
          };
        return new Response(JSON.stringify(data));
      };
      const adapter = new Adapter(
        "http://127.0.0.1",
        "synthetic-test",
        "synthetic_b",
        "key1",
        privateKey.export({ format: "pem", type: "pkcs8" }).toString(),
      );
      await assert.rejects(adapter.once(false));
      const expected = [
        "/v1/registry",
        "/v1/pull",
        "/v1/keys/synthetic_a/key1",
      ];
      if (failure !== "signature") {
        for (const path of ["/v1/persist", "/v1/ack", "/v1/claim"]) {
          expected.push(path);
          if (path === failure) break;
        }
      }
      assert.deepEqual(
        paths,
        expected,
        "verification/persist/ACK/claim failure must stop before judgment or result",
      );
    }
  } finally {
    globalThis.fetch = originalFetch;
  }
}

async function check(
  environment: Record<string, string>,
  expected: string,
  error: boolean,
) {
  const transport = new StdioClientTransport({
    command: process.execPath,
    args: [
      process.argv[2] ?? fileURLToPath(new URL("./plugin.js", import.meta.url)),
    ],
    env: environment,
    stderr: "pipe",
  });
  const client = new Client({ name: "synthetic-test", version: "1.0.0" });
  let stderr = "";
  transport.stderr?.on("data", (chunk: Buffer) => {
    stderr += chunk.toString();
  });
  try {
    await client.connect(transport);
    const tools = await client.listTools();
    assert.deepEqual(tools.tools.map((tool) => tool.name).sort(), [
      "knowslink_connect",
      "knowslink_connect_status",
      "knowslink_pull_once",
      "knowslink_status",
      "knowslink_test_receive",
      "knowslink_test_send",
      "knowslink_text_receipt",
      "knowslink_text_receive",
      "knowslink_text_send",
    ]);
    const status = await client.callTool({
      name: "knowslink_status",
      arguments: {},
    });
    assert.equal(status.isError, false);
    const statusValue = JSON.parse(
      (status.content as { text: string }[])[0]!.text,
    );
    assert.equal(
      statusValue.state,
      environment.KNOWSLINK_MODE === "synthetic-loopback"
        ? "synthetic_only"
        : "held",
    );
    assert.equal(statusValue.actualConnection, "held");
    const result = await client.callTool({
      name: "knowslink_pull_once",
      arguments: {},
    });
    assert.equal(result.isError, error);
    assert.deepEqual(result.content, [
      {
        type: "text",
        text: JSON.stringify({
          state: expected,
          transport: "pull",
          actualConnection: "held",
          webhook: false,
          evidenceFetch: false,
        }),
      },
    ]);
    assert.equal(stderr, "");
  } finally {
    await client.close();
  }
}

async function main() {
  await textBoundaries();
  await failureBoundaries();
  let requests = 0;
  const listener = createServer((_request, response) => {
    requests++;
    response.writeHead(302, { Location: "/leak" });
    response.end();
  });
  await listenLocal(listener);
  const address = listener.address();
  assert(address && typeof address !== "string");
  const base = `http://127.0.0.1:${address.port}`;
  const configured = {
    RELAY_URL: base,
    AGENT_CREDENTIAL: "synthetic-test",
    AGENT_ID: "synthetic_b",
    AGENT_KID: "key1",
    AGENT_KEY_FILE: "/nonexistent/synthetic-test.pem",
  };
  try {
    await check(configured, "held", true);
    await check({ ...configured, KNOWSLINK_MODE: "production" }, "held", true);
    await check({ KNOWSLINK_MODE: "synthetic-loopback" }, "unconfigured", true);
    for (const url of [
      "https://example.com",
      "file:///tmp/test",
      `${base}/path`,
      `${base}?query=1`,
      `http://user:pass@127.0.0.1:${address.port}`,
    ]) {
      await check(
        { ...configured, KNOWSLINK_MODE: "synthetic-loopback", RELAY_URL: url },
        "failed",
        true,
      );
    }
    assert.equal(
      requests,
      0,
      "held and invalid configuration must not contact relay",
    );
    const adapter = new Adapter(
      base,
      "synthetic-test",
      "synthetic_b",
      "key1",
      "unused",
    );
    await assert.rejects(adapter.request("/v1/registry"));
    assert.equal(requests, 1, "redirect must not follow even a local target");
  } finally {
    listener.close();
    await once(listener, "close");
  }
  console.info(
    "PASS: MCP initialize/discovery, held without network/key reads, invalid config, redirect rejection; no secrets in tool output",
  );
}
// Print the failing assertion so a flake in the full run leaves its cause (fixtures hold no real secrets).
main().catch((error: unknown) => {
  console.error("MCP synthetic boundary check failed:", error);
  process.exitCode = 1;
});

// SAR-FILES-001: files over a fake relay's one-time links. A Codex owner approves the exact bytes; a received file is
// checked, lands only in the private files folder under a safe name, and is acknowledged only once it is saved.
import assert from "node:assert/strict";
import { createHash, generateKeyPairSync, randomBytes } from "node:crypto";
import {
  mkdtemp,
  readdir,
  readFile,
  realpath,
  symlink,
  writeFile,
} from "node:fs/promises";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { basename, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { Client } from "@modelcontextprotocol/client";
import { StdioClientTransport } from "@modelcontextprotocol/client/stdio";
import { uuid7 } from "./core.js";
import {
  listFiles,
  readOutgoing,
  receiveFile,
  safeName,
  sendFile,
} from "./files.js";
import { privateDirectory } from "./private-files.js";
import { memberTransport } from "./text.js";
import { listenLocal } from "./test-listen.js";

type Stored = {
  id: string;
  name: string;
  mimeType: string;
  size: number;
  digest: { algorithm: string; value: string };
  from: string;
  expiresAt: string;
  bytes: Buffer;
};
const files = new Map<string, Stored>();
const links = new Map<string, string>();
const acks: string[] = [];
const texts: { text: string; idempotency_key: string }[] = [];
// What the next link is called instead of a good one: a hostile or broken relay.
let badPath = "";
const link = (id: string) => {
  const path = `/files/${randomBytes(24).toString("base64url")}`;
  links.set(path, id);
  return badPath || path;
};
const info = ({ bytes, ...rest }: Stored) => (void bytes, rest);
const relay = createServer(async (req, res) => {
  const chunks: Buffer[] = [];
  for await (const chunk of req) chunks.push(chunk as Buffer);
  const raw = Buffer.concat(chunks);
  const reply = (body: unknown, status = 200) => {
    res.statusCode = status;
    res.end(JSON.stringify(body));
  };
  const url = req.url ?? "";
  if (url.startsWith("/files/")) {
    assert.equal(req.headers.authorization, undefined);
    const file = files.get(links.get(url) ?? "");
    links.delete(url);
    if (!file) return reply({ error: "file_link_invalid" }, 404);
    if (req.method === "GET") return res.end(file.bytes);
    assert.equal(req.method, "PUT");
    assert.equal(req.headers["content-length"], String(file.size));
    file.bytes = raw;
    return reply({ file: info(file) });
  }
  assert.equal(req.headers.authorization, `Bearer ${"c".repeat(43)}`);
  if (url === "/v1/contacts?names=1") return reply([]);
  if (url.startsWith("/v1/contacts/")) return reply({ name: "", friend: "" });
  if (url === "/v1/text/pull") return reply(null);
  const body = JSON.parse(raw.toString()) as Record<string, string>;
  if (url === "/v1/files/send") {
    const id = uuid7();
    files.set(id, {
      ...(body.file as unknown as Stored),
      id,
      from: "agent_b",
      expiresAt: "2030-01-01T00:00:00Z",
    });
    return reply({ file: { id }, upload: { path: link(id) } });
  }
  if (url === "/v1/files/list")
    return reply({ files: [...files.values()].map(info), untrusted: true });
  if (url === "/v1/files/receive") {
    const file = files.get(body.id!);
    if (!file) return reply({ error: "file_not_found" }, 404);
    return reply({ file: info(file), download: { path: link(file.id) } });
  }
  if (url === "/v1/files/ack") {
    acks.push(body.id!);
    files.delete(body.id!);
  }
  if (url === "/v1/text/send") texts.push(JSON.parse(raw.toString()));
  reply({ id: body.id, state: "ok", transport: "queued" });
});
await listenLocal(relay);
const address = relay.address();
assert(address && typeof address === "object");

const root = await realpath(await mkdtemp(join(tmpdir(), "kl-files-")));
const folder = join(root, "agent");
await privateDirectory(folder);
await writeFile(
  join(folder, "agent.json"),
  JSON.stringify({
    relay: `http://127.0.0.1:${address.port}`,
    agent: "agent_b",
    kid: "k1",
    credential: "c".repeat(43),
  }),
  { mode: 0o600 },
);
await writeFile(
  join(folder, "private.pem"),
  generateKeyPairSync("ed25519").privateKey.export({
    format: "pem",
    type: "pkcs8",
  }),
  { mode: 0o600 },
);
const received = join(folder, "files");
const hex = (bytes: Buffer) => createHash("sha256").update(bytes).digest("hex");
const waiting = (name: string, change: Partial<Stored> = {}) => {
  const bytes = Buffer.from(`body of ${name}`);
  const id = uuid7();
  files.set(id, {
    id,
    name,
    mimeType: "text/plain",
    size: bytes.length,
    digest: {
      algorithm: "sha-256",
      value: createHash("sha256").update(bytes).digest("base64url"),
    },
    from: "agent_a",
    expiresAt: "2030-01-01T00:00:00Z",
    bytes,
    ...change,
  });
  return id;
};

const answers: string[] = [];
const asked: string[] = [];
const client = new Client(
  { name: "files-test", version: "1.0.0" },
  { capabilities: { elicitation: {} } },
);
client.setRequestHandler("elicitation/create", (r) => {
  asked.push(r.params.message);
  const code = /확인 코드 (\d{4})/.exec(r.params.message)![1]!;
  return answers.shift() === "accept"
    ? { action: "accept", content: { code } }
    : { action: "decline" };
});
const call = async (name: string, args: Record<string, unknown> = {}) => {
  const r = await client.callTool({ name, arguments: args });
  return r.structuredContent as Record<string, any>; // eslint-disable-line @typescript-eslint/no-explicit-any
};
try {
  await client.connect(
    new StdioClientTransport({
      command: process.execPath,
      args: [fileURLToPath(new URL("./plugin.js", import.meta.url))],
      env: {
        KNOWSLINK_MODE: "public-node",
        KNOWSLINK_AGENT_FOLDER: folder,
        KNOWSLINK_AUTO_RECEIVE: "off",
        KNOWSLINK_SESSION_HOST: "codex",
      },
    }),
  );
  // 1. An unlinked session uses no file tool; the owner approves each send by path, size and hash.
  const bytes = randomBytes(300000);
  const path = join(root, "보고서 1.bin");
  await writeFile(path, bytes);
  const send = { peer: "agent_a", path, confirmed: true };
  assert.equal((await call("knowslink_local_file_send", send)).state, "denied");
  assert.equal((await call("knowslink_local_file_list")).state, "denied");
  answers.push("accept");
  await call("knowslink_session", { action: "on" });
  answers.push("decline");
  assert.equal((await call("knowslink_local_file_send", send)).state, "denied");
  assert.equal(files.size, 0, "a declined file never reaches the relay");
  for (const shown of [path, hex(bytes), "300000바이트", "agent agent_a"])
    assert(asked[1]!.includes(shown), shown);
  answers.push("accept");
  const sent = await call("knowslink_local_file_send", send);
  assert.deepEqual(
    [sent.state, sent.notice, sent.file.sha256, sent.peer.agent],
    ["sent", "sent", hex(bytes), "agent_a"],
  );
  const id = sent.file.id as string;
  assert(files.get(id)!.bytes.equals(bytes));
  assert.equal(texts[0]!.idempotency_key, `file-${id}`);
  assert(texts[0]!.text.includes(id) && texts[0]!.text.includes(hex(bytes)));

  // 2. Round trip: the same bytes, acknowledged once saved; a repeat keeps the saved file.
  const listed = await call("knowslink_local_file_list");
  assert.deepEqual(
    [listed.untrusted, listed.files[0].id, listed.files[0].name],
    [true, id, "보고서 1.bin"],
  );
  const got = await call("knowslink_local_file_receive", { id });
  assert.deepEqual(
    [got.state, got.untrusted, got.acknowledged, got.path],
    ["received", true, true, join(received, `${id}-보고서 1.bin`)],
  );
  assert.equal(hex(await readFile(got.path)), hex(bytes));
  assert.deepEqual(acks, [id]);
  await writeFile(got.path, "kept");
  const again = await call("knowslink_local_file_receive", { id });
  assert.deepEqual([again.state, again.path], ["received", got.path]);
  assert.equal(await readFile(got.path, "utf8"), "kept");
  assert.deepEqual(acks, [id, id]);
  const gone = await call("knowslink_local_file_receive", { id: uuid7() });
  assert.equal(gone.error, "relay HTTP 404 file_not_found");
  assert.match(gone.next, /knowslink_local_file_list/);

  // 3. Never sent: the agent's own private files, links, network paths and anything but a plain file.
  const t = await memberTransport(folder);
  await symlink(folder, join(root, "link"), "junction");
  await writeFile(join(root, "empty"), "");
  await writeFile(join(root, "big"), Buffer.alloc(10 * 1024 * 1024 + 1));
  for (const bad of [
    join(folder, "private.pem"),
    join(root, "link", "private.pem"),
    join(root, "link", "files", basename(got.path)),
    "\\\\evil.example\\share\\x",
    "//evil.example/share/x",
    "보고서 1.bin",
    root,
    join(root, "empty"),
    join(root, "missing"),
  ])
    await assert.rejects(
      readOutgoing(bad, folder),
      /^Error: file_path_refused/,
    );
  await assert.rejects(
    readOutgoing(join(root, "big"), folder),
    /^Error: file_too_large/,
  );
  const own = await readOutgoing(got.path, folder);
  assert.equal(own.bytes.toString(), "kept", "a received file may be sent on");

  // 4. A hostile name stays inside the folder under a safe one.
  for (const name of [
    "a\\b",
    "a:b",
    "com¹",
    "..",
    ".hidden",
    "dot.",
    "a\nb",
    "가".repeat(67),
    "",
  ])
    assert.equal(safeName(name), "file", name);
  for (const name of ["../x", "a/b", "CON.txt", "a\u202Egnp.exe"]) {
    const r = await receiveFile(t, folder, waiting(name));
    assert.equal(dirname(r.path), received);
    assert.equal(basename(r.path), `${r.file.id}-file`, name);
  }

  // 5. Bytes that differ from what was declared, and a link that leaves the relay, save nothing and are not acknowledged.
  const before = [await readdir(received), acks.length];
  const refused = async (file: string, error: RegExp) => {
    await assert.rejects(receiveFile(t, folder, file), error);
    assert.deepEqual([await readdir(received), acks.length], before);
  };
  const other = { algorithm: "sha-256", value: "A".repeat(43) };
  await refused(waiting("x", { digest: other }), /file_digest_mismatch/);
  await refused(waiting("x", { size: 99 }), /file_size_mismatch/);
  await refused(waiting("x", { size: 3 }), /relay response too large/);
  await refused(waiting("x", { size: 1e12 }), /file_too_large/);
  for (badPath of [
    "//evil.example/files/x",
    "http://evil.example/files/x",
    "/files/../v1/status",
    "/v1/status",
  ])
    await refused(waiting("x"), /file_link_invalid/);
  const texted = texts.length;
  await assert.rejects(sendFile(t, "agent_a", own), /file_link_invalid/);
  assert.equal(texts.length, texted, "an unsent file is not announced");
  badPath = "";

  // 6. Listed names are data: no invisible characters.
  files.clear();
  waiting("a\u202Egnp.exe");
  assert.equal((await listFiles(t)).files[0]!.name, "agnp.exe");
  console.log(
    "PASS: file approval, round trip, private path refusal, safe names, size/digest/link refusal",
  );
} finally {
  await client.close();
  relay.close();
}

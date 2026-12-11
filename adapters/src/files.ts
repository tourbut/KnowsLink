// Files over the relay's one-time links (SAR-FILES-001): the exact bytes the owner approved go out, and received bytes are
// checked before they land in <agent folder>/files. Nothing here opens or runs a file.
import { createHash, randomUUID } from "node:crypto";
import { lstat, readdir, readFile, realpath, stat } from "node:fs/promises";
import {
  basename,
  dirname,
  isAbsolute,
  join,
  relative,
  resolve,
  sep,
} from "node:path";
import { AGENT, MESSAGE_ID } from "./core.js";
import { reopenPrivateDirectory, writeWhole } from "./private-files.js";
import { shownLabel, type TextTransport } from "./text.js";

const MAX_FILE = 10 * 1024 * 1024; // Local memory bound; the relay sets the real limit.
const folderFiles = (folder: string) => join(folder, "files");
const sha256 = (bytes: Uint8Array) =>
  createHash("sha256").update(bytes).digest();

export type Outgoing = {
  path: string;
  name: string;
  bytes: Buffer<ArrayBuffer>;
  sha256: Buffer;
};
type WaitingFile = {
  id: string;
  name: string;
  mimeType: string;
  size: number;
  digest: { algorithm: string; value: string };
  from: string;
  expiresAt: string;
};

const inside = (folder: string, path: string) => {
  const rel = relative(folder, path);
  return !isAbsolute(rel) && rel.split(sep)[0] !== "..";
};

export async function readOutgoing(
  path: string,
  folder: string,
): Promise<Outgoing> {
  const refused = new Error("file_path_refused");
  // A Windows network path is refused unread: opening one hands the user's login hash to that host.
  if (!isAbsolute(path) || /^[\\/]{2}/.test(path)) throw refused;
  const full = resolve(path);
  try {
    // The owner approves the path as shown, so no part of it may lead somewhere else.
    for (let part = full; ; part = dirname(part)) {
      if ((await lstat(part)).isSymbolicLink()) throw refused;
      if (part === dirname(part)) break;
    }
    const st = await lstat(full);
    if (!st.isFile() || st.size === 0) throw refused;
    if (st.size > MAX_FILE) throw new Error("file_too_large");
    const [real, own] = await Promise.all([realpath(full), realpath(folder)]);
    if (inside(own, real) && !inside(folderFiles(own), real)) throw refused;
    const bytes = await readFile(full);
    if (bytes.length !== st.size) throw refused;
    return { path: full, name: basename(full), bytes, sha256: sha256(bytes) };
  } catch (e) {
    throw e instanceof Error && e.message === "file_too_large" ? e : refused;
  }
}

export async function sendFile(t: TextTransport, peer: string, file: Outgoing) {
  const info = {
    name: file.name,
    mimeType: "application/octet-stream",
    size: file.bytes.length,
  };
  const made = await t.request<{
    file: { id: string };
    upload: { path: string };
  }>("/v1/files/send", {
    to: peer,
    file: {
      ...info,
      digest: {
        algorithm: "sha-256",
        value: file.sha256.toString("base64url"),
      },
    },
  });
  const id = made.file.id;
  if (!MESSAGE_ID.test(id)) throw new Error("invalid file ID");
  await t.transfer(made.upload.path, 65536, file.bytes);
  const hex = file.sha256.toString("hex");
  const notice = await t
    .sendText(
      peer,
      `Sent the file "${info.name}" (${info.size} bytes, sha256 ${hex}). Get it within 1 hour with the KnowsLink file receive tool. File ID: ${id}`,
      `file-${id}`,
      true,
    )
    .then(
      () => "sent",
      () => "not_sent",
    );
  return { state: "sent", file: { id, ...info, sha256: hex }, notice };
}

// The relay and the sender choose these values: shown as data only, like names in text.ts.
const shown = (f: WaitingFile) => ({
  id: f.id,
  name: shownLabel(f.name),
  mimeType: shownLabel(f.mimeType),
  size: f.size,
  from: AGENT.test(f.from) ? f.from : "",
  expiresAt: shownLabel(f.expiresAt),
});

export async function listFiles(t: TextTransport) {
  const { files } = await t.request<{ files: WaitingFile[] }>(
    "/v1/files/list",
    {},
  );
  return {
    files: files.filter((f) => MESSAGE_ID.test(f.id)).map(shown),
    untrusted: true,
  };
}

const RESERVED =
  /^(con|prn|aux|nul|com[0-9¹²³]|lpt[0-9¹²³]|conin\$|conout\$) *(\.|$)/i;
// A name that could leave the folder, mislead the reader or fail on Windows is replaced whole.
export const safeName = (name: unknown): string =>
  typeof name === "string" &&
  /^[^/\\:*?"<>|\p{C}\p{Zl}\p{Zp}]+$/u.test(name) &&
  !/^[. ]|[. ]$/.test(name) &&
  !RESERVED.test(name) &&
  Buffer.byteLength(name) <= 200
    ? name
    : "file";

export async function receiveFile(
  t: TextTransport,
  folder: string,
  id: string,
) {
  if (!MESSAGE_ID.test(id)) throw new Error("file_not_found");
  const dir = folderFiles(folder);
  await reopenPrivateDirectory(dir);
  // The file is already safe here; the relay drops an unacknowledged copy after an hour anyway.
  const ack = () =>
    t.request("/v1/files/ack", { id }).then(
      () => true,
      () => false,
    );
  const saved = (await readdir(dir)).find((n) => n.startsWith(`${id}-`));
  if (saved) {
    const path = join(dir, saved);
    const { size } = await stat(path);
    return {
      state: "received",
      path,
      file: { id, name: shownLabel(saved.slice(id.length + 1)), size },
      acknowledged: await ack(),
      untrusted: true,
    };
  }
  const { file, download } = await t.request<{
    file: WaitingFile;
    download: { path: string };
  }>("/v1/files/receive", { id });
  if (file.id !== id) throw new Error("file_not_found");
  if (!(Number.isSafeInteger(file.size) && file.size <= MAX_FILE))
    throw new Error("file_too_large");
  const bytes = await t.transfer(download.path, file.size);
  if (bytes.length !== file.size) throw new Error("file_size_mismatch");
  const digest = sha256(bytes);
  if (
    file.digest.algorithm !== "sha-256" ||
    file.digest.value !== digest.toString("base64url")
  )
    throw new Error("file_digest_mismatch");
  const path = join(dir, `${id}-${safeName(file.name)}`);
  await writeWhole(path, join(dir, `${randomUUID()}.tmp`), bytes);
  return {
    state: "received",
    path,
    file: { ...shown(file), sha256: digest.toString("hex") },
    acknowledged: await ack(),
    untrusted: true,
  };
}

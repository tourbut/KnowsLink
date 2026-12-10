// RSI-57: every connect failure reason has a row in the docs/hosts.md reason table.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { REASONS } from "./reasons.js";

const doc = await readFile(
  new URL("../../docs/hosts.md", import.meta.url),
  "utf8",
);
const section =
  doc.split("### 연결 실패와 다시 연결")[1]?.split("\n### ")[0] ?? "";
// First cell of each table row; one row may list several codes joined by `·`.
const listed = [...section.matchAll(/^\|([^|\n]*)\|/gm)].flatMap((row) =>
  [...row[1]!.matchAll(/`([a-z_]+)`/g)].map((code) => code[1]),
);
assert.ok(REASONS.length > 0, "no reasons exported");
assert.deepEqual(
  REASONS.filter((r) => !listed.includes(r)),
  [],
  "docs/hosts.md reason table is missing codes",
);

// RSI-63: every NEXT_BY_CODE code is named in the adapters README send-failure paragraph.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { NEXT_BY_CODE } from "./mcp-shared.js";

const codes = [...NEXT_BY_CODE.keys()];
const word = (code: string) => new RegExp(`(?<![a-z_])${code}(?![a-z_])`, "g");
const missing = (text: string) => codes.filter((c) => !word(c).test(text));

const readme = await readFile(new URL("../README.md", import.meta.url), "utf8");
const paragraph = readme
  .split("\n")
  .find((line) => line.startsWith("불확실한 송신은"));
assert.ok(paragraph, "README send-failure paragraph not found");
assert.ok(codes.length > 0, "NEXT_BY_CODE is empty");
assert.deepEqual(missing(paragraph), [], "README paragraph is missing codes");
// The check must catch a paragraph that drops any one code.
for (const code of codes)
  assert.deepEqual(missing(paragraph.replace(word(code), "")), [code]);
console.log(`readme-next: ${codes.length} codes named`);

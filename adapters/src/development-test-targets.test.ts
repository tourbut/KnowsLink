// RSI-97: the `make test` row in docs/development.md names every target of the Makefile `test` bundle.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const read = (path: string) =>
  readFile(new URL(`../../${path}`, import.meta.url), "utf8");
// The recipe is the tab-indented lines under `test:`.
const recipe =
  (await read("Makefile")).match(/^test:.*\r?\n((?:\t.*\r?\n)+)/m)?.[1] ?? "";
const targets = recipe.match(/\btest-[\w-]+/g) ?? [];
const row =
  (await read("docs/development.md")).match(/^\| `make test` \|.*$/m)?.[0] ??
  "";
assert.ok(targets.length > 0, "no test-* targets in the Makefile test recipe");
assert.deepEqual(
  targets.filter((t) => !row.includes(`\`${t}\``)),
  [],
  "docs/development.md `make test` row is missing targets",
);

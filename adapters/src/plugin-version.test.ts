// Every place that carries the plugin version agrees with the claude plugin.json (plugin-release.md, section 2).
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const V = String.raw`(\d+\.\d+\.\d+)`;
const manifest = String.raw`"version": "${V}"`;
const installUrl = String.raw`/install/${V}/`;
// docs/hosts.md "(게시 전까지 운영에는 <판>이 …)" names the previous public release on purpose, so no pattern reads it.
const sites: Record<string, string[]> = {
  "adapters/.codex-plugin/plugin.json": [manifest],
  "adapters/.cursor-plugin/plugin.json": [manifest],
  "adapters/.grok-plugin/plugin.json": [manifest],
  "adapters/manifest.json": [manifest],
  "adapters/src/mcp.ts": [String.raw`name: "knowslink", version: "${V}"`],
  "adapters/README.md": [
    installUrl,
    `현재 버전은 \`${V}\``,
    `\`?"?version"?: "?${V}`,
  ],
  "docs/hosts.md": [installUrl, `${V}(?:이|가) 현재 설치기 버전`],
};

const root = new URL("../../", import.meta.url);
const read = (path: string) => readFile(new URL(path, root), "utf8");
const base: string = JSON.parse(
  await read("adapters/.claude-plugin/plugin.json"),
).version;
const texts: Record<string, string> = {};
for (const path of Object.keys(sites)) texts[path] = await read(path);

const matches = (text: string, pattern: string) => [
  ...text.matchAll(new RegExp(pattern, "g")),
];

// A pattern that finds nothing is a failure too: a moved or reworded site must not pass silently.
function drift(input: Record<string, string>): string[] {
  return Object.entries(sites).flatMap(([path, patterns]) =>
    patterns.flatMap((pattern) => {
      const found = matches(input[path]!, pattern).map((m) => m[1]);
      if (!found.length) return [`${path}: no match for ${pattern}`];
      return found
        .filter((v) => v !== base)
        .map((v) => `${path}: ${v}, expected ${base}`);
    }),
  );
}

assert.deepEqual(drift(texts), []);

// One changed spot in an in-memory copy is reported for its file; the real files stay untouched.
const other = "999.0.0";
let checked = 0;
for (const [path, patterns] of Object.entries(sites))
  for (const pattern of patterns)
    for (const m of matches(texts[path]!, pattern)) {
      const text = texts[path]!;
      const changed =
        text.slice(0, m.index) +
        m[0].replace(m[1]!, other) +
        text.slice(m.index + m[0].length);
      assert.deepEqual(drift({ ...texts, [path]: changed }), [
        `${path}: ${other}, expected ${base}`,
      ]);
      checked++;
    }

console.log(
  `plugin version ${base} matches in ${Object.keys(sites).length} files; each of ${checked} changed spots is reported`,
);

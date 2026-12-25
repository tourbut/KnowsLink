// Runs the built dist/*.test.js files in parallel (longest first); output is printed per file, any failure exits 1.
import { spawn } from "node:child_process";
import { readdirSync } from "node:fs";
import { availableParallelism } from "node:os";

const files = [
  "inbox",
  "connect-simple",
  "codex-session",
  "files",
  "setup-connect",
  "mcp",
  "trial-boundaries",
  "connect",
  "login",
  "inbox-files",
  "inbox-retry",
  "events",
  "grok-wake",
  "owner-text",
  "session-lock",
  "orca",
  "orca-bin",
  "orca-tools-add",
  "orca-watch-proc",
  "orca-watch-folder",
  "failure-reasons",
  "relay-failure",
  "hosts-reasons",
  "plugin-version",
  "status-version",
  "readme-next",
  "docs-status-events",
  "private-recheck",
  "development-test-targets",
];
// A test missing from the list still runs, last. src decides, so a stale dist file of a deleted test does not run.
for (const file of readdirSync("src")) {
  const name = file.replace(/\.test\.ts$/, "");
  if (name !== file && !files.includes(name)) files.push(name);
}
const limit = Math.min(
  Number(process.env.TEST_JOBS) || 4,
  availableParallelism(),
);
const failed = [];
let next = 0;

async function worker() {
  while (next < files.length) {
    const name = `dist/${files[next++]}.test.js`;
    const started = Date.now();
    const child = spawn(process.execPath, [name], {
      stdio: ["ignore", "pipe", "pipe"],
    });
    let out = "";
    for (const stream of [child.stdout, child.stderr])
      stream.on("data", (d) => (out += d));
    const code = await new Promise((done) => {
      child.on("error", () => done(-1));
      child.on("close", (c) => done(c ?? -1));
    });
    if (code !== 0) failed.push(name);
    console.log(
      `--- ${code === 0 ? "ok" : "FAIL"} ${name} (${Math.round((Date.now() - started) / 1000)}s)\n${out}`,
    );
  }
}

await Promise.all(Array.from({ length: limit }, worker));
if (failed.length) {
  console.error(`FAILED: ${failed.join(", ")}`);
  process.exit(1);
}
console.log(`all ${files.length} test files passed`);

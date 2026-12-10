// RSI-48: the bot-chat line from toolsAdd must reach Orca as the same argv after the shell and Orca both split it.
import assert from "node:assert/strict";
import { join } from "node:path";
import { NODE_BIN, installedCommand, toolsAdd } from "./orca-host.js";

// Orca 1.4.301 `bots.tools.add`: its command tokenizer, "literal" mode on win32 and "escape" elsewhere.
// A command it marks as diverging from a shell (or an unclosed quote) is refused.
function orcaSplit(source: string, escape: boolean): string[] {
  const tokens: string[] = [];
  let word = "";
  let open = false;
  let quote = "";
  for (let i = 0; i < source.length; i++) {
    const c = source[i]!;
    const next = source[i + 1] ?? "";
    if (quote) {
      if (escape && c === "\\" && quote === '"' && next) {
        assert.ok('$`"\\'.includes(next), "refused: escape");
        word += source[++i]!;
        continue;
      }
      assert.ok(
        quote !== '"' || !(c === "`" || (c === "$" && /[({]/.test(next))),
        "refused: expansion",
      );
      if (c === quote) quote = "";
      else word += c;
    } else if (c === '"' || c === "'") {
      quote = c;
      open = true;
    } else if (escape && c === "\\" && next) {
      word += source[++i]!;
      open = true;
    } else if (/\s/.test(c)) {
      if (open) tokens.push(word);
      word = "";
      open = false;
    } else {
      assert.ok(
        !";&|<>`".includes(c) &&
          !(c === "#" && !open) &&
          !(c === "$" && /[({'"]/.test(next)),
        "refused: shell syntax",
      );
      word += c;
      open = true;
    }
  }
  assert.equal(quote, "", "refused: unclosed quote");
  if (open) tokens.push(word);
  return tokens;
}

// The one shell word toolsAdd writes, as PowerShell 7 (win32) or sh reads it.
function shellWord(line: string, platform: NodeJS.Platform): string {
  const word = /^orca bot tools add (.*) --name knowslink$/.exec(line)![1]!;
  const inner = word.slice(1, -1);
  if (word.startsWith('"')) {
    assert.doesNotMatch(inner, /["$`]/);
    return inner;
  }
  const apostrophe = platform === "win32" ? "''" : "'\\''";
  const parts = inner.split(apostrophe);
  assert.ok(
    parts.every((p) => !p.includes("'")),
    "shell word ends early",
  );
  return parts.join("'");
}

const dirs = [
  "C:\\K\\orca",
  "C:\\Users\\Hong Gil\\AppData\\Local\\KnowsLink\\orca",
  "C:\\Users\\O'Brien\\AppData\\Local\\KnowsLink\\orca",
  "C:\\Users\\Hong O'Brien\\AppData\\Local\\KnowsLink\\orca",
  "C:\\Users\\A&B\\AppData\\Local\\KnowsLink\\orca",
  "C:\\Users\\A$B C\\AppData\\Local\\KnowsLink\\orca",
];
for (const dir of dirs)
  for (const platform of ["win32", "linux"] as const)
    assert.deepEqual(
      orcaSplit(
        shellWord(
          toolsAdd(installedCommand(dir, "orca", "start"), platform),
          platform,
        ),
        // Separators come from this host's join, so Orca's mode follows the host.
        process.platform !== "win32",
      ),
      [join(dir, NODE_BIN), join(dir, "dist", "plugin.js"), "orca", "start"],
      `${platform} ${dir}`,
    );

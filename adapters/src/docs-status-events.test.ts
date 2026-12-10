// RSI-69: README and SKILL name the arrival-notice keys, the knowslink_status states/keys and relay lookup, and the default-folder hosts the code uses.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const read = (path: string) => readFile(new URL(path, import.meta.url), "utf8");
const [events, connect, defaults, readme, skill] = await Promise.all([
  read("../src/mcp-events.ts"),
  read("../src/mcp-connect.ts"),
  read("../src/defaults.ts"),
  read("../README.md"),
  read("../skills/knowslink/SKILL.md"),
]);
const line = (text: string, start: string) => {
  const found = text.split("\n").find((l) => l.startsWith(start));
  assert.ok(found, `line not found: ${start}`);
  return found;
};
const sorted = (keys: Iterable<string>) => [...new Set(keys)].sort();

// 1. Arrival notice data keys.
const noticeKeys = (code: string) => {
  const block =
    /data: \{(\s*event: "knowslink_text_received"[\s\S]*?)\n\s*\},\n\s*\}\);/.exec(
      code,
    )?.[1];
  assert.ok(block, "notice data block not found");
  // One key per line: `key: value`, shorthand `key,` or `...(key ? { key } : {})`.
  return sorted(
    [...block.matchAll(/^\s*(?:\.\.\.\(\w+ \? \{ )?(\w+)\b/gm)].map(
      (m) => m[1]!,
    ),
  );
};
const readmeNotice = (doc: string) =>
  sorted(
    /`\{([a-z,]+)\}`만 알린다/
      .exec(line(doc, "`public-node` MCP는 연결 폴더가"))?.[1]
      ?.split(",") ?? [],
  );
const skillNotice = (doc: string) => {
  const part = /notice with only (.*?) \(/.exec(
    line(doc, "In public-node mode"),
  )?.[1];
  return sorted([...(part ?? "").matchAll(/`(\w+)`/g)].map((m) => m[1]!));
};
const notice = (code: string, r: string, s: string) => {
  const keys = noticeKeys(code);
  assert.deepEqual(readmeNotice(r), keys, "README notice keys");
  assert.deepEqual(skillNotice(s), keys, "SKILL notice keys");
};

// 2. knowslink_status states, result keys and the relay contacts lookup (README).
const statusFacts = (code: string) => {
  const handler = code.slice(code.indexOf('"knowslink_status",'));
  const last = handler.slice(handler.lastIndexOf("return trialResult({"));
  return {
    states: sorted(
      [...handler.matchAll(/"([a-z]+(?:_[a-z]+)+)"/g)].map((m) => m[1]!),
    ).concat("held"),
    keys: sorted(
      [...last.matchAll(/(?<!\.\.\.)\b(\w+)(?=,|:|\s+\})/g)].map((m) => m[1]!),
    ),
    relay: /\.contacts\(\)/.test(handler),
  };
};
const status = (code: string, r: string) => {
  const facts = statusFacts(code);
  const p = line(r, "`knowslink_status`의 `state`는 설정만 읽어");
  for (const word of [...facts.states, ...facts.keys, "version"])
    assert.ok(p.includes(`\`${word}\``), `README status lacks ${word}`);
  assert.equal(p.includes("relay에 연락처를 조회"), facts.relay, "relay");
  assert.ok(!r.includes("`knowslink_status`는 네트워크에 접속하지 않는다"));
};

// 3. Default folder hosts.
const hosts = (code: string) => {
  const list = /\[([^\]]*)\]\.includes\(\s*env\.KNOWSLINK_HOST/.exec(code)?.[1];
  assert.ok(list, "host list not found");
  return [...list.matchAll(/"(\w+)"/g)].map((m) => m[1]!).concat("local");
};
const folder = (code: string, r: string, s: string) => {
  assert.match(code, /`\$\{host\}-agent`/);
  const rp = line(r, "`KNOWSLINK_AGENT_FOLDER`를 생략하면");
  const sp = line(s, "When the user asks to connect this client");
  assert.match(sp, /`KNOWSLINK_AGENT_FOLDER` is optional/);
  assert.match(sp, /<host>-agent/);
  for (const h of hosts(code)) {
    assert.ok(rp.includes(`\`${h}\``), `README folder lacks ${h}`);
    assert.ok(sp.includes(`\`${h}\``), `SKILL folder lacks ${h}`);
  }
};

notice(events, readme, skill);
status(connect, readme);
folder(defaults, readme, skill);

// Each check fails on an in-memory copy that changes one place.
const fails = (run: () => void, what: string) =>
  assert.throws(run, assert.AssertionError, `not caught: ${what}`);
fails(
  () => notice(events, readme.replace("from,name,", "from,"), skill),
  "README notice",
);
fails(
  () => notice(events, readme, skill.replace("`name`, `pending`", "`pending`")),
  "SKILL notice",
);
fails(
  () =>
    notice(
      events.replace("pending,\n", "pending,\n      extra: 1,\n"),
      readme,
      skill,
    ),
  "code notice",
);
fails(
  () => status(connect, readme.replaceAll("`contacts`", "연락처")),
  "README contacts",
);
fails(
  () =>
    status(
      connect,
      readme.replace("시험 모드의 `trial_configured_unverified`", "시험 모드"),
    ),
  "README trial state",
);
fails(
  () => status(connect.replace(".contacts()", ".list()"), readme),
  "code relay lookup",
);
fails(
  () => folder(defaults, readme.replace("`grok`·`orca`", "`grok`"), skill),
  "README hosts",
);
fails(
  () =>
    folder(defaults, readme, skill.replace("`orca`, otherwise", "otherwise")),
  "SKILL hosts",
);
fails(
  () => folder(defaults.replace('"orca"]', '"orca", "dots"]'), readme, skill),
  "code hosts",
);
console.log(
  `docs match notice keys ${noticeKeys(events).join(",")}, status ${statusFacts(connect).keys.join(",")}, hosts ${hosts(defaults).join(",")}`,
);

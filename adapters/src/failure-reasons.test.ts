// RSI-53: only network failures read as unreachable; server errors and surprising answers get their own reason (KO/EN).
import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { PrivateFolderError } from "./private-files.js";
import { failureOf, type Reason } from "./reasons.js";
import { relayHttpError } from "./core.js";

const root = await mkdtemp(join(tmpdir(), "kl-reasons-"));
const none = join(root, "none");
const lost = join(root, "lost");
const err = (m: string) => new Error(m);
// [input, reason, ko message part, en message part, folder]
const cases: [unknown, Reason, string, string, string?][] = [
  [err("relay unreachable"), "unreachable", "인터넷 연결", "internet"],
  [new TypeError("terminated"), "unreachable", "인터넷 연결", "internet"],
  [
    new DOMException("relay request timed out", "TimeoutError"),
    "unreachable",
    "인터넷 연결",
    "internet",
  ],
  [err("anything else"), "unreachable", "인터넷 연결", "internet"],
  [err("relay HTTP 503"), "server_unavailable", "일시적인", "temporary"],
  [err("relay HTTP 500 unavailable"), "server_unavailable", "일시적", "temp"],
  [err("relay HTTP 400"), "unexpected", "(HTTP 400)", "(HTTP 400)"],
  [
    err("relay HTTP 401 invalid_auth"),
    "unexpected",
    "(HTTP 401)",
    "(HTTP 401)",
  ],
  [new SyntaxError("Unexpected token"), "unexpected", "예상하지", "unexpected"],
  [err("empty relay response"), "unexpected", "예상하지", "unexpected"],
  [err("invalid approval"), "unexpected", "예상하지", "unexpected"],
  [err("relay HTTP 429 agent_rate"), "agent_rate", "새 에이전트", "new agents"],
  [
    err("relay HTTP 409 service_capacity"),
    "service_capacity",
    "용량",
    "can't add",
  ],
  [err("relay HTTP 429 rate_limited"), "rate_limited", "요청이", "Too many"],
  [err("login expired"), "expired", "시간이 지났", "timed out"],
  [err("login cancelled"), "cancelled", "취소", "cancelled"],
  [new PrivateFolderError(none), "private_folder", "비공개 폴더", "private"],
  [err("relay HTTP 503"), "unconfirmed", "키 저장", "key storage", lost],
];
try {
  await mkdir(lost);
  await writeFile(
    join(lost, "pending.json"),
    JSON.stringify({ mode: "register", agent: "agent_1" }),
  );
  for (const language of ["ko", "en"] as const) {
    process.env.KNOWSLINK_LANG = language;
    for (const [e, reason, ko, en, folder] of cases) {
      const f = await failureOf(e, folder ?? none);
      const label = `${language} ${String(e)}`;
      assert.equal(f.reason, reason, label);
      assert.ok(f.message.includes(language === "ko" ? ko : en), label);
      assert.doesNotMatch(f.message, /<|invalid_auth|Unexpected token/, label);
      if (reason === "unexpected" && !String(e).includes("relay HTTP"))
        assert.doesNotMatch(f.message, /HTTP/, label);
    }
    // The relay's cause and next step for a connect refusal shows with its code; damaged or code-less text never does.
    const said = "This key is already registered. Start again from the app.";
    for (const [status, body, shown] of [
      [409, { error: "key_exists", error_description: said }, true],
      [422, { error: "invalid_signature", error_description: said }, true],
      [409, { error: "key_exists", error_description: "a\u001b[31mb" }, false],
      [409, { error: "key_exists", error_description: "a\u202eb" }, false],
      [409, { error: "key_exists", error_description: "a\u200bb" }, false],
      [409, { error: "not_a_code", error_description: said }, false],
    ] as const) {
      const f = await failureOf(relayHttpError(status, body), none);
      const label = `${language} ${JSON.stringify(body)}`;
      assert.equal(f.reason, "unexpected", label);
      assert.ok(f.message.includes(`(HTTP ${status})`), label);
      assert.equal(
        f.message.endsWith(` [${body.error}] ${said}`),
        shown,
        label,
      );
      for (const hidden of ["\u001b", "\u202e", "\u200b"])
        assert.ok(!f.message.includes(hidden), label);
    }
    // An approved attempt the relay refused to complete keeps its state, reason, agent and name and adds the relay's text.
    for (const [status, code] of [
      [401, "invalid_auth"],
      [403, "sender_not_allowed"],
      [409, "capacity"],
    ] as const) {
      const f = await failureOf(
        relayHttpError(status, { error: code, error_description: said }),
        lost,
      );
      const label = `${language} unconfirmed ${code}`;
      assert.equal(f.state, "unconfirmed", label);
      assert.equal(f.reason, "unconfirmed", label);
      assert.equal(f.agent, "agent_1", label);
      assert.equal(f.name, "", label);
      assert.ok(
        f.message.includes(language === "ko" ? "키 저장" : "key storage"),
        label,
      );
      assert.ok(f.message.endsWith(` [${code}] ${said}`), label);
    }
    // The relay's "time shown" appears once, after its text; a time that fails the check, or beside a text that names
    // no time (capacity's "a few minutes"), never does.
    for (const [code, retry, tail] of [
      [
        "rate_limited",
        "2026-10-27T01:02:03Z",
        ` [rate_limited] ${said} (2026-10-27 01:02 UTC)`,
      ],
      [
        "rate_limited",
        "2026-10-27T01:02:03.123Z",
        ` [rate_limited] ${said} (2026-10-27 01:02 UTC)`,
      ],
      ["rate_limited", "not a time", ` [rate_limited] ${said}`],
      ["rate_limited", "1", ` [rate_limited] ${said}`],
      ["rate_limited", "2026-10-27T01:02:03-05:00", ` [rate_limited] ${said}`],
      ["capacity", "2026-10-27T01:02:03Z", ` [capacity] ${said}`],
    ] as const) {
      const f = await failureOf(
        relayHttpError(429, {
          error: code,
          error_description: said,
          retry_at: retry,
        }),
        lost,
      );
      assert.equal(f.reason, "unconfirmed", retry);
      assert.ok(f.message.endsWith(tail), `${language} ${f.message}`);
      assert.equal(
        f.message.split(" UTC").length - 1,
        tail.includes(" UTC") ? 1 : 0,
        retry,
      );
    }
  }
} finally {
  await rm(root, { recursive: true, force: true });
}
process.stdout.write(
  "PASS: connect failure reasons for network, 5xx, unexpected and existing codes in ko and en\n",
);

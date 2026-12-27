// Orca bot host on this PC (SAR-ORCA-HOST-001/002): one watch per agent folder, fixed install and per-user autostart.
// Nothing here prints keys or message text: only paths, IDs, pids and states.
import { spawn, type ExecFileOptions } from "node:child_process";
import { accessSync, constants, statSync } from "node:fs";
import {
  copyFile,
  mkdir,
  open,
  readFile,
  rm,
  stat,
  writeFile,
} from "node:fs/promises";
import { homedir } from "node:os";
import {
  basename,
  delimiter,
  dirname,
  isAbsolute,
  join,
  resolve,
} from "node:path";
import { root } from "./defaults.js";
import {
  execAsync,
  liveWatch,
  quiet,
  sameAgentWatches,
  watchLock,
} from "./orca-watch.js";
import { noticeFolder, readGrant } from "./orca-notice.js";
import { memberTransport } from "./text.js";

export {
  claimWatch,
  execAsync,
  isWatch,
  liveWatch,
  processInfo,
  releaseWatch,
  sameAgentWatches,
  watchFolder,
  watchFolders,
  watchLock,
  type ProcessInfo,
} from "./orca-watch.js";
// No control characters and no leading dash, so the value can only be one argv operand.
export const argValue = (v: string | undefined, max: number): v is string =>
  !!v && [...v].length <= max && !/[\p{Cc}]/u.test(v) && !v.startsWith("-");
export const flag = (argv: string[], name: string) => {
  const at = argv.indexOf(name);
  return at >= 0 ? argv[at + 1] : undefined;
};
export const say = (event: unknown) =>
  process.stdout.write(JSON.stringify(event) + "\n");

// Orca's own data root: %LOCALAPPDATA%\KnowsLink on Windows, ${XDG_DATA_HOME:-~/.local/share}/knowslink on Linux
// (SAR-ORCA-LINUX-BUNDLE-001). Only Orca uses the Linux root, so other hosts' default folders stay as they were.
export const orcaRoot = (env: NodeJS.ProcessEnv = process.env) =>
  root ??
  (process.platform === "linux"
    ? join(env.XDG_DATA_HOME || join(homedir(), ".local", "share"), "knowslink")
    : undefined);
// Orca 1.4 refuses a send with no sender (no_active_sender_terminal), and an autostarted watch has no terminal.
// A fixed name no pane owns: a real pane handle would act on that pane's mailbox, and an "orca:" name is Orca's own.
export const DOORBELL_FROM = "knowslink-watch";
// A chat's shell carries its identity in many variables (session, terminal, pane, bot, launch token, another server's
// address), and Orca 1.4.323 refuses the name above beside one (consumer_fenced). So of Orca's own only what finds this
// computer's Orca stays, as at logon. The agent program's own session variables go too: Orca reads some as a caller, and
// a watch that runs for weeks has no use for a chat's token.
const CALLER =
  /^(ORCA_(?!(USER_DATA_PATH|HELM_BIN)$)|CLAUDE|CODEX_|(HERMES_SESSION|HERMES_SESSION_CHAT|ANTIGRAVITY_CONVERSATION)_ID$)/i;
// For every Orca call and for the watch, which outlives the chat that started it.
export function orcaEnv(env: NodeJS.ProcessEnv = process.env) {
  const out = Object.fromEntries(
    Object.entries(env).filter(([k]) => !CALLER.test(k)),
  );
  // An Orca plugin worker runs without APPDATA, and orca on Windows needs it to find its runtime.
  if (process.platform === "win32" && !env.APPDATA)
    out.APPDATA = join(homedir(), "AppData", "Roaming");
  return out;
}
export type Exec = (
  bin: string,
  args: string[],
  options: ExecFileOptions,
) => Promise<unknown>;
// Only Orca's error code (e.g. no_active_sender_terminal): its stderr also echoes the command, body included.
export const orcaError = (e: unknown) =>
  /error: ([a-z_]{1,64}):/.exec(
    String((e as { stderr?: unknown }).stderr ?? ""),
  )?.[1];
// "ok" when Orca answers and its CLI does not refuse this caller (consumer_fenced), else the error code. A peek at the
// sender name's own mailbox sends and marks nothing. Only a real send shows that Orca delivers and that the bot exists.
export const doorbellCheck = (bin: string, run: Exec = execAsync) =>
  run(bin, ["orchestration", "check", "--terminal", DOORBELL_FROM, "--peek"], {
    shell: false,
    windowsHide: true,
    timeout: 10000,
    env: orcaEnv(),
  }).then(
    () => "ok",
    (e: unknown) => orcaError(e) ?? "failed",
  );
export const NODE_BIN = process.platform === "win32" ? "node.exe" : "node";

// Fixed install (SAR-ORCA-HOST-001): bundle, node and defaults.json under <root>\orca, so nothing depends on a worktree.
// defaults.json carries only modes, the relay URL, the folder path and the bot name; keys stay in the agent folder.
export function orcaDefaults(folder: string, bot: string, relay: string) {
  return {
    KNOWSLINK_MODE: "public-node",
    RELAY_URL: relay,
    KNOWSLINK_HOST: "orca",
    KNOWSLINK_AGENT_FOLDER: folder,
    KNOWSLINK_ORCA_BOT: bot,
    // The watch is the one automatic receiver; the bot's MCP reads the shared inbox and pulls only when asked.
    KNOWSLINK_AUTO_RECEIVE: "off",
  };
}
// Orca 1.4.301 splits the command at unquoted spaces; ' and " both quote. A backslash is literal on win32; elsewhere
// (a folder such as /home/DOMAIN\user) it escapes, except inside single quotes.
const quote = (p: string) =>
  process.platform !== "win32" && p.includes("\\")
    ? p.includes("'")
      ? `"${p.replaceAll("\\", "\\\\")}"`
      : `'${p}'`
    : /[\s'&$]/.test(p)
      ? `"${p}"`
      : p;
// The one line for the bot chat. Single quotes inside double quotes survive Windows PowerShell 5.1, which drops
// embedded double quotes. A path with ' or $ needs the reverse form: right in PowerShell 7 (win32) and sh only.
export const toolsAdd = (mcp: string, platform = process.platform) => {
  const word = /['$]/.test(mcp)
    ? `'${mcp.replaceAll("'", platform === "win32" ? "''" : "'\\''")}'`
    : `"${mcp.replaceAll('"', "'")}"`;
  return `orca bot tools add ${word} --name knowslink`;
};
export const installedCommand = (dir: string, ...args: string[]) =>
  [join(dir, NODE_BIN), join(dir, "dist", "plugin.js"), ...args]
    .map(quote)
    .join(" ");
const RUN_KEY = "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run";
export const RUN_VALUE = "KnowsLinkOrcaWatch";
// Per-user logon start without admin rights: reg.exe argv for the HKCU Run value, or its removal.
export const autostartArgs = (command?: string) =>
  command
    ? ["add", RUN_KEY, "/v", RUN_VALUE, "/t", "REG_SZ", "/d", command, "/f"]
    : ["delete", RUN_KEY, "/v", RUN_VALUE, "/f"];
// Linux logon start (SAR-ORCA-LINUX-BUNDLE-001): a systemd user service, no root. Without linger it runs only while
// the owner is logged in; install never runs `loginctl enable-linger`.
export const SERVICE = "knowslink-orca.service";
export const serviceFile = (env: NodeJS.ProcessEnv = process.env) =>
  join(
    env.XDG_CONFIG_HOME || join(homedir(), ".config"),
    "systemd",
    "user",
    SERVICE,
  );
// One double-quoted unit word: % is a specifier everywhere, $ a variable only in ExecStart.
export const unitWord = (s: string, exec = true) => {
  if (/[\p{Cc}]/u.test(s)) throw new Error("usage");
  const q = s.replace(/[\\"]/g, "\\$&").replace(/%/g, "%%");
  return `"${exec ? q.replace(/\$/g, "$$$$") : q}"`;
};
// The absolute executable a name resolves to on PATH (a name with a slash resolves from here), or null.
export function findExec(bin: string, path = process.env.PATH ?? "") {
  const tries =
    isAbsolute(bin) || bin.includes("/")
      ? [resolve(bin)]
      : path
          .split(delimiter)
          .filter(Boolean)
          .map((d) => resolve(d, bin));
  return (
    tries.find((p) => {
      try {
        accessSync(p, constants.X_OK);
        return statSync(p).isFile();
      } catch {
        return false;
      }
    }) ?? null
  );
}
// Exit code of a watch that finds another live watch on its folder; the service does not restart on it.
export const WATCH_HELD = 4;
// The service runs the watch in the foreground; `orca stop` (SIGTERM, exit 130) is a stop, not a failure to restart.
// systemd passes no shell variable, so the Orca CLI found at install goes in as an absolute KNOWSLINK_ORCA_BIN.
export const serviceUnit = (
  dir: string,
  folder: string,
  bot: string,
  orca: string,
  path = process.env.PATH ?? "",
) =>
  [
    "[Unit]",
    "Description=KnowsLink Orca watch",
    "",
    "[Service]",
    `ExecStart=${[join(dir, NODE_BIN), join(dir, "dist", "plugin.js"), "orca", "watch", folder, "--bot", bot].map((w) => unitWord(w)).join(" ")}`,
    // The installing shell's PATH, so the doorbell finds the Orca CLI; systemd's own PATH has only system folders.
    ...(path ? [`Environment=${unitWord(`PATH=${path}`, false)}`] : []),
    `Environment=${unitWord(`KNOWSLINK_ORCA_BIN=${orca}`, false)}`,
    "Restart=on-failure",
    "RestartSec=30",
    "SuccessExitStatus=130",
    // A detached watch left by the systemctl fallback holds the folder: stop once, not a failure every 30s.
    `RestartPreventExitStatus=${WATCH_HELD}`,
    "",
    "[Install]",
    "WantedBy=default.target",
    "",
  ].join("\n");
const systemctl = (...args: string[]) =>
  execAsync("systemctl", ["--user", ...args], quiet);
const installed = () => dirname(dirname(resolve(process.argv[1]!)));
export const configured = () => {
  const folder = process.env.KNOWSLINK_AGENT_FOLDER;
  const bot = process.env.KNOWSLINK_ORCA_BOT;
  if (!folder || !argValue(bot, 80)) throw new Error("usage");
  return { folder, bot };
};

// Starts the configured watch detached and hidden, unless one already holds the folder.
export async function start() {
  const { folder, bot } = configured();
  const held = await liveWatch(folder);
  if (held) return say({ state: "running", pid: held.pid });
  // shortcut: watch.log only grows (IDs, kinds and sizes per message); rotate it if it ever gets large.
  const log = await open(join(installed(), "watch.log"), "a", 0o600);
  try {
    const child = spawn(
      process.execPath,
      [process.argv[1]!, "orca", "watch", folder, "--bot", bot],
      {
        detached: true,
        windowsHide: true,
        stdio: ["ignore", log.fd, log.fd],
        env: orcaEnv(),
      },
    );
    child.unref();
    say({ state: "started", pid: child.pid });
  } finally {
    await log.close();
  }
}

export async function stop(folder: string) {
  const held = await liveWatch(folder);
  if (!held) return "not_running";
  process.kill(held.pid);
  await rm(watchLock(folder), { force: true });
  return "stopped";
}

// package.json engines: node >=22.22.2 <23.
export const engineOk = (v: string) => {
  const m = /^v22\.(\d+)\.(\d+)$/.exec(v.trim());
  return !!m && (+m[1]! > 22 || (+m[1]! === 22 && +m[2]! >= 2));
};
const nodeVersion = async (node: string) =>
  (await execAsync(node, ["--version"], quiet)).stdout;
// Decided before the watch stops. A running bot MCP keeps node.exe open (SAR-ORCA-INSTALL-ERR-001), so the same
// build, or an installed node within engines, stays and is never overwritten.
export async function nodeNeedsCopy(
  from: string,
  node: string,
  version = nodeVersion,
) {
  if (resolve(from) === resolve(node)) return false;
  const size = (p: string) =>
    stat(p).then(
      (s) => s.size,
      () => -1,
    );
  const [a, b] = await Promise.all([size(from), size(node)]);
  if (b < 0) return true;
  if (a === b) return false;
  return !engineOk(await version(node).catch(() => ""));
}
// Copies node.exe before the bundle; on failure the stopped watch starts again on the unchanged install, and the
// error is a short code with no path.
export async function replaceFiles(
  copies: (readonly [string, string])[],
  restart: () => Promise<void>,
) {
  for (const [from, to] of copies)
    try {
      await copyFile(from, to);
    } catch (e) {
      await restart().catch(() => undefined);
      const code = (e as NodeJS.ErrnoException).code;
      throw new Error(
        basename(to) === NODE_BIN &&
        (code === "EBUSY" || code === "EPERM" || code === "ETXTBSY")
          ? "node_in_use"
          : "copy_failed",
        { cause: e },
      );
    }
}

const installedFolder = (dir: string) =>
  readFile(join(dir, "defaults.json"), "utf8")
    .then(
      (t) =>
        (JSON.parse(t) as { KNOWSLINK_AGENT_FOLDER?: string })
          .KNOWSLINK_AGENT_FOLDER,
    )
    .catch(() => undefined);

export async function install(folder: string, argv: string[], bin: string) {
  if (process.platform !== "win32" && process.platform !== "linux")
    throw new Error("orca install is Windows or Linux only");
  const bot = flag(argv, "--bot");
  if (!argValue(bot, 80)) throw new Error("invalid orca bot or handle");
  // Checked before anything stops or changes: a service without the Orca CLI would only log doorbell failures.
  const orca = process.platform === "linux" ? findExec(bin) : null;
  if (process.platform === "linux" && !orca) throw new Error("orca_not_found");
  // A connected folder only: memberTransport and readGrant check the private files; the relay URL comes from the folder
  // itself. A notice folder (orca-notice.ts) names no agent: its bot reads through the remote connector.
  const notice = await noticeFolder(folder);
  const agent = notice ? undefined : (await memberTransport(folder)).agentId;
  const { relay } = notice
    ? await readGrant(folder)
    : (JSON.parse(await readFile(join(folder, "agent.json"), "utf8")) as {
        relay: string;
      });
  const base = orcaRoot();
  const dir = flag(argv, "--dir") ?? (base && join(base, "orca"));
  if (!dir) throw new Error("usage");
  const plugin = join(dir, "dist", "plugin.js");
  const node = join(dir, NODE_BIN);
  const copyNode = await nodeNeedsCopy(process.execPath, node);
  let stopped = false;
  // Between a pulling and a notice install the replaced watch stops too: both would ring, and the old one could pull the
  // messages a notice bot reads itself.
  const previous = await installedFolder(dir);
  const replaced =
    previous && (notice || (await noticeFolder(previous)))
      ? previous
      : undefined;
  for (const f of new Set([
    folder,
    process.env.KNOWSLINK_AGENT_FOLDER,
    replaced,
  ]))
    if (f && (await stop(f)) === "stopped") stopped = true;
  // An older folder's watch of this agent stops too; one it cannot stop (no live lock) is named for the owner.
  const old = { stopped: [] as string[], running: [] as string[] };
  for (const f of agent ? await sameAgentWatches(folder, agent) : [])
    old[(await stop(f)) === "stopped" ? "stopped" : "running"].push(f);
  await mkdir(join(dir, "dist"), { recursive: true });
  const copies: [string, string][] = [];
  if (copyNode) copies.push([process.execPath, node]);
  if (resolve(process.argv[1]!) !== resolve(plugin))
    copies.push([process.argv[1]!, plugin]);
  await replaceFiles(copies, async () => {
    if (stopped)
      await execAsync(node, [plugin, "orca", "start"], {
        ...quiet,
        env: orcaEnv(), // The installed version may be one that does not clean its own.
      });
  });
  await writeFile(
    join(dir, "defaults.json"),
    JSON.stringify(orcaDefaults(resolve(folder), bot, relay), null, 2) + "\n",
  );
  let auto: object = { autostart: RUN_VALUE };
  let watch: unknown;
  if (process.platform === "win32")
    await execAsync(
      "reg.exe",
      autostartArgs(installedCommand(dir, "orca", "start")),
      quiet,
    );
  else {
    const file = serviceFile();
    await mkdir(dirname(file), { recursive: true });
    await writeFile(file, serviceUnit(dir, resolve(folder), bot, orca!));
    try {
      await systemctl("daemon-reload");
      await systemctl("enable", SERVICE);
      await systemctl("restart", SERVICE);
      watch = { state: "started", service: SERVICE };
      auto = { autostart: file, systemd: "enabled" };
    } catch {
      // No user systemd (container, no session bus): the file stays for later, and the watch starts detached now.
      auto = { autostart: file, systemd: "unavailable" };
    }
  }
  if (!watch) {
    const started = (await execAsync(
      node,
      [plugin, "orca", "start"],
      quiet,
    )) as {
      stdout: string;
    };
    watch = JSON.parse(started.stdout.trim()) as unknown;
  }
  // Orca may be closed now and open later: a failed check is shown, and the install stands.
  const doorbell = await doorbellCheck(bin);
  // A notice bot gets no local MCP: its tools are the remote connector's.
  if (notice)
    return say({
      installed: dir,
      watches: "arrivals",
      ...auto,
      watch,
      doorbell,
    });
  const mcp = installedCommand(dir);
  say({
    installed: dir,
    agent,
    ...auto,
    watch,
    doorbell,
    ...(old.stopped.length || old.running.length ? { oldWatches: old } : {}),
    mcp,
    toolsAdd: toolsAdd(mcp),
  });
}

// Off also ends the running watch, so nothing receives until autostart or start runs again.
export async function autostart(mode: "on" | "off") {
  const { folder } = configured();
  if (process.platform === "win32")
    await execAsync(
      "reg.exe",
      autostartArgs(
        mode === "on"
          ? installedCommand(installed(), "orca", "start")
          : undefined,
      ),
      quiet,
    );
  else await systemctl(mode === "on" ? "enable" : "disable", SERVICE);
  say({
    autostart: mode,
    watch: mode === "off" ? await stop(folder) : undefined,
  });
}

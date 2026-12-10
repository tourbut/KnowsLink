// Orca bot host on this PC (SAR-ORCA-HOST-001/002): one watch per agent folder, fixed install and per-user autostart.
// Nothing here prints keys or message text: only paths, IDs, pids and states.
import { execFile, spawn } from "node:child_process";
import { accessSync, constants, readFileSync, rmSync, statSync } from "node:fs";
import {
  copyFile,
  mkdir,
  open,
  readFile,
  readdir,
  rm,
  stat,
  writeFile,
} from "node:fs/promises";
import { homedir, uptime } from "node:os";
import {
  basename,
  delimiter,
  dirname,
  isAbsolute,
  join,
  resolve,
} from "node:path";
import { promisify } from "node:util";
import { root } from "./defaults.js";
import { alive } from "./session-lock.js";
import { memberTransport } from "./text.js";

export const execAsync = promisify(execFile);
// No control characters and no leading dash, so the value can only be one argv operand.
export const argValue = (v: string | undefined, max: number): v is string =>
  !!v && [...v].length <= max && !/[\p{Cc}]/u.test(v) && !v.startsWith("-");
export const flag = (argv: string[], name: string) => {
  const at = argv.indexOf(name);
  return at >= 0 ? argv[at + 1] : undefined;
};
export const say = (event: unknown) =>
  process.stdout.write(JSON.stringify(event) + "\n");
const quiet = { shell: false, windowsHide: true, timeout: 20000 };

// The image path and command line of a pid, or null when it is gone or cannot be read.
export type ProcessInfo = { exe: string; cmd: string };
const runPs = async (args: string[]) =>
  (await execAsync("ps", args, quiet)).stdout;
// Linux argv: NUL-separated in <proc>/<pid>/cmdline, so a path holding a space stays one word.
const procArgv = async (proc: string, pid: number | string) =>
  (await readFile(join(proc, String(pid), "cmdline"), "utf8"))
    .split("\0")
    .filter(Boolean);
export async function processInfo(
  pid: number,
  proc = "/proc",
  platform: string = process.platform,
  ps = runPs,
): Promise<ProcessInfo | null> {
  try {
    if (platform === "win32") {
      const { stdout } = await execAsync(
        "powershell.exe",
        [
          "-NoProfile",
          "-NonInteractive",
          "-Command",
          `Get-CimInstance Win32_Process -Filter 'ProcessId=${pid}' | Select-Object ExecutablePath,CommandLine | ConvertTo-Json -Compress`,
        ],
        quiet,
      );
      const p = JSON.parse(stdout) as {
        ExecutablePath?: string;
        CommandLine?: string;
      };
      return p.ExecutablePath && p.CommandLine
        ? { exe: p.ExecutablePath, cmd: p.CommandLine }
        : null;
    }
    if (platform === "linux") {
      const argv = await procArgv(proc, pid).catch(() => null);
      if (argv)
        return argv.length ? { exe: argv[0]!, cmd: argv.join(" ") } : null;
    }
    const cmd = (await ps(["-o", "command=", "-p", String(pid)])).trim();
    return cmd ? { exe: cmd.split(/\s+/)[0]!, cmd } : null;
  } catch {
    return null;
  }
}
// A pid is a watch only if its image is node and its command line runs `orca watch`.
export const isWatch = (p: ProcessInfo | null) =>
  !!p &&
  /^node(\.exe)?$/i.test(basename(p.exe.replace(/\\/g, "/"))) &&
  /\borca"?\s+"?watch\b/.test(p.cmd);

// The folder operand of an `orca watch` command line, as start() spawns it (quoted when it holds spaces).
export const watchFolder = (cmd: string) => {
  const m = /\borca"?\s+"?watch"?\s+(?:"([^"]+)"|(\S+))/.exec(cmd);
  return m?.[1] ?? m?.[2];
};
const folderKey = (f: string) => resolve(f).toLowerCase();
// True only when the command line surely names another folder; a relative or unreadable one is judged as before.
const watchesOther = (cmd: string, folder: string) => {
  const named = watchFolder(cmd);
  if (!named || !isAbsolute(named) || folderKey(named) === folderKey(folder))
    return false;
  // /proc and ps argv are joined unquoted, so a folder holding a space reads cut above: look for it whole.
  const line = `${cmd} `.toLowerCase().replace(/[\\/]+(?= )/g, "");
  return !line.includes(` watch ${folderKey(folder)} `);
};
// Folders of the running watches on this PC; none when they cannot be listed.
export async function watchFolders(
  proc = "/proc",
  platform: string = process.platform,
  ps = runPs,
): Promise<string[]> {
  if (platform === "linux") {
    const entries = await readdir(proc).catch(() => null);
    if (entries) {
      const out: string[] = [];
      for (const pid of entries.filter((e) => /^\d+$/.test(e))) {
        // Gone or not readable: skip that pid.
        const argv = await procArgv(proc, pid).catch((): string[] => []);
        const at = argv.findIndex(
          (a, i) => a === "orca" && argv[i + 1] === "watch",
        );
        const folder = at < 0 ? undefined : argv[at + 2];
        if (folder && isWatch({ exe: argv[0]!, cmd: argv.join(" ") }))
          out.push(folder);
      }
      return out;
    }
    // No /proc: ps joins argv with spaces, so a folder path holding a space is cut there.
    try {
      return (await ps(["-eo", "args="]))
        .split("\n")
        .filter((c) => isWatch({ exe: c.trim().split(/\s+/)[0] ?? "", cmd: c }))
        .map(watchFolder)
        .filter((f): f is string => !!f);
    } catch {
      return [];
    }
  }
  if (platform !== "win32") return [];
  try {
    const { stdout } = await execAsync(
      "powershell.exe",
      [
        "-NoProfile",
        "-NonInteractive",
        "-Command",
        "ConvertTo-Json -Compress -InputObject @(Get-CimInstance Win32_Process | Where-Object { $_.Name -eq 'node.exe' -and $_.CommandLine -like '*watch*' } | ForEach-Object { $_.CommandLine })",
      ],
      quiet,
    );
    return (JSON.parse(stdout) as string[])
      .map(watchFolder)
      .filter((f): f is string => !!f);
  } catch {
    return [];
  }
}
// Watches of the same agent in another folder (an older install's folder): two would both pull and ring.
// Another agent's watch never matches: its agent.json names a different agent.
export async function sameAgentWatches(
  folder: string,
  agent: string,
  list: () => Promise<string[]> = watchFolders,
) {
  const out = new Set<string>();
  for (const f of await list()) {
    if (folderKey(f) === folderKey(folder) || out.has(f)) continue;
    const id = await readFile(join(f, "agent.json"), "utf8").then(
      (t) => (JSON.parse(t) as { agent?: unknown }).agent,
      () => undefined,
    );
    if (id === agent) out.add(f);
  }
  return [...out];
}

// One watch per agent folder (SAR-ORCA-HOST-001): the watch is the folder's only automatic receiver.
// A lock from before this boot, of a dead pid, or of a pid now running something else (also another folder's
// watch) is stale: never kill it.
type WatchLock = { pid: number; since: string };
export const watchLock = (folder: string) => join(folder, "orca-watch.lock");
export async function liveWatch(
  folder: string,
  probe: (pid: number) => Promise<ProcessInfo | null> = processInfo,
): Promise<WatchLock | null> {
  try {
    const l = JSON.parse(
      await readFile(watchLock(folder), "utf8"),
    ) as WatchLock;
    const boot = Date.now() - uptime() * 1000;
    if (
      !Number.isInteger(l.pid) ||
      !(Date.parse(l.since) > boot) ||
      !alive(l.pid)
    )
      return null;
    if (l.pid === process.pid) return l;
    const p = await probe(l.pid);
    return isWatch(p) && !watchesOther(p!.cmd, folder) ? l : null;
  } catch {
    return null;
  }
}
// Resolves the live holder that blocks this watch, or null once this process holds the lock.
// The lock goes with this process on a normal exit or Ctrl+C; a killed watch leaves it, and stop removes it.
export async function claimWatch(
  folder: string,
  probe?: (pid: number) => Promise<ProcessInfo | null>,
): Promise<WatchLock | null> {
  const mine = JSON.stringify({
    pid: process.pid,
    since: new Date().toISOString(),
  });
  for (let i = 0; i < 2; i++) {
    try {
      await writeFile(watchLock(folder), mine, { flag: "wx", mode: 0o600 });
      process.once("exit", () => releaseWatch(folder));
      for (const sig of ["SIGINT", "SIGTERM"] as const)
        process.once(sig, () => process.exit(130));
      return null;
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code !== "EEXIST") throw e;
    }
    const held = await liveWatch(folder, probe);
    if (held) return held;
    await rm(watchLock(folder), { force: true });
  }
  throw new Error("orca watch already running");
}
// Removes the lock only while this process holds it; sync, so it also runs inside an exit handler.
export function releaseWatch(folder: string) {
  try {
    const l = JSON.parse(readFileSync(watchLock(folder), "utf8")) as WatchLock;
    if (l.pid === process.pid) rmSync(watchLock(folder), { force: true });
  } catch {
    // No lock, or not ours: nothing to release.
  }
}

// Orca's own data root: %LOCALAPPDATA%\KnowsLink on Windows, ${XDG_DATA_HOME:-~/.local/share}/knowslink on Linux
// (SAR-ORCA-LINUX-BUNDLE-001). Only Orca uses the Linux root, so other hosts' default folders stay as they were.
export const orcaRoot = (env: NodeJS.ProcessEnv = process.env) =>
  root ??
  (process.platform === "linux"
    ? join(env.XDG_DATA_HOME || join(homedir(), ".local", "share"), "knowslink")
    : undefined);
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
// Orca 1.4.301 splits the command at unquoted spaces; ' and " both quote and a backslash is literal on win32.
const quote = (p: string) => (/[\s'&$]/.test(p) ? `"${p}"` : p);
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
      { detached: true, windowsHide: true, stdio: ["ignore", log.fd, log.fd] },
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

export async function install(folder: string, argv: string[], bin: string) {
  if (process.platform !== "win32" && process.platform !== "linux")
    throw new Error("orca install is Windows or Linux only");
  const bot = flag(argv, "--bot");
  if (!argValue(bot, 80)) throw new Error("invalid orca bot or handle");
  // Checked before anything stops or changes: a service without the Orca CLI would only log doorbell failures.
  const orca = process.platform === "linux" ? findExec(bin) : null;
  if (process.platform === "linux" && !orca) throw new Error("orca_not_found");
  // A connected folder only: memberTransport checks the private files; the relay URL comes from the folder itself.
  const t = await memberTransport(folder);
  const { relay } = JSON.parse(
    await readFile(join(folder, "agent.json"), "utf8"),
  ) as { relay: string };
  const base = orcaRoot();
  const dir = flag(argv, "--dir") ?? (base && join(base, "orca"));
  if (!dir) throw new Error("usage");
  const plugin = join(dir, "dist", "plugin.js");
  const node = join(dir, NODE_BIN);
  const copyNode = await nodeNeedsCopy(process.execPath, node);
  let stopped = false;
  for (const f of new Set([folder, process.env.KNOWSLINK_AGENT_FOLDER]))
    if (f && (await stop(f)) === "stopped") stopped = true;
  // An older folder's watch of this agent stops too; one it cannot stop (no live lock) is named for the owner.
  const old = { stopped: [] as string[], running: [] as string[] };
  for (const f of await sameAgentWatches(folder, t.agentId))
    old[(await stop(f)) === "stopped" ? "stopped" : "running"].push(f);
  await mkdir(join(dir, "dist"), { recursive: true });
  const copies: [string, string][] = [];
  if (copyNode) copies.push([process.execPath, node]);
  if (resolve(process.argv[1]!) !== resolve(plugin))
    copies.push([process.argv[1]!, plugin]);
  await replaceFiles(copies, async () => {
    if (stopped) await execAsync(node, [plugin, "orca", "start"], quiet);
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
  const mcp = installedCommand(dir);
  say({
    installed: dir,
    agent: t.agentId,
    ...auto,
    watch,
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

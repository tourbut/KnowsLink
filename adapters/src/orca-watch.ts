// Orca watch detection and the per-folder watch lock, split from orca-host.ts (RSI-70).
// Nothing here prints keys or message text: only paths, IDs, pids and states.
import { execFile } from "node:child_process";
import { readFileSync, rmSync } from "node:fs";
import { readFile, readdir, rm, writeFile } from "node:fs/promises";
import { uptime } from "node:os";
import { basename, isAbsolute, join, resolve } from "node:path";
import { promisify } from "node:util";
import { alive } from "./session-lock.js";

export const execAsync = promisify(execFile);
export const quiet = { shell: false, windowsHide: true, timeout: 20000 };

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

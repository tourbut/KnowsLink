// Private connection storage checks POSIX ownership/modes or Windows ACLs, and rejects links on either platform.
import { execFile } from "node:child_process";
import {
  chmod,
  lstat,
  mkdir,
  open,
  readdir,
  rename,
  rm,
  stat,
} from "node:fs/promises";
import { promisify } from "node:util";

export const exists = (path: string) =>
  stat(path).then(
    () => true,
    () => false,
  );

// The folder cannot be made or proven private; the connection reports reason private_folder (D02 R-02).
export class PrivateFolderError extends Error {
  constructor(readonly path: string) {
    super("private folder required");
  }
}
const execute = promisify(execFile);
// One PowerShell process checks every path in order (RSI-78); on failure it prints the index of the path that failed.
async function windowsACL(paths: string[], create: boolean): Promise<void> {
  await execute(
    "powershell.exe",
    [
      "-NoProfile",
      "-NonInteractive",
      "-Command",
      `$ErrorActionPreference = 'Stop'
      $sid = [System.Security.Principal.WindowsIdentity]::GetCurrent().User
      $paths = $env:KNOWSLINK_PRIVATE_PATHS.Split([char]10)
      for ($i = 0; $i -lt $paths.Count; $i++) {
      $path = $paths[$i]
      try {
      ${
        create
          ? `$acl = New-Object System.Security.AccessControl.DirectorySecurity
      # Writing even the same owner needs WRITE_OWNER, which non-system drives (D:) do not grant; write it only to change it.
      if ([System.IO.Directory]::GetAccessControl($path).GetOwner([System.Security.Principal.SecurityIdentifier]).Value -ne $sid.Value) { $acl.SetOwner($sid) }
      $acl.SetAccessRuleProtection($true, $false)
      $rule = New-Object System.Security.AccessControl.FileSystemAccessRule($sid, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow')
      $acl.AddAccessRule($rule)
      [System.IO.Directory]::SetAccessControl($path, $acl)`
          : ""
      }
      $acl = if (([System.IO.File]::GetAttributes($path) -band [System.IO.FileAttributes]::Directory) -ne 0) { [System.IO.Directory]::GetAccessControl($path) } else { [System.IO.File]::GetAccessControl($path) }
      if ($acl.GetOwner([System.Security.Principal.SecurityIdentifier]).Value -ne $sid.Value) { throw 'private owner required' }
      foreach ($rule in $acl.GetAccessRules($true, $true, [System.Security.Principal.SecurityIdentifier])) {
        if ($rule.AccessControlType -eq 'Allow' -and $rule.IdentityReference.Value -notin @($sid.Value, 'S-1-5-18', 'S-1-5-32-544')) { throw 'private ACL required' }
      }
      } catch { [Console]::Out.Write($i); exit 1 }
      }`,
    ],
    {
      env: { ...process.env, KNOWSLINK_PRIVATE_PATHS: paths.join("\n") },
      timeout: 10000,
      windowsHide: true, // The Orca watch has no console: each check would flash one.
    },
  ).catch((e: { stdout?: unknown }) => {
    const failed = paths[Number(e.stdout)] ?? paths[0];
    throw new PrivateFolderError(failed!);
  });
}

// Paths that passed the Windows ACL check in this process, keyed by file identity, size and times. An ACL or owner change, also one inherited from the parent, moves ctime, so a changed path is checked again (RSI-78).
const passedACL = new Map<string, string>();

// Checks [path, directory] pairs in order and fails as checking them one by one would: on the first failing path, with the same error.
export async function privatePaths(
  entries: [path: string, directory: boolean][],
): Promise<void> {
  const pending: [path: string, key: string][] = [];
  let failure: unknown;
  try {
    for (const [path, directory] of entries) {
      const st = await lstat(path, { bigint: true });
      if (
        st.isSymbolicLink() ||
        (directory ? !st.isDirectory() : !st.isFile() || st.size > 8192n)
      )
        throw new PrivateFolderError(path);
      if (process.platform === "win32") {
        // Read before the check: a change made during or after it gets a later ctime and misses this key.
        const key = [
          directory,
          st.dev,
          st.ino,
          st.size,
          st.mtimeNs,
          st.ctimeNs,
          st.birthtimeNs,
        ].join(":");
        if (passedACL.get(path) !== key) pending.push([path, key]);
      } else if (
        (Number(st.mode) & 0o077) !== 0 ||
        Number(st.uid) !== process.getuid?.()
      )
        throw new PrivateFolderError(path);
    }
  } catch (e) {
    failure = e;
  }
  if (pending.length > 0) {
    await windowsACL(
      pending.map(([path]) => path),
      false,
    );
    if (passedACL.size > 256) passedACL.clear();
    for (const [path, key] of pending) passedACL.set(path, key);
  }
  if (failure) throw failure;
}

export async function privatePath(
  path: string,
  directory = false,
): Promise<void> {
  await privatePaths([[path, directory]]);
}

export async function privateDirectory(path: string): Promise<void> {
  try {
    await mkdir(path, { mode: 0o700 });
  } catch (e) {
    // An empty existing folder is used once it is made private (R-01); a folder with any content fails, so a working key is never overwritten.
    if (
      (e as NodeJS.ErrnoException).code !== "EEXIST" ||
      (await lstat(path)).isSymbolicLink() ||
      (await readdir(path)).length > 0
    )
      throw e;
    if (process.platform !== "win32")
      await chmod(path, 0o700).catch(() => {
        throw new PrivateFolderError(path);
      });
  }
  if (process.platform === "win32") await windowsACL([path], true);
  await privatePath(path, true);
}

// A private folder this agent may have made and filled before: an existing one is only checked.
export async function reopenPrivateDirectory(path: string): Promise<void> {
  try {
    await privateDirectory(path);
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code !== "EEXIST") throw e;
    await privatePath(path, true);
  }
}

// Writes tmp and renames it, so path never holds part of the data; a failure leaves neither.
export async function writeWhole(
  path: string,
  tmp: string,
  data: string | Buffer,
): Promise<void> {
  const handle = await open(tmp, "wx", 0o600);
  try {
    try {
      await handle.writeFile(data);
      await handle.sync();
    } finally {
      await handle.close();
    }
    await rename(tmp, path);
  } catch (e) {
    await rm(tmp, { force: true }).catch(() => {});
    throw e;
  }
}

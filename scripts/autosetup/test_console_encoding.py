"""RSI-72: on a CP949 console the Windows installer must read a UTF-8 Korean path from the host CLI and restore the console encoding.

Runs the real installer under Windows PowerShell 5.1 and PowerShell 7 against a fake claude.cmd and answers "n" at the consent
prompt, so nothing is installed. Pass an installer path to test another copy of it.
"""
from pathlib import Path
import json
import os
import shutil
import subprocess
import sys
import tempfile

installer = Path(sys.argv[1] if len(sys.argv) > 1 else Path(__file__).with_name("knowslink-setup.ps1")).resolve()
shells = [path for path in map(shutil.which, ("powershell.exe", "pwsh")) if path]
if os.name != "nt" or not shells:
    print("SKIP: needs PowerShell on Windows")
    sys.exit()

WRAPPER = r"""
param($Installer, $Out, [switch]$NoConsole)
if ($NoConsole) {
    $kernel = Add-Type -PassThru -Name Kernel -Namespace Test -MemberDefinition '[DllImport("kernel32.dll")] public static extern bool FreeConsole();'
    [void]$kernel::FreeConsole()
} else {
    [Console]::OutputEncoding = [Text.Encoding]::GetEncoding(949)
}
$before = [Console]::OutputEncoding.CodePage
$text = & ([scriptblock]::Create([IO.File]::ReadAllText($Installer, [Text.Encoding]::UTF8))) -App claude -Lang en 6>&1 | Out-String
[IO.File]::WriteAllText($Out, "$before $([Console]::OutputEncoding.CodePage)`n$text")
"""

failed = 0
with tempfile.TemporaryDirectory(prefix="knowslink-encoding-test-") as temp:
    work = Path(temp).resolve()
    install = work / "한글 사용자" / "claude-01"
    (install / "knowslink").mkdir(parents=True)
    entry = {"id": "knowslink@knowslink-plugins", "readFromFolder": str(install / "knowslink")}
    (work / "list.json").write_text(json.dumps([entry], ensure_ascii=False), encoding="utf-8")
    (work / "wrapper.ps1").write_text(WRAPPER, encoding="ascii")
    # `type` copies the bytes unchanged, so the installer receives UTF-8 exactly as a node CLI would send it.
    (work / "claude.cmd").write_text('@if "%1"=="--version" (echo %FAKE_VERSION%) else type "%~dp0list.json"\n', encoding="ascii")
    # PATH holds only the fake CLI and System32, and the user folders point into the temp folder: no real host or install is read.
    env = {k: v for k, v in os.environ.items() if k.upper() not in ("PATH", "PSMODULEPATH")}
    env.update(PATH=f"{work};{os.environ['SystemRoot']}\\System32", LOCALAPPDATA=str(work / "local"), CLAUDE_CONFIG_DIR=str(work / "claude-home"))

    def run(shell, version, *extra):
        out = work / "out.txt"
        out.unlink(missing_ok=True)
        done = subprocess.run([shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", str(work / "wrapper.ps1"), str(installer), str(out), *extra],
                              input=b"n\n", capture_output=True, env={**env, "FAKE_VERSION": version}, creationflags=subprocess.CREATE_NO_WINDOW, timeout=120)
        if not out.exists():
            return "", done.stderr.decode(errors="replace")
        pages, _, text = out.read_text(encoding="utf-8").partition("\n")
        return pages, text

    for shell in shells:
        name = Path(shell).stem
        cases = [
            ("UTF-8 Korean path is read, encoding restored", "2.1.302", (), "949 949", (f"Install folder: {install}\n", "continue the previous run")),
            ("encoding restored after a stopped setup", "broken", (), "949 949", ("[F-01]",)),
        ]
        # Only Windows PowerShell refuses the setting without a console; PowerShell 7 after FreeConsole cannot start any CLI at all.
        if name == "powershell":
            cases.append(("run without a console", "2.1.302", ("-NoConsole",), None, ("Nothing was changed",)))
        for case, version, extra, want_pages, wanted in cases:
            pages, text = run(shell, version, *extra)
            text = text.replace("\r\n", "\n")
            ok = (want_pages is None or pages == want_pages) and all(w in text for w in wanted) and "[F-10]" not in text
            failed += not ok
            print(f"{'PASS' if ok else 'FAIL'} {name} {case}" + ("" if ok else f" : code pages [{pages}]\n{text}"))

if failed:
    sys.exit(f"{failed} case(s) failed")
print("OK")

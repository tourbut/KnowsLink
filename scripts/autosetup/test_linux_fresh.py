"""RSI-73: after an unconfirmed connection the Linux installer must offer --fresh and pass it to `orca setup-connect`.

Runs the real installer with fake node, curl, sha256sum, tar, uname and id, so nothing is downloaded or installed.
Pass an installer path to test another copy of it.
"""
from pathlib import Path
import os
import shutil
import subprocess
import sys
import tempfile

installer = Path(sys.argv[1] if len(sys.argv) > 1 else Path(__file__).with_name("knowslink-setup.sh")).resolve()
# On Windows take Git's bash, never the System32 WSL launcher; git.exe sits in cmd\, bin\ or mingw64\bin\.
git = shutil.which("git")
if os.name == "nt":
    bash = next((str(p / "bin" / "bash.exe") for p in Path(git or "git").parents if (p / "bin" / "bash.exe").exists()), None)
else:
    bash = shutil.which("bash")
if not bash:
    print("SKIP: no bash")
    sys.exit()

FAKES = {
    # setup-connect records its argv and exits with $FAKE_EXIT; the install step answers like the real one.
    "node": r'''case "$*" in
  --version) echo v22.22.2 ;;
  *setup-connect*) printf '%s\n' "$@" > "$ARGV_FILE"; echo '{"state":"unconfirmed"}'; exit "$FAKE_EXIT" ;;
  *"orca install"*) echo '{"toolsAdd":"orca bot tools add fake","systemd":"enabled"}' ;;
  -e*) cat >/dev/null; printf 'orca bot tools add fake\nenabled\n' ;;
esac''',
    "uname": "echo Linux",
    "id": 'case "$1" in -u) echo 1000 ;; *) echo tester ;; esac',
    "curl": 'while [ $# -gt 0 ]; do [ "$1" != "-o" ] || : > "$2"; shift; done',
    "sha256sum": 'echo "__SHA_ORCA__  $1"',
    "tar": ":",
    "loginctl": "echo yes",
}
RETRY = "Google 연결을 마치지 못했습니다. 같은 명령을 다시 실행하세요"

failed = 0
with tempfile.TemporaryDirectory(prefix="knowslink-fresh-test-") as temp:
    work = Path(temp)
    (work / "bin").mkdir()
    (work / "tmp").mkdir()
    for name, body in FAKES.items():
        (work / "bin" / name).write_bytes(f"#!/usr/bin/env bash\n{body}\n".encode())
        (work / "bin" / name).chmod(0o755)
    (work / "setup.sh").write_bytes(installer.read_bytes().replace(b"\r\n", b"\n"))

    cases = [
        ("exit 3 offers --fresh", 3, (), lambda rc, argv, out: rc == 1 and "--fresh를 붙여 다시 실행하세요" in out and RETRY not in out),
        ("exit 2 keeps the old text", 2, (), lambda rc, argv, out: rc == 1 and RETRY in out and "--fresh" not in out),
        ("--fresh reaches setup-connect", 0, ("--fresh",), lambda rc, argv, out: rc == 0 and argv[-3:] == ["--lang", "ko", "--fresh"]),
        ("no --fresh by default", 0, (), lambda rc, argv, out: rc == 0 and argv[-2:] == ["--lang", "ko"]),
        ("usage lists --fresh", 0, ("--nope",), lambda rc, argv, out: rc == 1 and "[--fresh]" in out and not argv),
    ]
    for number, (case, code, extra, check) in enumerate(cases):
        argv_file = work / f"argv-{number}.txt"
        # PATH is set inside bash: Git Bash puts its own folders ahead of any PATH it inherits.
        done = subprocess.run([bash, "-c", 'PATH="$PWD/bin:$PATH" exec bash setup.sh "$@"', "bash", "--bot", "bot", "--folder", "agent", *extra],
                              cwd=work, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=120,
                              env={**os.environ, "ARGV_FILE": argv_file.name, "FAKE_EXIT": str(code), "TMPDIR": "tmp", "XDG_DATA_HOME": "data"})
        argv = argv_file.read_text().split() if argv_file.exists() else []
        out = done.stdout + done.stderr
        ok = check(done.returncode, argv, out)
        failed += not ok
        print(f"{'PASS' if ok else 'FAIL'} {case}" + ("" if ok else f" : exit {done.returncode}, argv {argv}\n{out}"))

if failed:
    sys.exit(f"{failed} case(s) failed")
print("OK")

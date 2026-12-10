"""Run the Claude mod tests from a throwaway copy of adapters/hooks; skip without the claude CLI."""

import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

claude = shutil.which("claude")
if not claude:
    print("skip test-claude-mod: claude CLI not on PATH")
    sys.exit(0)
# adapters/ as the target would also load the node tests in src as mod tests, so copy hooks alone.
with tempfile.TemporaryDirectory() as tmp:
    shutil.copytree(Path(__file__).resolve().parent.parent / "adapters/hooks", Path(tmp, "hooks"))
    # claude writes .claude.json into its config dir; a throwaway one leaves the owner's untouched.
    environment = {**os.environ, "CLAUDE_CONFIG_DIR": str(Path(tmp, "config"))}
    code = subprocess.run([claude, "plugin", "test", tmp], env=environment).returncode
sys.exit(code)

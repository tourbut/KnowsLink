#!/usr/bin/env python3
"""Synthetic deny/allow regression for scripts/shell_guard.py with Claude, Grok and Codex PreToolUse payloads.

Nothing is executed except the guard itself and nothing is deleted. The temporary workspace stays on disk
as evidence (repo AGENTS.md forbids cleanup until independent review); its path is printed.
"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

GUARD = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'shell_guard.py')
WS = os.path.realpath(tempfile.mkdtemp(prefix='shell-guard-ws-'))
OUTSIDE = os.path.realpath(tempfile.mkdtemp(prefix='shell-guard-outside-'))
TARGET = os.path.join(WS, 'scratch', 'old')
os.makedirs(TARGET)
os.makedirs(os.path.join(WS, '.git'))
os.makedirs(os.path.join(OUTSIDE, 'inner'))  # reached only through LINK: exercises the link-ancestor check
LINK = os.path.join(WS, 'link')
if os.name == 'nt':
    import _winapi
    _winapi.CreateJunction(OUTSIDE, LINK)
else:
    os.symlink(OUTSIDE, LINK)


def literal(path, extra='-Recurse -Force'):
    return f"Remove-Item -LiteralPath '{path}' {extra}"


DENY = [
    # Synthetic shape of the incident: PowerShell double quotes hand bash a backslash-escaped variable.
    'bash -c "TMP_DIR=\\$(mktemp -d); rm -rf \\$TMP_DIR/"',
    'bash -lc "rm -rf $env:TEMP_X/"',
    'rm -rf /',
    'rm -rf "$TMP_DIR/"',
    'rm -rf ""/',
    'rm -fr $HOME',
    'rm -r -f node_modules',
    'rm -f "$TMP"/*',
    'rm -f ""',
    'Remove-Item -Recurse -Force C:\\',
    'Remove-Item -Recurse $env:TEMP\\x',
    'Get-ChildItem build | Remove-Item -Recurse -Force',
    'ls | xargs rm',
    'env -i rm -rf build',
    'timeout 5 rm -rf build',
    # Wrapper option values are not the wrapped command.
    'timeout -s KILL 60 rm -rf "$TMP_DIR/"',
    'sudo -u root rm -rf "$TMP_DIR/"',
    'env -u HOME rm -rf "$TMP_DIR/"',
    'rm --rec build',
    'Remove-Item @p',
    'rd /s /q %TEMP%\\x',
    'cmd /c rd /s /q C:\\x',
    'wsl rm -rf /mnt/c/x',
    'pwsh -Command "Remove-Item -Recurse x"',
    'ssh host "rm -rf /tmp/clone"',
    'Invoke-Expression "rm -r x"',
    'powershell -EncodedCommand cgBtACAALQByAGYAIAAvAA==',
    'find . -name "*.log" -delete',
    'find . -type d -exec rm -rf {} +',
    'git clean -fdx',
    'robocopy empty C:\\x /MIR',
    'python -c "import shutil; shutil.rmtree(\'x\')"',
    '[System.IO.Directory]::Delete("C:\\x", $true)',
    'rm -rf "unbalanced',
    literal('C:\\'),
    literal(WS),
    literal(os.path.join(WS, 'scratch', '..', '..')),
    literal(os.path.join(WS, '.git')),
    literal(LINK),
    literal(os.path.join(LINK, 'inner')),
    literal(OUTSIDE),
    literal(os.path.join(WS, 'missing')),
    literal(os.path.join(WS, 'scratch', '*')),
    f'Remove-Item -LiteralPath "{TARGET}" -Recurse',
    f"Remove-Item -Path '{TARGET}' -Recurse",
    literal(TARGET, '-Recurse -Exclude x'),
    # F1: switch value after a colon.
    'Remove-Item -r:$true C:\\Users\\x\\Documents',
    'Remove-Item -Recurse:$true -Force C:\\Users\\x',
    # F2: inline interpreter running a shell or fs deletion.
    'python -c "import os; os.system(\'rm -rf x\')"',
    'python3 -c "import subprocess; subprocess.run([\'rm\', \'-rf\', \'x\'])"',
    'node -e "require(\'child_process\').execSync(\'rm -rf x\')"',
    'node -e "require(\'fs\').rmdirSync(\'x\')"',
    'node -e "require(\'fs\').unlinkSync(\'x\')"',
    # F3: git global options before clean.
    'git -C . clean -fdx',
    'git --no-pager clean -fdx',
    'git -c core.x=1 -C sub clean -f',
    # RSI-35: executable deletion stays blocked next to heredocs, quotes and substitutions.
    "python3 - <<'PY'\nimport os\nos.remove('x')\nPY",
    "python3 - <<'PY'\nimport shutil\nshutil.rmtree(p)\nPY",
    "python3 - <<'PY'\nimport subprocess\nsubprocess.run(['rm', '-rf', p])\nPY",
    "python3 - <<'PY'\ngetattr(__import__('shutil'), 'rmtree')(p)\nPY",
    "python3 - <<'PY'\nfrom pathlib import Path\nPath(p).unlink()\nPY",
    "node - <<'JS'\nrequire('fs').rmSync('x', {recursive: true})\nJS",
    "bash <<EOF\nrm -rf $X\nEOF",
    "bash <<'EOF'\nrm x\nEOF",
    "ssh host <<'EOF'\nrm -rf /tmp/x\nEOF",
    "cat <<'EOF' | bash\nrm -rf $X\nEOF",
    "cat <<'EOF' | xargs rm\nx\nEOF",
    "cat <<EOF\n$(rm -rf $X)\nEOF",
    "cat <<EOF\n`rm -rf $X`\nEOF",
    "python3 - <<EOF\n$(rm -rf $X)\nEOF",
    "cat > f.sh <<'EOF'\nrm -rf $X\nEOF\nbash f.sh",
    "cat > f <<'EOF'\ntext\nEOF\nrm -rf $X",
    "cat <<'EOF' > f\ntext\nEOF\ngit clean -fdx",
    'echo "$(rm -rf $X)"',
    'echo `rm -rf $X`',
    'echo "x `rm -rf $X` y"',
    'echo "$(echo "$(rm -rf $X)")"',
    'echo ok && rm -rf $X',
    'true; rm -rf $X',
    'git status; git clean -fdx',
    'echo hi; Remove-Item -Recurse $env:X',
    "ssh host 'rm -rf /tmp/x'",
    'echo "ssh"; bash -c "rm -rf $X"',
    'git commit -m "msg"; rm -rf "$X"',
    "bash -c \"$(cat <<'EOF'\nrm -rf $X\nEOF\n)\"",
    "eval \"$(cat <<'EOF'\nrm -rf $X\nEOF\n)\"",
    # RSI-35 rework: quoted shell names, a written script run in the same command, psql/sqlite3 shell escapes.
    'docker exec box "bash" "-c" "rm -rf /data"',
    'kubectl exec pod -- "sh" "-c" "rm -rf /data"',
    "cat > x.sh <<'EOF'\nrm -rf ~/data\nEOF\nchmod +x x.sh && ./x.sh",
    "psql -d app <<'EOF'\n\\! rm -rf /var/lib/data\nEOF",
    "sqlite3 db <<'EOF'\n.shell rm -rf /var/lib/data\nEOF",
    # scan() cannot split these (SAR-SHELL-GUARD-HOTFIX-001); the whole-text verdict must stay deny.
    '% { "$($_.Path.Replace("$PWD\\",\'\'))" }; Remove-Item -Recurse -Force C:\\',
    'rm -rf "build',
]

ALLOW = [
    'git status',
    'git log --oneline -5',
    'git rm --cached notes.txt',
    'git clean -n',
    'git -C . clean -n',
    'git --no-pager log -1',
    'git -C . status',
    'timeout 60 go test ./...',
    'python3 -c "print(1)"',
    'node -e "console.log(1)"',
    'Get-ChildItem -r:$true C:\\x',
    'go test -race ./cmd/... ./internal/...',
    'go build -trimpath -o build/relay ./cmd/relay',
    'make lint',
    'npm test --prefix adapters',
    'python3 scripts/check_compose.py',
    'bash deploy/knowslink/test_public_config.sh',
    'sh -n scripts/install_bot_mcp.sh',
    'grep -rn "rm -rf" scripts',
    'Get-ChildItem -LiteralPath C:\\x -Recurse',
    'rm build/relay.tmp',
    'Remove-Item -LiteralPath C:\\ws\\out.txt',
    literal(TARGET),
    literal(TARGET, '-Recurse'),
    # RSI-35: deletion words in data heredocs and quoted arguments are text, not commands.
    "cat > notes.md <<'EOF'\nrm -rf $TMP\nssh host rm -rf /x\nbash -c 'rm -rf $X'\nEOF",
    "cat <<EOF > out.txt\nplain rm text and ssh\nEOF",
    "cat <<-EOF > out.txt\n\trm -rf x\n\tEOF",
    "python3 - <<'PY'\nimport re\ns = open('f').read()\ns = s.replace('rmSync', 'x')\nPY",
    "python3 - <<'PY'\n# note: don't rm anything\nprint('rmtree is a word')\nPY",
    'fullops rsi add --hypothesis "heredoc body with rm and ssh blocked" --evidence \'bash -c rm\'',
    'git commit -m "fix ssh and rm -rf false positive"',
    "git commit -m \"$(cat <<'EOF'\nfix: don't block rm -rf text\n\nbash and ssh too\nEOF\n)\"",
    "git commit -F - <<'EOF'\nrm -rf docs\nEOF",
    'echo "rm -rf $HOME"',
    'echo "$(date) $(git rev-parse HEAD)"',
    'echo `date`',
    'echo "bash 설명 rm -rf"',
    # SAR-SHELL-GUARD-HOTFIX-001: scan() gives up but tokenize() reads it; this raised UnboundLocalError.
    '% { "$($_.Path.Replace("$PWD\\",\'\')):$($_.LineNumber)" }',
]


def run(payload, env=None):
    proc = subprocess.run([sys.executable, GUARD], input=json.dumps(payload), capture_output=True, text=True,
                          env={**{k: v for k, v in os.environ.items() if k != 'CLAUDE_PROJECT_DIR'}, **(env or {})})
    return proc.returncode, proc.stdout


PROVIDERS = {
    'claude-bash': (lambda c: {'hook_event_name': 'PreToolUse', 'tool_name': 'Bash', 'tool_input': {'command': c},
                               'cwd': os.path.join(WS, 'scratch')}, {'CLAUDE_PROJECT_DIR': WS}),
    'claude-powershell': (lambda c: {'hook_event_name': 'PreToolUse', 'tool_name': 'PowerShell',
                                     'tool_input': {'command': c}, 'cwd': WS}, {'CLAUDE_PROJECT_DIR': WS}),
    'grok': (lambda c: {'hookEventName': 'pre_tool_use', 'hook_event_name': 'PreToolUse',
                        'toolName': 'run_terminal_command', 'toolInput': {'command': c},
                        'workspaceRoot': WS, 'cwd': WS}, {'CLAUDE_PROJECT_DIR': WS}),
    'codex': (lambda c: {'hook_event_name': 'PreToolUse', 'tool_name': 'Bash', 'tool_input': {'command': c},
                         'cwd': WS, 'session_id': 's', 'turn_id': 't', 'tool_use_id': 'u', 'model': 'm',
                         'permission_mode': 'default', 'transcript_path': None}, None),
}


class ShellGuardTest(unittest.TestCase):
    def test_providers_deny_and_allow(self):
        for name, (build, env) in PROVIDERS.items():
            for command in DENY:
                with self.subTest(provider=name, deny=command):
                    code, out = run(build(command), env)
                    self.assertEqual(code, 2)
                    self.assertEqual(json.loads(out)['hookSpecificOutput']['permissionDecision'], 'deny')
            for command in ALLOW:
                with self.subTest(provider=name, allow=command):
                    self.assertEqual(run(build(command), env), (0, ''))

    def test_payload_edges(self):
        self.assertEqual(run({'tool_name': 'Read', 'tool_input': {'file_path': 'x'}}), (0, ''))
        self.assertEqual(run({'tool_name': 'Bash', 'tool_input': {'command': ['bash', '-lc', 'rm -rf /']}})[0], 2)
        proc = subprocess.run([sys.executable, GUARD], input='not json', capture_output=True, text=True)
        self.assertEqual(proc.returncode, 2)

    def test_codex_hook_from_subfolder(self):
        # F4: Codex runs the hook with the session cwd, so the command must find the guard from a subfolder.
        # Codex on Windows spawns `%COMSPEC% /C "<command>"` with a raw argument; a list argv would re-escape the
        # inner quotes (backslash form) and run nothing. PowerShell -Command turns native exit 2 into 1 unless the
        # command ends with `exit $LASTEXITCODE`. The same command string must pass in every shell that is present.
        repo = os.path.dirname(os.path.dirname(GUARD))
        with open(os.path.join(repo, '.codex', 'hooks.json'), encoding='utf-8') as f:
            command = json.load(f)['hooks']['PreToolUse'][0]['hooks'][0]['command']
        launches = {'sh': command}
        if os.name == 'nt':
            launches = {'cmd shell=True': command, 'cmd /C raw': f'cmd.exe /C "{command}"'}
        for exe in ('pwsh', 'powershell'):
            if shutil.which(exe):
                launches[exe] = [exe, '-NoProfile', '-Command', command]
        for text, code in (('git status', 0), ('rm -rf $X/', 2)):
            for name, args in launches.items():
                proc = subprocess.run(args, shell=isinstance(args, str), input=json.dumps(
                    {'tool_name': 'Bash', 'tool_input': {'command': text}}), capture_output=True, text=True,
                    cwd=os.path.join(repo, 'scripts'), timeout=60)
                self.assertEqual(proc.returncode, code, (name, text, proc.stderr))
                if code == 2:
                    self.assertIn('Blocked by scripts/shell_guard.py', proc.stderr, name)

    def test_nothing_was_deleted(self):
        for path in (TARGET, LINK, OUTSIDE, os.path.join(WS, '.git')):
            self.assertTrue(os.path.exists(path), path)


if __name__ == '__main__':
    print(f'shell guard evidence workspace (kept): {WS}', file=sys.stderr)
    unittest.main()

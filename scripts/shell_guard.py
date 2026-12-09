#!/usr/bin/env python3
"""PreToolUse shell guard: block cross-shell and unverified recursive deletion before it runs.

Claude Code and Grok load it from .claude/settings.json, Codex from .codex/hooks.json. Each sends the
shell command as tool_input.command (Grok: toolInput.command). A blocked call prints a PreToolUse deny
and exits 2; an allowed call prints nothing and exits 0.

The only allowed recursive deletion is one standalone PowerShell command:
    Remove-Item -LiteralPath '<absolute path>' -Recurse [-Force]
for an existing path inside the workspace that is not the workspace, a drive root, .git, or a link.

Text that only gets stored or passed as an argument is not scanned for deletion words: heredoc bodies of
cat/tee/git/fullops-style receivers, and quoted arguments of commands that are not a shell or interpreter. A
python/node heredoc body is screened for deletion calls, and `$(...)`/backtick substitutions are checked as commands.
Anything unclear (unknown receiver, unbalanced quotes) is checked as before.

This is a pre-execution text check, not a complete security boundary: script files, aliases,
generated code and deliberate obfuscation bypass it. Claude Code and Grok let the call run when
this script cannot start (python3 unresolved, timeout); Codex blocks on exit 2 and treats any other failure as
a non-blocking error. The hook command must keep resolving python3 and this file.
"""
import json
import os
import re
import stat
import sys

DELETE_WORD = re.compile(
    r'(?<![\w.-])(?:rm|rmdir|rd|del|erase|ri|remove-item|unlink|shred|rimraf|robocopy|rmtree|rmsync|removeall)'
    r'(?![\w-])|git\s+clean|\]::delete\(|-delete(?![\w-])', re.I)
LAUNCHER = re.compile(
    r'(?<![\w.-])(?:[\w.:~-]*[/\\])?(?:bash|sh|zsh|dash|ksh|wsl|cmd|pwsh|powershell|ssh)(?:\.exe)?(?=[\s"\']|$)'
    r'|(?<![\w-])(?:invoke-expression|iex|start-process|saps|eval|invoke-command|icm)(?=[\s"\'(]|$)', re.I)
ENCODED = re.compile(r'(?<![\w-])-(?:e|ec|enc|encodedcommand)\s+[A-Za-z0-9+/=]{16,}', re.I)
INTERPRETER = re.compile(r'(?<![\w.-])(?:python3?|py|node|deno|bun|ruby|perl)(?:\.exe)?(?=[\s"\'])', re.I)
# A quoted argument that is only a shell or interpreter name (docker exec box "bash" "-c" ...); prose like "bash note" is not.
QUOTED_LAUNCHER = re.compile(r'(["\'])(?:[\w.:~-]*[/\\])?(?:bash|sh|zsh|dash|ksh|wsl|cmd|pwsh|powershell|ssh|python3?|py|node|deno|bun|ruby|perl)(?:\.exe)?\1', re.I)
PROGRAM_DELETE = re.compile(r'rmtree|rmsync|rmdirsync|unlinksync|rimraf|removeall|os\.remove|os\.unlink|\.unlink\(|rmdir\(|fs\.rm\b', re.I)
DOTNET_DELETE = re.compile(r'\]::delete\(|\.delete\(\s*\$true', re.I)
HEREDOC = re.compile(r'<<(-?)[ \t]*(["\']?)([A-Za-z_]\w*)\2')
# Commands that only store or read heredoc text. Anything else (unknown, wrapper, shell) gets the body checked as code.
DATA_VERBS = {'cat', 'tee', 'git', 'fullops', 'orca', 'gh', 'grep', 'rg', 'head', 'tail', 'sort', 'wc', 'jq', 'curl',
              'cd', 'mkdir', 'touch', 'echo', 'printf', 'ls', 'pwd', 'export', 'true'}
# String literals of the interpreter languages whose heredoc bodies are screened (python, node, deno, bun).
STRING = re.compile(r'''"""[\s\S]*?"""|\'\'\'[\s\S]*?\'\'\'|`[^`]*`|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*\'''')
SCREENED = re.compile(r'(?<![\w.-])(?:python3?|py|node|deno|bun)(?:\.exe)?(?=\s)', re.I)
EXEC_CALL = re.compile(r'subprocess|os\.(?:system|popen|exec|spawn)|popen|child_process|exec\w*\(|'
                       r'spawn(?:sync)?\(|\bsystem\b|deno\.command', re.I)
DYNAMIC = re.compile(r'getattr|__import__|importlib|\beval\b|\bexec\b|globals\(|vars\(|__dict__|compile\(', re.I)
SUBSTITUTED = '$SUBST'  # stands for a command substitution; the substitution text is checked on its own
VERBS = {'rm', 'rmdir', 'rd', 'del', 'erase', 'ri', 'remove-item', 'unlink', 'shred', 'rimraf'}
PREFIXES = {'sudo', 'doas', 'command', 'builtin', 'exec', 'nohup', 'time', 'env', 'xargs', 'nice', 'timeout',
            'stdbuf', 'ionice', 'chrt', 'unbuffer', 'strace', 'watch',
            '!', '.shell', '.system'}  # last row: bash negation, psql \! and sqlite3 .shell/.system run the rest as a command
UNVERIFIED = re.compile(r'[$%`*?\[{~@]')
SAFE_HINT = ("Safe path: one PowerShell command `Remove-Item -LiteralPath '<absolute path inside the workspace>' "
             "-Recurse -Force` after checking the path; repo AGENTS.md forbids delete/move cleanup until the "
             "guard's independent review.")


def tokenize(command):
    """Split into simple commands of (value, single_quoted) tokens; None when quotes are unbalanced."""
    commands, words, word, quoted, mode, i = [], [], None, False, None, 0

    def end_word():
        nonlocal word, quoted
        if word is not None:
            words.append((word, quoted))
        word, quoted = None, False

    while i < len(command):
        c = command[i]
        if mode == "'":
            if c == "'":
                mode = None
            else:
                word += c
        elif mode == '"':
            if c in '\\`' and i + 1 < len(command) and command[i + 1] in '"$`\\':
                word += command[i:i + 2]
                i += 1
            elif c == '"':
                mode = None
            else:
                word += c
        elif c in '\'"':
            quoted = c == "'" and word is None  # stays true only for a word that is one '...' segment
            word, mode = (word or ''), c
        elif c.isspace() and c != '\n':
            end_word()
        elif c in ';|&\n(){}':
            end_word()
            if words:
                commands.append(words)
            words = []
        else:
            word = (word or '') + c
            quoted = False
        i += 1
    if mode:
        return None
    end_word()
    if words:
        commands.append(words)
    return commands


def verb_of(words):
    """Skip env assignments, wrapper commands and their options/numbers; return (verb, index of the verb word)."""
    first, wrapped = None, False
    for i, (value, _) in enumerate(words):
        name = os.path.basename(value.replace('\\', '/')).lower().removesuffix('.exe')
        if re.fullmatch(r'\w+=.*', value) or name in PREFIXES or (i and (value.startswith('-') or re.fullmatch(r'[\d.]+[smhd]?', value))):
            wrapped = wrapped or name in PREFIXES
            continue
        first = first or (name, i)
        # A wrapper option's value (sudo -u root, timeout -s KILL, env -u HOME) is not the wrapped command.
        if not wrapped or name in VERBS | {'find', 'git', 'robocopy'}:
            return name, i
    return first or ('', len(words))


def recursive(verb, args):
    for value, _ in args:
        arg = value.lower().split(':')[0]  # PowerShell switch value: -r:$true
        if arg in ('-r', '/s') or arg.startswith(('-rec', '--r')):
            return True
        if verb != 'unlink' and re.fullmatch(r'-[a-z]{1,4}', arg) and 'r' in arg:
            return True
    return False


def targets(args):
    out, skip = [], False
    for value, _ in args:
        if skip:
            out.append(value)
            skip = False
        elif value.lower() in ('-path', '-literalpath', '-lp', '-pspath'):
            skip = True
        elif not value.startswith('-') and not re.fullmatch(r'/[A-Za-z]', value):
            out.append(value)
    return out


def git_subcommand(args):
    """First git argument that is not a global option or an option's value."""
    skip = False
    for value, _ in args:
        if skip:
            skip = False
        elif value in ('-C', '-c', '--git-dir', '--work-tree', '--namespace', '--exec-path'):
            skip = True
        elif not value.startswith('-'):
            return value
    return None


def same(a, b):
    return os.path.normcase(os.path.normpath(a)) == os.path.normcase(os.path.normpath(b))


def sanctioned(words, root):
    """Return None when words are the allowed LiteralPath form for a verified path, else the reason."""
    values = [v.lower() for v, _ in words]
    if not values or values[0] != 'remove-item' or '-literalpath' not in values:
        return 'recursive deletion is only allowed as Remove-Item -LiteralPath with a single-quoted absolute path'
    at = values.index('-literalpath') + 1
    rest = set(values[1:at - 1] + values[at + 1:])
    if at >= len(words) or not words[at][1] or not rest <= {'-recurse', '-force'}:
        return 'Remove-Item must take one single-quoted -LiteralPath plus only -Recurse/-Force'
    path = words[at][0]
    parts = re.split(r'[/\\]+', path)
    if not os.path.isabs(path) or UNVERIFIED.search(path) or '..' in parts or '.' in parts[1:]:
        return 'path must be absolute, without variables, wildcards or ./.. segments'
    if os.path.dirname(os.path.normpath(path)) == os.path.normpath(path) or re.fullmatch(r'[A-Za-z]:[/\\]?', path):
        return 'drive or filesystem root'
    if '.git' in (p.lower() for p in parts):
        return '.git is never a cleanup target'
    if not root:
        return 'workspace root unknown'
    workspace = os.path.realpath(root)
    try:
        info = os.lstat(path)
    except OSError:
        return 'target does not exist'
    if stat.S_ISLNK(info.st_mode) or getattr(info, 'st_file_attributes', 0) & 0x400:
        return 'target is a symlink, junction or other reparse point'
    real = os.path.realpath(path)
    if not same(real, path):
        return 'path passes through a link; real path differs'
    if same(real, workspace) or os.path.normcase(os.path.commonpath([workspace, real])) != os.path.normcase(workspace):
        return 'path must be inside the workspace and not the workspace itself'
    return None


def substitution(text, i):
    """Return (inner text, index after it) for the $( ) or backtick substitution at i, else None."""
    if text[i] == '`':
        j = text.find('`', i + 1)
        return None if j < 0 else (text[i + 1:j], j + 1)
    scanned = scan(text, i + 2, True)
    return scanned and (text[i + 2:scanned[4]], scanned[4] + 1)


def body_substitutions(body):
    """Substitutions the shell expands inside an unquoted-delimiter heredoc; an unclosed one is returned whole."""
    out, i = [], 0
    while i < len(body):
        if body[i] == '\\':
            i += 2
        elif body[i] == '`' or body.startswith('$(', i):
            sub = substitution(body, i)
            out.append(sub[0] if sub else body[i:])
            i = sub[1] if sub else len(body)
        else:
            i += 1
    return out


def heredoc_body(text, pos, dash, delim):
    """Return (body, index after the closing delimiter line) for the heredoc whose body starts at pos."""
    lines = []
    while pos < len(text):
        end = text.find('\n', pos)
        end = len(text) if end < 0 else end
        line, pos = text[pos:end], end + 1
        if (line.lstrip('\t') if dash else line).rstrip('\r') == delim:
            break
        lines.append(line)
    return '\n'.join(lines), pos


def heredoc_kind(skeleton, raw):
    """'code' (a shell reads it), 'program' (an interpreter reads it) or 'data' (only stored or read as text)."""
    if LAUNCHER.search(skeleton):
        return 'code'
    if SCREENED.search(skeleton):
        return 'program'
    if INTERPRETER.search(skeleton):  # ruby, perl: backticks run shell commands, so read the body as code
        return 'code'
    commands = tokenize(raw)  # unknown receivers fail closed: their body is checked as code
    return 'data' if commands and all(verb_of(words)[0] in DATA_VERBS for words in commands) else 'code'


def executes_file(commands):
    """True when a command runs a file by path, sources it or makes something executable; unclear counts as yes."""
    for words in commands:
        verb, at = verb_of(words)
        if verb in ('source', '.') or (at < len(words) and re.search(r'[/\\]', words[at][0])):
            return True
        if verb == 'chmod' and any(re.fullmatch(r'[ugoa]*[+=][rwXst]*x[rwxst]*|[0-7]{3,4}', v) for v, _ in words[at + 1:]):
            return True
    return False


def scan(text, i=0, nested=False):
    """Walk the command once with the tokenizer's quote rules.

    Returns (segments, (substitution, segment index) pairs, program bodies, data bodies, end) or None when quotes or a substitution are
    unbalanced. A segment is [raw, skeleton] for one run between ; | & newline: raw keeps quoted text, skeleton drops
    it. Data and program heredoc bodies are cut out of the segments; code bodies stay as segments of their own.
    With nested, stops at the unmatched ) that closes a $( ) substitution and end is its index.
    """
    segs, subs, programs, data, pending = [['', '']], [], [], [], []
    mode, depth, line = None, 0, 0

    def put(piece, bare=True):
        segs[-1][0] += piece
        if bare:
            segs[-1][1] += piece

    while i < len(text):
        c, nxt = text[i], text[i + 1:i + 2]
        if mode == "'":
            put(c, c == "'")
            mode = None if c == "'" else mode
        elif mode == '"' and c in '\\`' and nxt and nxt in '"$`\\':
            put(text[i:i + 2], False)
            i += 1
        elif mode is None and c in '\\`' and nxt in ('\n', '\r'):  # line continuation keeps one command
            k = 3 if text[i + 1:i + 3] == '\r\n' else 2
            put(text[i:i + k])
            i += k - 1
        elif c == '`' or (c == '$' and nxt == '('):
            sub = substitution(text, i)
            if sub is None:
                return None
            subs.append((sub[0], len(segs) - 1))
            put(SUBSTITUTED, mode is None)
            i = sub[1] - 1
        elif mode == '"':
            put(c, c == '"')
            mode = None if c == '"' else mode
        elif c in '\'"':
            put(c)
            mode = c
        elif c == '<' and nxt == '<' and text[i + 2:i + 3] != '<' and HEREDOC.match(text, i):
            m = HEREDOC.match(text, i)
            pending.append((bool(m.group(1)), m.group(2) == '', m.group(3)))
            put(m.group(0))
            i = m.end() - 1
        elif c == '\n':
            put(c)
            skeleton, raw = ' '.join(s[1] for s in segs[line:]), ''.join(s[0] for s in segs[line:])
            pos = i + 1
            for dash, expands, delim in pending:
                body, pos = heredoc_body(text, pos, dash, delim)
                subs.extend((b, None) for b in body_substitutions(body) if expands)
                kind = heredoc_kind(skeleton, raw)
                if kind == 'code':
                    segs.append([body + '\n', body + '\n'])
                else:
                    (programs if kind == 'program' else data).append(body)
            pending, i = [], pos - 1
            segs.append(['', ''])
            line = len(segs) - 1
        elif c in ';|' or (c == '&' and nxt != '>' and text[i - 1:i] not in ('<', '>')):
            put(c)
            segs.append(['', ''])
        elif c == ')' and nested and depth == 0:
            return segs, subs, programs, data, i
        else:
            depth += (c == '(') - (c == ')' and depth > 0)
            put(c)
        i += 1
    return None if mode or nested else (segs, subs, programs, data, len(text))


def program_deny(body):
    """Reason to refuse an interpreter heredoc body, or None. Only code that deletes or builds commands counts."""
    bare = STRING.sub('""', body)  # a deletion word inside a string only counts when code outside it runs commands
    if PROGRAM_DELETE.search(bare):
        return 'programmatic deletion inside a heredoc script cannot be verified'
    if (DYNAMIC.search(bare) or EXEC_CALL.search(bare)) and (PROGRAM_DELETE.search(body) or DELETE_WORD.search(body)):
        return 'heredoc script runs or builds commands next to a deletion word; cannot be verified'
    return None


def check(command, root):
    """Return a deny reason for the command, or None to allow."""
    text = command.strip()
    if not text:
        return None
    scanned = scan(text)
    if scanned:
        segs, subs, programs, data, _ = scanned
        for inner, _ in subs:
            reason = check(inner, root)
            if reason:
                return reason
        for body in programs:
            reason = program_deny(body)
            if reason:
                return reason
        text = ''.join(raw for raw, _ in segs)
        # Quoted text only counts where a shell or interpreter may run it; elsewhere it is an argument.
        runs = [bool(LAUNCHER.search(bare) or INTERPRETER.search(bare) or QUOTED_LAUNCHER.search(raw)) for raw, bare in segs]
        code = ''.join(raw if run else bare for run, (raw, bare) in zip(runs, segs))
        # bash -c "$(cat <<'EOF' ... )": a shell or interpreter runs what the substitution prints, so read it as code.
        code += ''.join('\n' + inner for inner, at in subs if at is not None and runs[at])
        if data and (LAUNCHER.search(code) or INTERPRETER.search(code)) and any(
                DELETE_WORD.search(b) or PROGRAM_DELETE.search(b) for b in data):
            return 'heredoc text with a deletion word is written in a command that also runs a shell or interpreter'
    else:
        code, data = text, []
    if ENCODED.search(code) and LAUNCHER.search(code):
        return 'encoded shell command cannot be verified'
    if LAUNCHER.search(code) and DELETE_WORD.search(code):
        return ('cross-shell or indirect deletion: deletion text is passed to another shell or evaluator, '
                'where the outer shell can expand variables to empty paths')
    if DOTNET_DELETE.search(code) or (INTERPRETER.search(code) and (PROGRAM_DELETE.search(code) or DELETE_WORD.search(code))):
        return 'programmatic deletion inside an inline command cannot be verified'
    commands = tokenize(text)
    if commands is None:
        return 'unbalanced quotes around a deletion command' if DELETE_WORD.search(code) else None
    if data and any(DELETE_WORD.search(b) or PROGRAM_DELETE.search(b) for b in data) and executes_file(commands):
        return 'heredoc text with a deletion word is written in a command that also runs or makes a file executable'
    for words in commands:
        verb, at = verb_of(words)
        args = words[at + 1:]
        if verb == 'find' and any(v.lower() in ('-delete', '-exec', '-execdir', '-ok') for v, _ in args) and DELETE_WORD.search(' '.join(v for v, _ in args)):
            return 'find with -delete/-exec deletion is an unverified recursive deletion'
        if verb == 'git' and git_subcommand(args) == 'clean' and not any(v in ('-n', '--dry-run') for v, _ in args):
            return 'git clean deletes untracked files and evidence; use git clean -n to inspect'
        if verb == 'robocopy' and any(v.lower() in ('/mir', '/purge') for v, _ in args):
            return 'robocopy /MIR or /PURGE deletes destination files'
        if verb not in VERBS:
            continue
        if verb == 'rimraf' or recursive(verb, args):
            reason = sanctioned(words[at:], root)
            if reason:
                return f'unverified recursive deletion: {reason}'
            continue
        found = targets(args)
        if not found:
            return 'deletion without explicit targets (pipeline or xargs input) cannot be verified'
        for value in found:
            if not value or UNVERIFIED.search(value) or re.fullmatch(r'[/\\]+|[A-Za-z]:[/\\]?|/[a-z]|/mnt/[a-z]/?', value):
                return f'deletion target {value!r} is empty, a root, or contains a variable or wildcard'
    return None


def main():
    try:
        payload = json.load(sys.stdin)
        tool_input = payload.get('tool_input') or payload.get('toolInput') or {}
        command = tool_input.get('command') if isinstance(tool_input, dict) else None
        if isinstance(command, list):
            command = ' '.join(map(str, command))
        root = os.environ.get('CLAUDE_PROJECT_DIR') or payload.get('workspaceRoot') or payload.get('cwd')
        reason = check(command, root) if isinstance(command, str) else None
    except Exception as error:  # fail closed: a shell call the guard cannot read is not run
        reason = f'shell guard could not read the hook payload ({type(error).__name__})'
    if not reason:
        return 0
    message = f'Blocked by scripts/shell_guard.py: {reason}. {SAFE_HINT}'
    print(json.dumps({'hookSpecificOutput': {'hookEventName': 'PreToolUse', 'permissionDecision': 'deny',
                                             'permissionDecisionReason': message}}))
    print(message, file=sys.stderr)
    return 2


if __name__ == '__main__':
    sys.exit(main())

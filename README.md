# commit-gen

A cross-platform CLI that generates git commit messages using your self-hosted AI model, then opens your editor so you can review and tweak before committing.

## Features

- Uses `git diff --cached` (staged changes) as the primary input
- Pulls recent commit history for style consistency
- Calls any OpenAI-compatible API endpoint
- Opens your editor (Helix, Vim, VS Code, Notepad++, ...) for review
- Conventional Commits format by default
- Zero external dependencies — pure Go stdlib

---

## Install

**Requires Go 1.21+**

```bash
git clone https://github.com/you/commit-gen
cd commit-gen
go build -o commit-gen .          # Linux/macOS
go build -o commit-gen.exe .      # Windows
```

Move the binary somewhere on your `PATH`:

```bash
# Linux/macOS
mv commit-gen ~/.local/bin/

# Windows (PowerShell — add to a folder already on PATH)
Move-Item commit-gen.exe C:\Users\<you>\bin\
```

---

## Quick start

```bash
# 1. Write starter config
commit-gen --init

# 2. Edit ~/.config/commit-gen/config.json
#    Set model_url, api_key, model, editor

# 3. Stage some changes and generate a message
git add .
commit-gen
```

The tool will:
1. Print `Generating commit message...` to stderr
2. Call your model
3. Open Helix (or your configured editor) with the generated message
4. After you save and close, print the final message to stdout

---

## Config

`~/.config/commit-gen/config.json` (created by `--init`):

```json
{
  "model_url": "http://localhost:11434/v1",
  "api_key": "dummy",
  "model": "llama3",
  "max_diff_lines": 300,
  "history_count": 10,
  "conventional_commits": true,
  "editor": "hx"
}
```

| Key | Description |
|-----|-------------|
| `model_url` | Base URL of your OpenAI-compatible endpoint |
| `api_key` | API key (use `"dummy"` if your server doesn't require one) |
| `model` | Model name as your server expects it |
| `max_diff_lines` | Truncates very large diffs to keep prompts manageable |
| `history_count` | Number of recent commits used for style reference |
| `conventional_commits` | Enforce `feat:` / `fix:` / `docs:` etc. prefixes |
| `editor` | Editor command (`hx`, `vim`, `nvim`, `code --wait`, `notepad`) |

**Environment variable overrides** (useful in CI or per-project):

```
COMMITGEN_MODEL_URL   COMMITGEN_API_KEY
COMMITGEN_MODEL       COMMITGEN_EDITOR
EDITOR / VISUAL       (standard fallback for editor)
```

---

## Usage

```
commit-gen [flags]

Flags:
  --init          Write starter config to ~/.config/commit-gen/config.json
  --version       Print version and exit
  --dry-run       Generate and print the message, skip editor
  --no-edit       Same as --dry-run
  --editor        Override editor for this run (e.g. "code --wait")
```

### Committing the result

**Linux / macOS (bash/zsh):**
```bash
git commit -F <(commit-gen)
```

**Windows (PowerShell):**
```powershell
commit-gen | git commit -F -
```

**Or write a shell alias:**
```bash
alias gcai='git commit -F <(commit-gen)'
```

---

## Editor setup

| Editor | Config value | Notes |
|--------|-------------|-------|
| Helix | `"hx"` | Default. Works out of the box. |
| Neovim | `"nvim"` | |
| Vim | `"vim"` | |
| VS Code | `"code --wait"` | The `--wait` flag is required. |
| Notepad++ (Windows) | `"notepad++"` | |
| Notepad (Windows) | `"notepad"` | Basic fallback |

---

## How it works

```
git diff --cached  ─┐
                    ├─▶  prompt builder  ─▶  POST /v1/chat/completions  ─▶  message
git log --oneline  ─┘                                                         │
                                                                               ▼
                                                                    open editor (hx)
                                                                               │
                                                                               ▼
                                                                    stdout (final msg)
```

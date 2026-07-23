# claudger — a Claude Code conversation ledger

> Forked from [cclog](https://github.com/annenpolka/cclog) (MIT). See [`NOTICE`](NOTICE) and [`LICENSE`](LICENSE) for attribution.

`claudger` is a Go CLI that reads Claude Code conversation logs (JSONL), renders them as Markdown, browses them in a TUI, and summarises what you did across sessions — for weekly reviews, second-brain notes, or a plain daily recap.

It builds on [cclog](https://github.com/annenpolka/cclog) with a handful of opinionated additions:

- **Tool calls in the Markdown**: `tool_use` and `tool_result` blocks are rendered inline (Bash commands in `bash` fences, everything else in JSON fences), instead of being collapsed to `*[Tool used: X]*` placeholders. `--hide-tools` restores the upstream behavior.
- **Current-directory-first session browsing**: the TUI defaults to `~/.claude/projects/<encoded-cwd>` — the sessions Claude Code recorded from the current project — instead of the global project list. `--global` opts back into the cross-project view.
- **Config file for "open with"**: set your Markdown viewer (Obsidian URI, VS Code, `open`, Marked 2, whatever) once in `~/.config/claudger/config.toml` instead of relying on `$EDITOR`.
- **`claudger summarise`**: rolls up sessions from a time window (defaults to today since midnight) into either a template digest (no network) or an Anthropic-API-generated summary suitable for weekly emails or note-taking apps.

## Installation

```bash
go install github.com/petems/claudger/cmd/claudger@latest

# Or build from source
git clone https://github.com/petems/claudger
cd claudger
go build -o claudger ./cmd/claudger/
```

## Usage

```
claudger [OPTIONS] [input]
claudger summarise [--since 1d|today|3h|RFC3339] [--project cwd|global|<path>] [--api] [--model <id>] [-o out.md]
```

If no input path is provided, `claudger` opens the TUI scoped to the current directory's sessions.

### Options

- `-d, --directory` — treat the input path as a directory and process all `.jsonl` files within it.
- `-o, --output FILE` — write output to a specific file instead of stdout.
- `--include-all` — include all messages in the output (disables filtering of empty/system messages).
- `--show-uuid` — show the UUID metadata for each message in the output.
- `--show-title` — show the conversation title as a header in the output.
- `--hide-tools` — hide rendered `tool_use` / `tool_result` blocks (fall back to placeholder-only output, matching upstream cclog).
- `--tui` — force interactive TUI mode.
- `-r, --recursive` — recursively search for `.jsonl` files within the TUI.
- `--path PATH` — start the TUI in a specified directory (enables recursive search).
- `-g, --global` — in TUI mode, browse the full `~/.claude/projects` tree instead of the CWD-scoped view.
- `-h, --help` — show help.

### `summarise` options

- `--since <spec>` — `today` (midnight), a duration (`1d`, `3h`, `2w`), or an RFC3339 timestamp. Default: `today`.
- `--project <spec>` — `cwd` (default), `global`, or an absolute path to a project directory.
- `--api` — call the Anthropic Messages API to generate the summary. Requires `ANTHROPIC_API_KEY` (or `anthropic.api_key` in the config file). Without `--api`, a local template digest is produced.
- `--model <id>` — override the Anthropic model (default `claude-opus-4-8`, or `anthropic.model` in the config file).
- `-o FILE` — write summary to a file.

## Config file

`claudger` looks for `$XDG_CONFIG_HOME/claudger/config.toml` (Linux) or `~/Library/Application Support/claudger/config.toml` (macOS). Everything is optional:

```toml
# ~/.config/claudger/config.toml
opener      = "code"          # command run with the markdown path appended.
opener_args = ["--wait"]      # optional argv inserted before the filename.

[summarise]
default_since   = "1d"
default_project = "cwd"       # cwd | global | /abs/path

[anthropic]
# api_key = "sk-ant-..."      # or set $ANTHROPIC_API_KEY
model   = "claude-opus-4-8"
```

If `opener` is unset, `claudger` falls back to `$EDITOR`, then `$VISUAL`, then `nano`/`vim`/`vi`/`emacs`.

## Interactive TUI

| Key         | Action                                                              |
|:------------|:--------------------------------------------------------------------|
| `↑`/`↓`/`j`/`k` | Navigate the file list. |
| `enter`     | Enter a directory, or convert the file to Markdown and open it with the configured `opener`. |
| `p`         | Toggle the live Markdown preview pane. |
| `s`         | Toggle message filtering. |
| `c`         | Copy the `sessionId` to the clipboard. |
| `r` / `R`   | Resume the conversation with `claude -r <sessionId>` (uppercase adds `--dangerously-skip-permissions`). |
| `q`, `ctrl+c` | Quit. |

## Examples

```bash
# TUI, scoped to the current project's sessions
claudger

# TUI, all sessions across all projects
claudger --global

# Convert a single file to stdout, with tool calls rendered
claudger conversation.jsonl

# Same, but strip tool blocks (matches upstream cclog output)
claudger --hide-tools conversation.jsonl -o output.md

# Local template summary of today's work in this project
claudger summarise

# API-generated summary of the last three days across all projects
claudger summarise --since 3d --project global --api -o ~/notes/recap.md
```

## Architecture

- `cmd/claudger` — CLI entry point.
- `internal/cli` — argument parsing, subcommand routing, TUI entry.
- `internal/config` — TOML config loader.
- `internal/parser` — JSONL reader.
- `internal/domain` — message / conversation types, title extraction.
- `internal/formatter` — message filtering + Markdown conversion (including tool_use/tool_result rendering).
- `internal/summariser` — session discovery, `--since` parsing, template digest.
- `internal/anthropic` — hand-rolled `net/http` client for `/v1/messages`.
- `pkg/filepicker` — TUI (Bubble Tea).

## Development

```bash
make fmt vet test
make build
./claudger
```

## License

MIT. See [`LICENSE`](LICENSE) (upstream cclog contributors, 2025) and [`NOTICE`](NOTICE) for attribution.

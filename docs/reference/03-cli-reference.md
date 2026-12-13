---
title: CLI Reference
summary: Common Crush commands and flags.
description: Reference the Windows CLI for interactive and non-interactive use.
tags: CLI Reference, commands, flags
---

## `crush`

Start the terminal interface in the current directory. Common flags:

| Flag | Description |
| --- | --- |
| `-y`, `--yolo` | Skip permission prompts and block dangerous commands. |
| `-yy`, `--sysadmin` | Skip prompts and allow dangerous commands. |
| `--normal` | Ask before operations, overriding a permissive default mode. |
| `-d`, `--debug` | Enable debug logging. |
| `-c`, `--cwd <path>` | Set the working directory. |
| `-D`, `--data-dir <path>` | Use a custom data directory. |
| `-C`, `--continue` | Continue the most recent session. |
| `-s`, `--session <id>` | Continue a session by ID. |
| `--reasoning-effort <level>` | Set the large model's default, or override the resumed session (`low`, `medium`, `high`, `xhigh`, `max`). |
| `--clean` | Start in an isolated directory without plugins, skills, or saved sessions. Only saved API keys are copied. Endpoints and models must be configured separately. |

## Other commands

- `crush --reasoning-effort high` saves the default effort for the large model and opens the TUI. Combine with `--session <id>` or `--continue` to change only the resumed session.
- `crush run "prompt" --reasoning-effort xhigh` sends a non-interactive prompt. Choose `low`, `medium`, `high`, `xhigh`, or `max` according to the model's capabilities.
- `crush models`: list configured models.
- `crush session`: list and manage local sessions.
- `crush stats`: summarize usage from local session history.
- `crush dirs`: show configuration and data paths.
- `crush logs`: view logs.
- `crush server`: start the optional client/server backend.
- `crush plugin`: manage plugins and tools.

Run `crush --help` or `crush <command> --help` for the full command options.

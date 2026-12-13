---
title: Commands
summary: Command behavior in local and client/server mode.
description: Reference local commands and explain the client/server differences.
tags: Commands, crush run, crush session, crush stats, crush projects
---

| Command | Client/server behavior |
| --- | --- |
| `crush` | Connects to a server and starts one when needed if client/server mode is enabled. |
| `crush run` | Uses an already running server; otherwise runs locally. |
| `crush logs` | Shows the current project's log. |

`crush session` and `crush stats` read the local project database and work whether a server is running or not. `crush projects` lists projects opened in local mode.

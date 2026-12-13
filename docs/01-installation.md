---
title: Installation
summary: Build Crush for Windows from source.
description: Use the Go toolchain to compile the Windows executable.
tags: Installation, Windows, Go
---

Crush is supported on Windows amd64. Install Go 1.27.5 or later, clone this repository, and run these commands in PowerShell from the repository directory:

```powershell
go build -o crush.exe .
.\crush.exe --help
```

To make `crush.exe` available from any directory, place it in a directory on `PATH`.

Before starting an interactive session, configure at least one provider and model in `crush.json` or a `crushrc` file. See [Getting Started](/getting-started) for an example.

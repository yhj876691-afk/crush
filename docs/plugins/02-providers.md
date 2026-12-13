---
title: Provider plugins
summary: Define custom API providers and their models.
description: Use provider and model commands from a crushrc plugin while keeping model definitions local.
tags: Provider plugins, model add, provider add, API keys
---

A provider plugin is a Bash script that adds a custom API provider and explicit model definitions. It uses the same commands as a `crushrc` file.

```bash
provider add example \
  --type completions \
  --base-url "https://api.example.com/v1" \
  --api-key "$EXAMPLE_API_KEY"

model add example/code-1 --name "Code 1" --context-window 200000
```

Save the script under `%USERPROFILE%\.config\crush\plugins\` for global use or `.crush\plugins\` inside a project. Set `EXAMPLE_API_KEY` in the Windows environment before starting Crush.

Provider types are `completions`, `responses`, and `messages`. Model discovery, provider account sign-in, and remote quota reporting are disabled. List every model explicitly with `model add` or in the provider's `models` array in `crush.json`.

Provider plugins can also set extra headers, body parameters, and gateway transformations. See the [provider reference](/plugins/provider-reference) for supported flags.

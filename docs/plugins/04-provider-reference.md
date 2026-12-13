---
title: Provider Plugin Reference
summary: Supported commands for custom provider and model definitions.
description: Reference provider API configuration and explicit model fields.
tags: Provider Plugin Reference, API keys, models
---

Provider plugins and `crushrc` files use `provider add`, `model add`, and `provider remove`. Provider definitions must include a type, endpoint, API key when required, and explicit model definitions.

## `provider add`

Supported flags:

- `--name NAME`
- `--type completions|responses|messages`
- `--api-key VALUE`
- `--base-url URL`
- `--disable true|false`
- `--flat-rate true|false`
- `--system-prompt-prefix TEXT`
- `--extra-header KEY VALUE` (repeatable)
- `--extra-body JSON`
- `--provider-options JSON`
- `--aws-auth-refresh COMMAND`
- `--session-affinity-header NAME`
- `--gateway-request JQ`, `--gateway-response JQ`, and `--gateway-http1 true|false`

Provider sign-in, automatic model discovery, model catalog, and quota flags are not supported. Define model IDs explicitly with `model add` or in `crush.json`.

## `model add`

Use `model add <provider>/<model-id>` and supply a display name, context window, token limit, pricing, reasoning settings, and capabilities as needed. These values are stored locally and are not fetched from a provider.

See [Custom Providers](/providers/custom) for the JSON format.

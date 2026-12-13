---
title: Provider and Model Commands
summary: Configure custom providers and models from a crushrc or plugin.
description: Reference supported provider and model commands.
tags: Command Reference, provider, model
---

`crushrc` and provider plugins support `provider add`, `provider remove`, and `model add`. Provider account sign-in, automatic model discovery, remote catalogs, and quota meters are disabled.

## `provider add`

```text
provider add <id> [--name NAME] [--type TYPE] [--api-key KEY]
  [--base-url URL] [--extra-header KEY VALUE]
```

Supported API types are `completions`, `responses`, and `messages`. Additional flags for gateway transformations and provider request parameters are available; run `crush` with the `--help` flag or see [Provider Plugin Reference](/plugins/provider-reference).

## `model add`

```text
model add <provider>/<model-id> [--name NAME]
```

Declare models explicitly. Additional model fields such as context window, token limit, pricing, reasoning, and capabilities can be set with the JSON configuration format. See [Custom Providers](/providers/custom).

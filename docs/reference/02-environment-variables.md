---
title: Environment Variables
summary: Environment variables used by Crush configuration and Windows paths.
description: Reference path overrides, shell variable expansion, and variables explicitly used by custom model configuration.
tags: Environment Variables, env, API keys
---

Crush does not detect provider credentials automatically. Reference an environment variable explicitly in a provider's `api_key` field:

```json
{
  "providers": {
    "my-api": {
      "type": "completions",
      "base_url": "https://api.example.com/v1",
      "api_key": "$MODEL_API_KEY",
      "models": [{ "id": "my-model", "name": "My Model" }]
    }
  }
}
```

Set `MODEL_API_KEY` in Windows before starting Crush. Configuration values support `$VAR` expansion. The top-level `env` field sets variables for provider setup, local tools, and subprocesses.

## Path and UI variables

| Variable | Description |
| --- | --- |
| `CRUSH_GLOBAL_CONFIG` | Override the global configuration location. |
| `CRUSH_GLOBAL_DATA` | Override the global data location. |
| `CRUSH_DATA_DIR` | Override the project's `.crush` data directory. |
| `CRUSH_CACHE_DIR` | Override the cache directory. |
| `CRUSH_SKILLS_DIR` | Set the global skills directory. |
| `NERDFONT` | Force Nerd Font glyphs on or off. |

Crush does not send telemetry or download model catalogs, so the former metrics and catalog update variables have no effect.

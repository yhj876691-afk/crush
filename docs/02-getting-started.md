---
title: Getting Started
summary: Configure a model API and start Crush on Windows.
description: Set up Crush with a model and API key that you configure locally.
tags: getting-started, setup, models, providers, terminal
---

Crush runs in a terminal and uses models declared in your local configuration. It does not include a model catalog or an account sign-in flow.

## Configure a provider

Create `%USERPROFILE%\.config\crush\crush.json` for a global configuration, or place `crush.json` in your project directory:

```json
{
  "providers": {
    "my-api": {
      "type": "completions",
      "base_url": "https://api.example.com/v1",
      "api_key": "$MODEL_API_KEY",
      "models": [
        {
          "id": "my-model",
          "name": "My Model",
          "context_window": 128000,
          "default_max_tokens": 8192
        }
      ]
    }
  },
  "models": {
    "large": { "provider": "my-api", "model": "my-model" },
    "small": { "provider": "my-api", "model": "my-model" }
  }
}
```

Set `MODEL_API_KEY` in your Windows environment. Provider types are `completions` for OpenAI-compatible chat APIs, `responses` for the OpenAI Responses API, and `messages` for Anthropic-compatible APIs. List each model explicitly; model discovery is disabled.

See [Custom Providers](/providers/custom) for configuration details and [Configuration](/configuration) for the supported files and options.

## Start a session

Run `crush` from a project directory. The terminal interface asks before running operations that need permission. Press `Ctrl+L` to select among configured models.

Use `crush run "Summarize this project"` for a non-interactive prompt. Existing Crush SQLite session history remains available.

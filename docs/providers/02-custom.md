---
title: Custom Providers
summary: Configure your own model APIs and model list.
description: Set an API type, endpoint, API key, and explicit model definitions in crush.json.
tags: Custom Providers, API keys, models
---

Crush uses only providers and models declared in your configuration. It does not load built-in providers, sign in to model platforms, or discover models from a network or local endpoint.

Create `crush.json` in your project, or use `%USERPROFILE%\.config\crush\crush.json` for global settings:

```json
{
  "providers": {
    "my-api": {
      "type": "completions",
      "base_url": "https://api.example.com/v1",
      "api_key": "$MODEL_API_KEY",
      "models": [
        {
          "id": "code-model",
          "name": "Code Model",
          "context_window": 64000,
          "default_max_tokens": 8192,
          "pricing": { "input": 0.5, "output": 1.5 }
        }
      ]
    }
  },
  "models": {
    "large": { "provider": "my-api", "model": "code-model" },
    "small": { "provider": "my-api", "model": "code-model" }
  }
}
```

Set `MODEL_API_KEY` in the Windows environment. Provider types describe the API format:

- `completions`: OpenAI-compatible chat completions
- `responses`: OpenAI Responses API
- `messages`: Anthropic-compatible messages API

Each model entry needs an `id`; `name`, context window, token limits, pricing, reasoning support, and capabilities can be supplied as needed. Existing configurations using `openai`, `openai-compat`, or `anthropic` type names remain supported.

Project-level `crush.json`, `.crushrc`, and `crushrc` files continue to work. See [Configuration](/configuration) for file precedence and shell expansion.

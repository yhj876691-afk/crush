---
title: API Keys
summary: Reference an API key from a custom provider configuration.
description: Configure API credentials explicitly for user-defined models.
tags: API Keys, environment variables, custom providers
---

Crush does not select providers or detect provider credentials automatically. Declare the provider and reference the environment variable that contains its API key:

```json
{
  "providers": {
    "my-api": {
      "type": "completions",
      "base_url": "https://api.example.com/v1",
      "api_key": "$MODEL_API_KEY",
      "models": [
        { "id": "my-model", "name": "My Model" }
      ]
    }
  }
}
```

Set `MODEL_API_KEY` in Windows before starting Crush. Add every model ID you intend to use to the provider's `models` array. See [Custom Providers](/providers/custom) for supported fields and API types.

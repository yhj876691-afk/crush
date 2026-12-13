---
title: Local Models
summary: Connect a local model server with an explicitly configured model list.
description: Configure a local API endpoint and declare the models it serves.
tags: Local Models, llamacpp, lmstudio, ollama
---

Local endpoints use the same explicit provider configuration as remote APIs. Crush does not query `/models` or any other endpoint to populate the model list.

For an OpenAI-compatible server such as Ollama or llama.cpp, configure its URL and list each model ID:

```json
{
  "providers": {
    "local": {
      "type": "completions",
      "base_url": "http://localhost:11434/v1",
      "api_key": "local",
      "models": [
        {
          "id": "qwen3:8b",
          "name": "Qwen 3 8B",
          "context_window": 32768,
          "default_max_tokens": 8192
        }
      ]
    }
  },
  "models": {
    "large": { "provider": "local", "model": "qwen3:8b" },
    "small": { "provider": "local", "model": "qwen3:8b" }
  }
}
```

Change `base_url` to the local server's address and add one entry in `models` for every model you want to use. Set `api_key` to the value required by that server.

---
title: Vertex AI Platform
summary: Enable Google Cloud Vertex AI and add the Claude models you need in Crush.
description: Set VERTEXAI_PROJECT and VERTEXAI_LOCATION, authenticate with gcloud application-default credentials, and configure Vertex AI models with thinking, context, and image support.
tags: Vertex AI Platform, VERTEXAI_PROJECT, VERTEXAI_LOCATION, gcloud
---

Declare a `vertexai` provider and its models in your local configuration. Set
`VERTEXAI_PROJECT` and `VERTEXAI_LOCATION`, and authenticate with application
default credentials:

```bash
$ gcloud auth application-default login
```

To add specific models to the configuration, configure as such:

<code-group>

```bash title="crushrc"
# crushrc — authentication still comes from gcloud and the VERTEXAI_* env vars.
provider add vertexai

model add vertexai/claude-sonnet-4@20250514 \
  --name "VertexAI Sonnet 4" \
  --context-window 200000 \
  --default-max-tokens 50000 \
  --thinking toggleable \
  --supports-images true
```

```json title="crush.json"
{
  "providers": {
    "vertexai": {
      "models": [
        {
          "id": "claude-sonnet-4@20250514",
          "name": "VertexAI Sonnet 4",
          "context_window": 200000,
          "default_max_tokens": 50000,
          "reasoning": { "thinking": "toggleable" },
          "capabilities": { "vision": true }
        }
      ]
    }
  }
}
```

</code-group>


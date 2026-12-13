---
title: Model Configuration
summary: Define providers and models in local configuration files.
description: Model directories and automatic discovery are disabled; edit the local provider model list instead.
tags: Models, Providers, Configuration
---

Crush has no built-in or remotely downloaded provider catalog. It does not refresh model lists at startup or query provider `/models` endpoints.

Add each provider and model to `crush.json` or a `crushrc` file. See [Custom Providers](/providers/custom) for the configuration format. The `crush models` command lists the models declared in the resolved local configuration.

---
title: Troubleshooting
summary: Diagnose common configuration and startup problems.
description: Check model configuration, API credentials, logs, and local session data.
tags: Troubleshooting, configuration, logs
---

## No model is available

Declare a provider, API endpoint, API key, and at least one model in `crush.json` or a `crushrc` file. Model discovery and provider catalogs are disabled. See [Custom Providers](/providers/custom).

## API requests fail

Check the provider's `base_url`, `type`, model ID, and API key. When the key uses an environment variable, set it before starting Crush and reference it as `$VARIABLE` in the configuration.

## Find logs and data

Run `crush dirs` to see configuration and data paths. Run `crush logs` to inspect the application log. Session history and `crush stats` data are stored locally in the project database.

---
title: Amazon Bedrock
summary: Run Anthropic models through Bedrock with AWS credentials that fit your environment.
description: Configure Bedrock and its model IDs locally, then use API keys or the AWS credential chain, profiles, and AWS SSO refresh.
tags: Amazon Bedrock, Anthropic models, AWS credentials, aws_auth_refresh
---

Crush uses Bedrock when you declare a `bedrock` provider and list its model IDs
in your local configuration. A base URL is not needed; `bedrock` uses the
`us-east-1` region and `bedrock-europe` uses `eu-west-1`. Model catalogs are not
loaded automatically.

**API key.** Set `AWS_BEARER_TOKEN_BEDROCK` to a Bedrock API key.

**AWS credential chain (SSO, profiles, access keys).** Configure AWS with
`aws configure` or `aws configure sso`. Crush uses the AWS SDK credential
chain, including `AWS_PROFILE`, `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY`,
or an SSO session. To select a profile, set `AWS_PROFILE` in your shell or in
the top-level [`env`](/reference/environment-variables) config.

If an AWS SSO session expires, set `aws_auth_refresh` to a command that
refreshes it. Crush runs the command after a credential error and retries the
request.

<code-group>

```bash title="crushrc"
export AWS_PROFILE=my-sso-profile

provider add bedrock \
  --aws-auth-refresh "aws sso login --profile my-sso-profile"
model add bedrock/anthropic.claude-3-5-sonnet-20241022-v2:0 \
  --name "Claude 3.5 Sonnet" \
  --context-window 200000 \
  --default-max-tokens 8192
```

```json title="crush.json"
{
  "env": {
    "AWS_PROFILE": "my-sso-profile"
  },
  "providers": {
    "bedrock": {
      "aws_auth_refresh": "aws sso login --profile my-sso-profile",
      "models": [
        {
          "id": "anthropic.claude-3-5-sonnet-20241022-v2:0",
          "name": "Claude 3.5 Sonnet",
          "context_window": 200000,
          "default_max_tokens": 8192
        }
      ]
    }
  }
}
```

</code-group>

- `aws_auth_refresh` is the shell command Crush runs when AWS credentials expire.
- Replace the example model ID with one enabled for your AWS account and region.

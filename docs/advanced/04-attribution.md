---
title: Attribution Settings
summary: Choose whether generated commits include an attribution line.
description: Attribution is off by default and can be enabled explicitly in config.
tags: Attribution Settings, trailer_style, generated_with, Git commits
---

Crush adds no attribution to commits or pull requests by default. You can opt in using `crushrc` or `crush.json`:

<code-group>

```bash title="crushrc"
option attribution-trailer-style co-authored-by
option attribution-generated-with true
```

```json title="crush.json"
{
  "options": {
    "attribution": {
      "trailer_style": "co-authored-by",
      "generated_with": true
    }
  }
}
```

</code-group>

- `trailer_style`: Controls the optional attribution trailer (default: `none`)
  - `assisted-by`: Adds `Assisted-by: Crush:[ModelID]` as specified in [the convention](https://docs.kernel.org/process/coding-assistants.html#attribution)
  - `co-authored-by`: Adds `Co-Authored-By: Crush <crush@charm.land>`
  - `none`: No attribution trailer
- `generated_with`: When true, adds a `Generated with Crush` line to commit
  messages and PR descriptions (default: false)


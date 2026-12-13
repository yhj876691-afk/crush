# Crush

Crush 是一款 Windows 终端 AI 编程助手。模型列表、模型名称、API 地址与凭据均由用户在本机配置；Crush 不会替你登录模型平台或下载模型目录。

Crush is a terminal AI coding assistant for Windows. Models, API endpoints and credentials are configured locally by the user. Crush does not sign in to model platforms or download model catalogs.

## 功能 / Features

- 保留 Crush 的终端界面、会话与本机历史记录 / Original terminal interface, sessions and local conversation history
- 支持 OpenAI、Anthropic 和兼容 API 的自定义模型 / User-configured models on OpenAI, Anthropic and compatible APIs
- 文件编辑、Shell、LSP 和 MCP 工具 / File editing, shell, LSP and MCP tools
- 支持项目级和全局 `crush.json` 或 `crushrc` 配置 / Project and global `crush.json` or `crushrc` configuration

## Windows 配置自定义模型 / Configure a custom model

在项目根目录创建 `crush.json`，或在 `%USERPROFILE%\.config\crush\crush.json` 创建全局配置：

Create `crush.json` in your project directory, or place a global file at `%USERPROFILE%\.config\crush\crush.json`:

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

在 Windows 的环境变量中设置 `MODEL_API_KEY`，再运行：

Set the `MODEL_API_KEY` environment variable in Windows, then run:

```powershell
crush
```

`type` 支持 `completions`（OpenAI 兼容）、`responses`（OpenAI Responses API）和 `messages`（Anthropic 兼容）。每个模型必须在配置中的 `models` 数组里列出。Crush 不会从网络获取或追加模型。

Provider types are `completions` (OpenAI compatible), `responses` (OpenAI Responses API), and `messages` (Anthropic compatible). List every model explicitly in the provider's `models` array; Crush will not fetch or append models from a network catalog.

项目内的 `.crushrc`、`crushrc` 和全局 `%USERPROFILE%\.config\crush\crushrc` 也可用于自定义配置。Crush 支持原有的 `crush.json` 配置格式和 SQLite 会话历史。

Project `.crushrc`, `crushrc` and global `%USERPROFILE%\.config\crush\crushrc` files can also define custom providers. Crush preserves the original `crush.json` format and SQLite session history.

## 推理强度 / Reasoning effort

按 `Ctrl+L` 选择模型，再选推理强度。按 `Enter` 确认并保存，按 `Esc` 返回模型列表。可选档位为 `low`、`medium`、`high`、`xhigh` 和 `max`。请按 API 支持的范围配置 `reasoning.effort_levels`。不支持推理的模型可在模型条目里设置 `"reasoning": { "thinking": "never" }`，跳过这一步。

Press `Ctrl+L` to pick a model, then select an effort. Press `Enter` to save or `Esc` to return to the model list. Set `reasoning.effort_levels` to the levels your API accepts, or set `reasoning.thinking` to `never` to skip this step.

```powershell
# 设置大模型默认档位 / Set the default for the large model
crush --reasoning-effort high

# 仅修改最近的会话 / Change only the most recent session
crush --continue --reasoning-effort max

# 非交互式运行 / Run non-interactively
crush run --reasoning-effort xhigh "Explain this project"
```

## 构建 / Build

需要 Go 1.27.5 或更新版本：

Requires Go 1.27.5 or later:

```powershell
go build -o crush.exe .
```

运行 `crush.exe --help` 查看命令。通过 `crush session` 管理本机会话，使用 `crush run "prompt"` 执行非交互式提示。

Run `crush.exe --help` for the available commands. Use `crush session` to manage local sessions and `crush run "prompt"` for a non-interactive prompt.

## 许可证 / License

本分支保留上游采用的 [FSL-1.1-MIT 许可](LICENSE.md)。

This fork retains the upstream [FSL-1.1-MIT license](LICENSE.md).

Crush 与上游项目保持相同的产品标识，不表示与 Charmbracelet 的官方推荐或支持。

Crush keeps the upstream product name; this fork is not endorsed or supported by Charmbracelet.

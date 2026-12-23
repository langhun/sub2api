<!-- beginner -->
## Choose the application

If you already have a client that accepts a custom API, start with [Your first request](/docs/quick-start). The tools here run in a terminal. On Windows open **PowerShell**. On macOS open **Terminal**. Follow the current installation and version requirements for your operating system.

| Tool | Official installation instructions | Verify the install |
| --- | --- | --- |
| Codex CLI | [OpenAI installation guide](https://developers.openai.com/codex/cli) | `codex --version` |
| Claude Code | [Anthropic installation guide](https://code.claude.com/docs/en/setup) | `claude --version` |
| Gemini CLI | [Google's official repository](https://github.com/google-gemini/gemini-cli) | `gemini --version` |

1. Run the official installation command for your operating system and wait for it to finish.
2. Close and reopen your terminal, then run the version check.
3. Set your DaiGua URL and key with the guide for [coding clients](/docs/grok-cli), [Claude Code](/docs/sdk-anthropic), or [Gemini](/docs/sdk-gemini).

## If a command is missing

Open a new terminal. Check that you installed the tool in the same environment where you are running it. For example, Windows PowerShell and WSL have separate installations. If using npm, check `node --version` and `npm --version` against the requirements.

<!-- reference -->
## What to share with support

Include the operating system, installation method, exact client version, and the error. A successful version check confirms installation. The DaiGua connection is verified separately.

# Jevlin search plugins

Plugins and the MCP registry entry for the hosted Jevlin search server at
`https://mcp.jevlin.ai/mcp`. One `search` asks several search engines at once and returns a
single merged list; `fetch` reads the pages it found. The server itself is hosted by Jevlin
and is not in this repository: the plugins carry its address and a skill that tells your
agent how to use it, and no key. Your client signs you in the first time it is used.

## Install

```bash
# Claude Code
claude plugin marketplace add jevlinai/jevlin-search
# then, inside Claude Code: /plugin install jevlin-search@jevlin-mcp

# Codex CLI
codex plugin marketplace add jevlinai/jevlin-search
# then, inside Codex: /plugins

# Gemini CLI
gemini extensions install https://github.com/jevlinai/jevlin-search

# VS Code with GitHub Copilot
code --add-mcp '{"name":"jevlin","type":"http","url":"https://mcp.jevlin.ai/mcp"}'
```

Cursor: add this repository under **Customize, Plugins**, or open the link in
[HOW_TO_INSTALL.md](HOW_TO_INSTALL.md#install-as-a-plugin).

[HOW_TO_INSTALL.md](HOW_TO_INSTALL.md) covers every other client, and connecting with an
API key instead of signing in.

## What is here

- `plugins/jevlin-search/`: the plugin, in the formats Claude Code, Codex and Cursor read
- `.claude-plugin/`, `.agents/plugins/`: the marketplace files for Claude Code and Codex
- `gemini-extension.json`, `GEMINI.md`: the Gemini CLI extension
- `server.json`: the MCP registry entry
- `tools/manifests/`: tests that keep these files consistent (`go test ./tools/manifests/...`)

## Links

[jevlin.ai](https://jevlin.ai), plans and prices
 · [privacy policy](https://platform.jevlin.ai/privacy)
 · [terms](https://platform.jevlin.ai/terms)

## Issues

Report a problem with a plugin or its listing as an
[issue in this repository](https://github.com/jevlinai/jevlin-search/issues). For account or
billing questions, use the platform at https://platform.jevlin.ai.

Licensed under Apache-2.0; see [LICENSE](LICENSE).

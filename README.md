<p align="center"><img src="https://raw.githubusercontent.com/jevlinai/jevlin-go/734aba4f98c8d484a0bcb26c4f2b25ffccca41a1/docs/assets/jevlin-logo.png" alt="jevlin" width="220"></p>
<p align="center">
  <a href="https://github.com/jevlinai/supersearch-plugin/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/jevlinai/supersearch-plugin/ci.yml?branch=main&label=ci" alt="ci"></a>
  <a href="https://github.com/jevlinai/supersearch-plugin/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="license"></a>
  <a href="https://github.com/jevlinai/supersearch-plugin/blob/main/CONTRIBUTING.md"><img src="https://img.shields.io/badge/PRs-welcome-brightgreen" alt="PRs welcome"></a>
  <a href="https://jevlin.ai"><img src="https://img.shields.io/badge/jevlin.ai-site-111" alt="jevlin.ai"></a>
</p>

**SuperSearch for coding agents.** One web search that asks several search engines at once and
returns a single merged list, with every result naming the engines that found it.

This repository holds the plugin for Claude Code, Codex, Cursor, Grok Build and Gemini CLI, and the MCP
registry entry for the hosted Jevlin SuperSearch server at `https://mcp.jevlin.ai/mcp`. The server
itself is hosted by Jevlin and is not in this repository: the plugin carries its address and a
skill that tells your agent how to use it, and no key. Your client signs you in the first time
it is used. Plans and prices are at [jevlin.ai](https://jevlin.ai).

## How do I install it?

```bash
# Claude Code
claude plugin marketplace add jevlinai/jevlin-go
# then, inside Claude Code: /plugin install jevlin-supersearch@jevlin

# Codex CLI
codex plugin marketplace add jevlinai/jevlin-go
# then, inside Codex: /plugins, and install jevlin-supersearch

# Gemini CLI
gemini extensions install https://github.com/jevlinai/supersearch-plugin

# VS Code with GitHub Copilot
code --add-mcp '{"name":"jevlin","type":"http","url":"https://mcp.jevlin.ai/mcp"}'
```

Cursor: open the install link in [HOW_TO_INSTALL.md](HOW_TO_INSTALL.md#install-as-a-plugin).

The `jevlin` marketplace in [jevlin-go](https://github.com/jevlinai/jevlin-go) also offers the
`jevlin` plugin, which is different: that one sets up the local `jevlin` CLI and its hooks,
while `jevlin-supersearch` is hosted and has nothing to install.

### Can I use another client, or a key instead of signing in?

Yes. [HOW_TO_INSTALL.md](HOW_TO_INSTALL.md) covers every other client, and connecting with an
API key in a header.

## What is in this repository?

- `plugins/jevlin-supersearch/`: the plugin, in the formats Claude Code, Codex, Cursor and Grok Build read. Its marketplace listing lives in `jevlin-go`; the entry for xAI's catalog is `tools/grok/marketplace-entry.json`.
- `gemini-extension.json`, `GEMINI.md`: the Gemini CLI extension
- `server.json`: the MCP registry entry
- `tools/manifests/`: tests that keep these files consistent (`go test ./tools/manifests/...`)

## Where do I find the terms and privacy policy?

[Privacy policy](https://platform.jevlin.ai/privacy) and [terms](https://platform.jevlin.ai/terms).

## How do I report a problem?

Open an [issue](https://github.com/jevlinai/supersearch-plugin/issues) for a problem with a plugin or its listing. A
security problem is not an issue: follow [SECURITY.md](SECURITY.md). For account or billing
questions, use the [platform](https://platform.jevlin.ai).

## License

Apache-2.0; see [LICENSE](LICENSE).

# Changelog

## [Unreleased]

- `tools/openai/zip.sh` leaves `.grok-plugin` out of the portal ZIP, as it already did the Claude Code and Cursor manifests; the Grok Build manifest had been added after the script was written and rode along.
- HOW_TO_INSTALL: a Perplexity section (import the plugin folder from GitHub, sign in through Connect) and the Grok Build plugin name in the plugin overview.
- Grok Build and Cursor, one product since Cursor became Grok Build, list the plugin as `jevlin`: `.grok-plugin/plugin.json`, `.cursor-plugin/plugin.json`, the root Cursor catalog and `tools/grok/marketplace-entry.json`. Claude Code, Codex, Gemini CLI and the MCP registry keep `jevlin-supersearch`.
- Cursor: `.cursor-plugin/marketplace.json` at the repository root, named `supersearch-plugin`, so Cursor's marketplace can read the plugin from its `plugins/` folder; the Cursor manifest names `icon.png` as its logo.
- Grok Build: `.grok-plugin/plugin.json` beside the existing `.mcp.json` and skill, and `tools/grok/marketplace-entry.json`, the catalog entry for xAI's plugin marketplace.
- In ChatGPT and Codex the plugin shows as "Jevlin"; the package name `jevlin-supersearch` and the other stores' titles do not change.
- The OpenAI portal ZIP names the package `jevlin`; the repository and the other stores keep `jevlin-supersearch`.
- The skill, GEMINI.md and the review test cases describe what `feedback` and `turn_end` report and when they are useful, instead of ordering a call before every answer, matching the server's own text.
- The portable `mcp.json` names only the server's address, as Anthropic's directory
  requires; the OpenAI portal ZIP, built by `tools/openai/zip.sh`, carries the OAuth
  endpoints the portal requires.

## [0.1.0]

First listing.

- The plugin for Claude Code, Codex and Cursor, carrying the hosted server's address and a
  usage skill, with no key in any file.
- Listed in the `jevlin` marketplace of `jevlin-go`, as `jevlin-supersearch`, for Claude Code and Codex.
- The Gemini CLI extension, `jevlin-supersearch`.
- The MCP registry entry, `ai.jevlin/supersearch`.
- The install guide for every other client.

# Jevlin SuperSearch

Web search for your coding agent, as a plugin that connects the hosted Jevlin MCP server.
One `search` asks several search engines at once and returns a single merged list, with
every result naming the engines that found it. `fetch` reads the pages a search returned.
There is nothing to download and nothing to run: the plugin carries the server's address
and a skill that tells the agent how to use it.

## Use it

Add the `jevlin` marketplace (`claude plugin marketplace add jevlinai/jevlin-go`), then
install `jevlin-supersearch` from it with the plugin command; the
[install guide](https://github.com/jevlinai/supersearch-plugin/blob/main/HOW_TO_INSTALL.md) has
the exact commands for each client. The first time the server is used, the client sends you to
[platform.jevlin.ai](https://platform.jevlin.ai) to sign in and pick the project to bill.
Then ask for current information, or name Jevlin in your request.

Clients that take a key in a header instead of a sign-in are set up by hand; the install
guide shows how. The plugin itself carries no key and no secret.

## Data

Each search goes to `https://mcp.jevlin.ai/mcp` under your own connection. The server
forwards it to the Jevlin search router and returns the router's answer. The MCP server
itself keeps no copy of your credential. Jevlin keeps the query, the results and the
feedback you send for 30 days on a project that keeps content, which is the default, and
only the engines asked, statuses, timings and cost on a project set to zero retention.
Searches are billed to the project you chose at sign-in; see the
[privacy policy](https://platform.jevlin.ai/privacy) and the
[terms](https://platform.jevlin.ai/terms).

## What is where

- `plugin.json`, `mcp.json`, `skills/`: the portable [Agent Plugins](https://agent-plugins.org)
  form, read by Codex and Cursor. `mcp.json` names only the server's address; the client
  discovers the sign-in from the server itself.
- `.claude-plugin/plugin.json`, `.mcp.json`: what Claude Code, claude.ai and Cowork read.
- `.cursor-plugin/plugin.json`: Cursor's own manifest.
- `.grok-plugin/plugin.json`: Grok Build's own manifest; it reads `.mcp.json` and `skills/` too.
- The listing icon, a 400 by 400 PNG that the directories show next to the name.

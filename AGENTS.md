# AGENTS.md — supersearch-plugin

Agent instructions for this repository. Read them before changing anything.

## What this is

The plugin, the Gemini CLI extension and the MCP Registry entry for **Jevlin SuperSearch**, the
hosted Jevlin search server at `https://mcp.jevlin.ai/mcp`. This repository holds manifests, one
skill and the install guide. The server itself is not here, and its code never comes here.

## This repository is public

Everything committed here is public, history included, and cannot be taken back by deleting it
later. Never add:

- keys or tokens of any kind, including "test" ones that work against a real service;
- internal hostnames, server or machine names, IP addresses or private endpoints;
- names of internal repositories, internal plans or pricing beyond "plans and prices are at
  jevlin.ai";
- customer names or customer data, unless the customer has given written permission;
- partner names, until there is an agreement or an admin has explicitly approved it.

Search engine names are fine, and needed: say which engines the service asks.

## Merging to `main` ships to users

The `jevlin` marketplace in `jevlinai/jevlin-go` installs `jevlin-supersearch` from this
repository's `main`. Whatever is merged reaches Claude Code and Codex users on their next
update. `main` is protected: change it only through a pull request with CI passing.

## The names are fixed

| What | Name |
|---|---|
| Plugin id (Claude Code, Codex) | `jevlin-supersearch` |
| Plugin id (Grok Build, Cursor: one product) | `jevlin`, the owner's decision of 2026-12-15, before either listing existed |
| Title shown to users | Jevlin SuperSearch |
| Skill | `search`, shown as `/jevlin-supersearch:search` |
| Gemini CLI extension | `jevlin-supersearch` |
| MCP Registry | `ai.jevlin/supersearch` |
| MCP server key in client configs | `jevlin` |

The brand is "Jevlin" and the term is "SuperSearch", with two capital S's. Do not rename
anything: a marketplace or registry name has no rename path, and a plugin rename breaks every
install. A rename is the owner's decision, never a side effect of another change.

## No marketplace catalog here

Do not add `.claude-plugin/marketplace.json` or `.agents/plugins/marketplace.json`. The `jevlin`
marketplace lives in `jevlinai/jevlin-go`, and a second catalog named `jevlin` collides with it on
every user's machine. `TestNoMarketplaceFiles` enforces this. The one catalog here is Cursor's
`.cursor-plugin/marketplace.json`, named `supersearch-plugin` (not `jevlin`): Cursor's publish
form takes a repository link and reads a plugin outside the root only through that file.
`TestCursorMarketplace` keeps its name and its single entry fixed. Any other catalog needs a
name that cannot collide, agreed with the owner first.

## Versions and releases

1. Every manifest carries one version. Bump all of them together (`TestOneVersion`) and add a
   `CHANGELOG.md` entry.
2. After the pull request merges, tag `vX.Y.Z` on `main`. Gemini's extension gallery reads tags.
3. Publishing `server.json` to the MCP Registry needs the domain key for `ai.jevlin`, which the
   owner holds. Do not run `mcp-publisher publish` yourself; ask for it.

## Two directories, two shapes of `mcp.json`

Anthropic's directory scans the plugin folder and refuses any server list that declares
`oauth` or anything beyond a remote server's `type` and `url`; the OpenAI plugin portal
requires the OAuth endpoints inside the ZIP it receives. So `plugins/jevlin-supersearch/mcp.json`
stays plain, the OpenAI auth block lives in `tools/openai/mcp.json`, and `sh tools/openai/zip.sh`
builds the portal ZIP with that file swapped in and the Claude Code and Cursor manifests
left out, since the portal counts every server file it finds as another server. The ZIP also
renames the package to `jevlin`, the owner's choice for OpenAI's directory, where the name is free;
the repository and every other store keep `jevlin-supersearch`. Never add the auth block to the plugin
folder; `TestPortableServerListIsPlain` enforces this. Clients that install from the
repository discover the sign-in from the server's own metadata.

## Checking a change

`go test ./tools/manifests/...` must pass. CI runs it on every pull request.

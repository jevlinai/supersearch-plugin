#!/bin/sh
# Builds the ZIP the OpenAI plugin portal takes: the plugin folder with
# tools/openai/mcp.json in place of its mcp.json, the package named "jevlin",
# and without the Claude Code, Cursor and Grok Build manifests. The repository copy carries no auth block because
# Anthropic's directory refuses one in another tool's server list; the portal
# requires the OAuth endpoints in the ZIP.
#
#   sh tools/openai/zip.sh [out-dir]      -> <out-dir>/jevlin-supersearch-<version>.zip
set -eu
repo=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
plugin="$repo/plugins/jevlin-supersearch"
out=${1:-"$repo/dist"}
version=$(sed -n 's/^  "version": "\(.*\)",$/\1/p' "$plugin/.claude-plugin/plugin.json")
[ -n "$version" ] || { echo "no version in .claude-plugin/plugin.json" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp -R "$plugin/." "$stage/"
cp "$repo/tools/openai/mcp.json" "$stage/mcp.json"
# On OpenAI's directory the package is named "jevlin". The repository keeps
# jevlin-supersearch because the jevlin marketplace in jevlin-go already
# holds a plugin named jevlin (the local CLI) and a package rename there
# breaks every install. The portable manifest's name is on its own line.
sed -i.bak 's/^  "name": "jevlin-supersearch",$/  "name": "jevlin",/' "$stage/plugin.json"
rm -f "$stage/plugin.json.bak"
grep -q '^  "name": "jevlin",$' "$stage/plugin.json" || { echo "package name rewrite failed" >&2; exit 1; }
# The other tools' copies of the same server would count as extra servers at
# the portal ("Plugin-level test_cases require exactly one MCP server"), and
# the portal reads none of them.
rm -rf "$stage/.mcp.json" "$stage/.claude-plugin" "$stage/.cursor-plugin" "$stage/.grok-plugin"
mkdir -p "$out"
zip="$out/jevlin-supersearch-$version.zip"
rm -f "$zip"
(cd "$stage" && zip -q -r -X "$zip" . -x ".DS_Store" -x "*/.DS_Store")
echo "$zip"

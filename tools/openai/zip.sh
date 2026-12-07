#!/bin/sh
# Builds the ZIP the OpenAI plugin portal takes: the plugin folder with
# tools/openai/mcp.json in place of its mcp.json. The repository copy carries
# no auth block because Anthropic's directory refuses one in another tool's
# server list; the portal requires the OAuth endpoints in the ZIP.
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
mkdir -p "$out"
zip="$out/jevlin-supersearch-$version.zip"
rm -f "$zip"
(cd "$stage" && zip -q -r -X "$zip" . -x ".DS_Store" -x "*/.DS_Store")
echo "$zip"

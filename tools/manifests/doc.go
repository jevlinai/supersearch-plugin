// Package manifests holds the tests that keep the distribution manifests
// honest: the wrapper plugin under plugins/, the marketplace files at the
// repository root, the Gemini CLI extension and the MCP registry entry.
// They all describe the same hosted server, so they must name the same
// endpoint and the same version, and none of them may carry a credential.
package manifests

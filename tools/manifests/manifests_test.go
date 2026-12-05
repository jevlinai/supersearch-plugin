package manifests_test

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	root     = "../.."
	endpoint = "https://mcp.jevlin.ai/mcp"
	plugin   = "plugins/jevlin"
	name     = "jevlin"
	skill    = "supersearch"
)

// Every JSON manifest the distribution ships, relative to the repository root.
var manifests = []string{
	plugin + "/plugin.json",
	plugin + "/mcp.json",
	plugin + "/.claude-plugin/plugin.json",
	plugin + "/.mcp.json",
	plugin + "/.cursor-plugin/plugin.json",
	".claude-plugin/marketplace.json",
	".agents/plugins/marketplace.json",
	"gemini-extension.json",
	"server.json",
}

func read(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) // #nosec G304 -- repository paths
	if err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return b
}

func object(t *testing.T, rel string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(read(t, rel), &m); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return m
}

// at walks a dotted path of object keys and array indices.
func at(t *testing.T, rel string, m any, path string) any {
	t.Helper()
	cur := m
	for _, p := range strings.Split(path, ".") {
		switch c := cur.(type) {
		case map[string]any:
			v, ok := c[p]
			if !ok {
				t.Fatalf("%s: no %q under %q", rel, p, path)
			}
			cur = v
		case []any:
			if p != "0" || len(c) == 0 {
				t.Fatalf("%s: %q: want a first element", rel, path)
			}
			cur = c[0]
		default:
			t.Fatalf("%s: %q: %T is not an object", rel, path, cur)
		}
	}
	return cur
}

func str(t *testing.T, rel string, m any, path string) string {
	t.Helper()
	s, ok := at(t, rel, m, path).(string)
	if !ok {
		t.Fatalf("%s: %q is not a string", rel, path)
	}
	return s
}

func TestManifestsParse(t *testing.T) {
	for _, rel := range manifests {
		object(t, rel)
	}
}

func TestOneVersion(t *testing.T) {
	versions := map[string]string{
		plugin + "/plugin.json":                "version",
		plugin + "/.claude-plugin/plugin.json": "version",
		plugin + "/.cursor-plugin/plugin.json": "version",
		".claude-plugin/marketplace.json":      "plugins.0.version",
		"gemini-extension.json":                "version",
		"server.json":                          "version",
	}
	semver := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	var want string
	for rel, path := range versions {
		got := str(t, rel, object(t, rel), path)
		if !semver.MatchString(got) {
			t.Errorf("%s: version %q is not X.Y.Z", rel, got)
		}
		if want == "" {
			want = got
		} else if got != want {
			t.Errorf("%s says version %q, another manifest says %q: bump them together", rel, got, want)
		}
	}
}

func TestOneEndpoint(t *testing.T) {
	urls := map[string]string{
		plugin + "/mcp.json":    "mcpServers.jevlin.url",
		plugin + "/.mcp.json":   "mcpServers.jevlin.url",
		"gemini-extension.json": "mcpServers.jevlin.httpUrl",
		"server.json":           "remotes.0.url",
	}
	for rel, path := range urls {
		if got := str(t, rel, object(t, rel), path); got != endpoint {
			t.Errorf("%s: %s = %q, want %q", rel, path, got, endpoint)
		}
	}
	types := map[string][2]string{
		plugin + "/mcp.json":  {"mcpServers.jevlin.type", "streamable-http"},
		plugin + "/.mcp.json": {"mcpServers.jevlin.type", "http"},
		"server.json":         {"remotes.0.type", "streamable-http"},
	}
	for rel, tv := range types {
		if got := str(t, rel, object(t, rel), tv[0]); got != tv[1] {
			t.Errorf("%s: %s = %q, want %q", rel, tv[0], got, tv[1])
		}
	}
}

// Every person who installs a plugin receives its files, so a manifest
// carries no header and nothing shaped like a credential. Keys reach the
// server by the client's own means (a sign-in, or a header the user sets).
func TestNoCredentialInManifests(t *testing.T) {
	keyShape := regexp.MustCompile(`sr-[A-Za-z0-9_-]{8,}|(?i)bearer\s+[A-Za-z0-9_.-]{8,}`)
	for _, rel := range manifests {
		b := read(t, rel)
		if bytes.Contains(b, []byte(`"headers"`)) {
			t.Errorf("%s declares headers; a plugin manifest carries none", rel)
		}
		if bytes.Contains(b, []byte(`"Authorization"`)) {
			t.Errorf("%s names an Authorization header", rel)
		}
		if m := keyShape.Find(b); m != nil {
			t.Errorf("%s holds something shaped like a credential", rel)
		}
	}
	for _, rel := range []string{plugin + "/README.md", plugin + "/skills/" + skill + "/SKILL.md", "GEMINI.md"} {
		if m := keyShape.Find(read(t, rel)); m != nil {
			t.Errorf("%s holds something shaped like a credential", rel)
		}
	}
}

func TestNames(t *testing.T) {
	portable := regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)
	for _, rel := range []string{plugin + "/plugin.json", plugin + "/.claude-plugin/plugin.json", plugin + "/.cursor-plugin/plugin.json", "gemini-extension.json"} {
		got := str(t, rel, object(t, rel), "name")
		if got != name || !portable.MatchString(got) || strings.Contains(got, "--") || strings.Contains(got, "..") {
			t.Errorf("%s: name %q, want %q", rel, got, name)
		}
	}
	for _, rel := range []string{".claude-plugin/marketplace.json", ".agents/plugins/marketplace.json"} {
		m := object(t, rel)
		if got := str(t, rel, m, "plugins.0.name"); got != name {
			t.Errorf("%s: entry name %q, want %q", rel, got, name)
		}
	}
	for _, rel := range []string{".claude-plugin/marketplace.json", ".agents/plugins/marketplace.json"} {
		if got := str(t, rel, object(t, rel), "name"); got != "jevlin" {
			t.Errorf("%s: marketplace name %q, want %q", rel, got, "jevlin")
		}
	}
	if got := str(t, ".claude-plugin/marketplace.json", object(t, ".claude-plugin/marketplace.json"), "plugins.0.source"); got != "./"+plugin {
		t.Errorf("claude marketplace source %q, want %q", got, "./"+plugin)
	}
	codex := object(t, ".agents/plugins/marketplace.json")
	if got := str(t, ".agents/plugins/marketplace.json", codex, "plugins.0.source.path"); got != "./"+plugin {
		t.Errorf("codex marketplace source path %q, want %q", got, "./"+plugin)
	}
	for _, p := range []string{"plugins.0.policy.installation", "plugins.0.policy.authentication", "plugins.0.category"} {
		str(t, ".agents/plugins/marketplace.json", codex, p)
	}
	if got := str(t, plugin+"/plugin.json", object(t, plugin+"/plugin.json"), "$schema"); got != "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json" {
		t.Errorf("portable plugin.json $schema = %q", got)
	}
	if got := str(t, plugin+"/mcp.json", object(t, plugin+"/mcp.json"), "$schema"); got != "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json" {
		t.Errorf("portable mcp.json $schema = %q", got)
	}
}

func TestRegistryEntry(t *testing.T) {
	m := object(t, "server.json")
	if got := str(t, "server.json", m, "name"); got != "ai.jevlin/"+name {
		t.Errorf("server.json name %q", got)
	}
	if d := str(t, "server.json", m, "description"); len(d) == 0 || len(d) > 100 {
		t.Errorf("server.json description is %d bytes; the registry allows 1..100", len(d))
	}
	if tl := str(t, "server.json", m, "title"); len(tl) == 0 || len(tl) > 100 {
		t.Errorf("server.json title is %d bytes; the registry allows 1..100", len(tl))
	}
	str(t, "server.json", m, "repository.url")
	str(t, "server.json", m, "repository.source")
}

func TestListingFiles(t *testing.T) {
	cfg, err := png.DecodeConfig(bytes.NewReader(read(t, plugin+"/icon.png")))
	if err != nil {
		t.Fatalf("icon.png: %v", err)
	}
	if cfg.Width != 400 || cfg.Height != 400 {
		t.Errorf("icon.png is %dx%d; the marketplaces want 400x400", cfg.Width, cfg.Height)
	}
	if got := str(t, plugin+"/.claude-plugin/plugin.json", object(t, plugin+"/.claude-plugin/plugin.json"), "icon"); got != "./icon.png" {
		t.Errorf("claude manifest icon %q", got)
	}
	read(t, plugin+"/LICENSE")

	// The directory shows the README as the listing and wants at least 40
	// words outside code blocks.
	readme := string(read(t, plugin+"/README.md"))
	var words int
	inCode := false
	for _, line := range strings.Split(readme, "\n") {
		if strings.HasPrefix(line, "```") {
			inCode = !inCode
			continue
		}
		if !inCode {
			words += len(strings.Fields(line))
		}
	}
	if words < 40 {
		t.Errorf("README has %d words outside code blocks; the directory wants 40", words)
	}

	skill := string(read(t, plugin+"/skills/"+skill+"/SKILL.md"))
	if !strings.HasPrefix(skill, "---\nname: "+skill+"\n") {
		t.Errorf("SKILL.md frontmatter does not start with name: %s", skill)
	}
	if !strings.Contains(skill, "description:") {
		t.Error("SKILL.md has no description")
	}
	// The Gemini context file carries the same rules as the skill.
	gemini := string(read(t, "GEMINI.md"))
	for _, rule := range []string{"session_id", "turn_end", "get_trace"} {
		if !strings.Contains(gemini, rule) {
			t.Errorf("GEMINI.md does not mention %s", rule)
		}
	}
	if got := str(t, "gemini-extension.json", object(t, "gemini-extension.json"), "contextFileName"); got != "GEMINI.md" {
		t.Errorf("gemini-extension.json contextFileName %q", got)
	}
}

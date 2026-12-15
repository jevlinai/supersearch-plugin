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
	plugin   = "plugins/jevlin-supersearch"
	name     = "jevlin-supersearch"
	grokName = "jevlin" // Grok Build and Cursor, one product: the owner chose the brand name there (2026-12-15)
	registry = "ai.jevlin/supersearch"
	skill    = "search"
)

// Every JSON manifest the distribution ships, relative to the repository root.
var manifests = []string{
	plugin + "/plugin.json",
	plugin + "/mcp.json",
	plugin + "/.claude-plugin/plugin.json",
	plugin + "/.mcp.json",
	plugin + "/.cursor-plugin/plugin.json",
	plugin + "/.grok-plugin/plugin.json",
	"gemini-extension.json",
	"server.json",
	"tools/openai/mcp.json",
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
		plugin + "/.grok-plugin/plugin.json":   "version",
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

// TestNames: every manifest carries the fixed plugin id, except the two Grok
// Build reads (.grok-plugin and .cursor-plugin, one product since Cursor
// became Grok Build), which carry the brand name "jevlin" by the owner's
// decision. The Claude Code, Codex, Gemini and registry names are live and
// have no rename path.
func TestNames(t *testing.T) {
	portable := regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)
	want := map[string]string{
		plugin + "/plugin.json":                name,
		plugin + "/.claude-plugin/plugin.json": name,
		"gemini-extension.json":                name,
		plugin + "/.cursor-plugin/plugin.json": grokName,
		plugin + "/.grok-plugin/plugin.json":   grokName,
	}
	for rel, w := range want {
		got := str(t, rel, object(t, rel), "name")
		if got != w || !portable.MatchString(got) || strings.Contains(got, "--") || strings.Contains(got, "..") {
			t.Errorf("%s: name %q, want %q", rel, got, w)
		}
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
	if got := str(t, "server.json", m, "name"); got != registry {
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

	body := string(read(t, plugin+"/skills/"+skill+"/SKILL.md"))
	if !strings.HasPrefix(body, "---\nname: "+skill+"\n") {
		t.Errorf("SKILL.md frontmatter does not start with name: %s", skill)
	}
	if !strings.Contains(body, "description:") {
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

// The marketplaces live in jevlin-go, where the Claude Code marketplace is
// already called "jevlin" and lists this plugin from here as a remote source.
// A marketplace file in this repository would be a second marketplace named
// "jevlin" once anyone adds both, and a user cannot register two with one
// name. So none may exist here.
func TestNoMarketplaceFiles(t *testing.T) {
	for _, rel := range []string{".claude-plugin/marketplace.json", ".agents/plugins/marketplace.json"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			t.Errorf("%s exists: the marketplace lives in jevlin-go, and a second one named jevlin would collide", rel)
		} else if !os.IsNotExist(err) {
			t.Errorf("%s: %v", rel, err)
		}
	}
}

// Anthropic's directory accepts another tool's server list only when each entry
// has the fields of a remote server, a public https address, no oauth and no
// ${...}. The OpenAI portal, on the other hand, requires the OAuth endpoints in
// the ZIP it receives, so those live in tools/openai/mcp.json and are swapped in
// by tools/openai/zip.sh when the ZIP is built.
func TestPortableServerListIsPlain(t *testing.T) {
	rel := plugin + "/mcp.json"
	servers, ok := at(t, rel, object(t, rel), "mcpServers").(map[string]any)
	if !ok {
		t.Fatalf("%s: mcpServers is not an object", rel)
	}
	for key, v := range servers {
		entry, ok := v.(map[string]any)
		if !ok {
			t.Fatalf("%s: %s is not an object", rel, key)
		}
		for field, val := range entry {
			if field != "type" && field != "url" {
				t.Errorf("%s: %s has %q; the directory refuses anything beyond type and url", rel, key, field)
			}
			if s, _ := val.(string); strings.Contains(s, "${") {
				t.Errorf("%s: %s.%s = %q contains ${", rel, key, field, s)
			}
		}
		if u := str(t, rel, entry, "url"); !strings.HasPrefix(u, "https://") {
			t.Errorf("%s: %s.url %q is not https", rel, key, u)
		}
	}
	if strings.Contains(strings.ToLower(string(read(t, rel))), "oauth") {
		t.Errorf("%s mentions oauth; keep the auth block in tools/openai/mcp.json", rel)
	}
}

func TestOpenAIOverlay(t *testing.T) {
	const rel = "tools/openai/mcp.json"
	m := object(t, rel)
	if got := str(t, rel, m, "mcpServers.jevlin.url"); got != endpoint {
		t.Errorf("%s: url %q, want %q", rel, got, endpoint)
	}
	if got := str(t, rel, m, "mcpServers.jevlin.type"); got != "streamable-http" {
		t.Errorf("%s: type %q", rel, got)
	}
	ext, ok := at(t, rel, m, "mcpServers.jevlin.extensions").(map[string]any)
	if !ok {
		t.Fatalf("%s: extensions is not an object", rel)
	}
	oa, ok := ext["com.openai"].(map[string]any)
	if !ok {
		t.Fatalf("%s: extensions has no com.openai object", rel)
	}
	if got := str(t, rel, oa, "auth.type"); got != "oauth" {
		t.Errorf("%s: auth.type %q", rel, got)
	}
	if got := str(t, rel, oa, "auth.client.mode"); got != "dcr" {
		t.Errorf("%s: auth.client.mode %q", rel, got)
	}
	// The portal's auth schema puts registrationUrl beside the endpoints and
	// allows only mode inside client for dcr; a registrationUrl inside client
	// made the server entry invalid, and the portal then counted no server.
	if client, _ := at(t, rel, oa, "auth.client").(map[string]any); len(client) != 1 {
		t.Errorf("%s: auth.client has keys %v; for dcr it holds only mode", rel, client)
	}
	for _, p := range []string{"auth.authorizationUrl", "auth.tokenUrl", "auth.registrationUrl"} {
		if u := str(t, rel, oa, p); !strings.HasPrefix(u, "https://platform.jevlin.ai/") {
			t.Errorf("%s: %s = %q; the authorization server is platform.jevlin.ai", rel, p, u)
		}
	}
	if strings.Contains(string(read(t, rel)), "clientSecret") {
		t.Errorf("%s carries a client secret; the portal rejects it and the repository is public", rel)
	}
	// Everything but the auth block is the repository's mcp.json.
	plain := object(t, plugin+"/mcp.json")
	if str(t, rel, m, "$schema") != str(t, plugin+"/mcp.json", plain, "$schema") {
		t.Errorf("%s: $schema differs from the plugin's mcp.json", rel)
	}
}

// The OpenAI plugin portal's limits on the listing fields it reads from the
// portable plugin.json. A ZIP that breaks one is refused at upload.
func TestOpenAIListingLimits(t *testing.T) {
	rel := plugin + "/plugin.json"
	m := object(t, rel)
	ext, ok := at(t, rel, m, "extensions").(map[string]any)
	if !ok {
		t.Fatalf("%s: extensions is not an object", rel)
	}
	oa, ok := ext["com.openai"].(map[string]any)
	if !ok {
		t.Fatalf("%s: extensions has no com.openai object", rel)
	}
	limits := map[string]int{
		"interface.displayName":      30,
		"interface.shortDescription": 30,
		"interface.longDescription":  4000,
		"interface.developerName":    80,
	}
	for path, max := range limits {
		if s := str(t, rel, oa, path); len([]rune(s)) == 0 || len([]rune(s)) > max {
			t.Errorf("%s: %s is %d characters; the portal allows 1..%d", rel, path, len([]rune(s)), max)
		}
	}
	for _, path := range []string{"interface.websiteURL", "interface.supportURL", "interface.privacyPolicyURL", "interface.termsOfServiceURL"} {
		if u := str(t, rel, oa, path); !strings.HasPrefix(u, "https://") {
			t.Errorf("%s: %s = %q is not https", rel, path, u)
		}
	}
	caps, ok := at(t, rel, oa, "interface.capabilities").([]any)
	if !ok || len(caps) == 0 || len(caps) > 20 {
		t.Fatalf("%s: interface.capabilities wants 1..20 entries, Codex requires it", rel)
	}
	for i, c := range caps {
		if s, _ := c.(string); len([]rune(s)) == 0 || len([]rune(s)) > 120 {
			t.Errorf("%s: capabilities[%d] is %d characters; the portal allows 1..120", rel, i, len([]rune(s)))
		}
	}
	prompts, ok := at(t, rel, oa, "interface.defaultPrompt").([]any)
	if !ok || len(prompts) > 3 {
		t.Fatalf("%s: interface.defaultPrompt wants up to 3 entries", rel)
	}
	seen := map[string]bool{}
	for i, p := range prompts {
		s, _ := p.(string)
		if len([]rune(s)) == 0 || len([]rune(s)) > 128 || seen[s] || strings.Contains(s, "@") {
			t.Errorf("%s: defaultPrompt[%d] %q: 1..128 characters, unique, no @mention", rel, i, s)
		}
		seen[s] = true
	}
	if pos, _ := at(t, rel, oa, "review.test_cases.positive").([]any); len(pos) != 5 {
		t.Errorf("%s: review.test_cases.positive has %d cases; the portal wants exactly 5", rel, len(pos))
	}
	if neg, _ := at(t, rel, oa, "review.test_cases.negative").([]any); len(neg) != 3 {
		t.Errorf("%s: review.test_cases.negative has %d cases; the portal wants exactly 3", rel, len(neg))
	}
	// The portal's Codex overlay validator reads tools_triggered as one string
	// ("search, fetch"), not a list; a list is refused at upload.
	if pos, _ := at(t, rel, oa, "review.test_cases.positive").([]any); pos != nil {
		for i, c := range pos {
			m, _ := c.(map[string]any)
			if _, ok := m["tools_triggered"].(string); !ok {
				t.Errorf("%s: review.test_cases.positive[%d].tools_triggered must be a string", rel, i)
			}
		}
	}
	if rv, ok := at(t, rel, oa, "review").(map[string]any); ok {
		if u, ok := rv["demo_recording_url"].(string); ok && !strings.HasPrefix(u, "https://") {
			t.Errorf("%s: review.demo_recording_url %q is not https", rel, u)
		}
	}
	str(t, rel, oa, "publication.release_notes")
}

// TestGrokCatalogEntry: the entry for xai-org/plugin-marketplace points at
// this repository and folder, pins a full commit, and keeps keywords and
// domains brand-scoped, as that marketplace's CONTRIBUTING.md requires.
func TestGrokCatalogEntry(t *testing.T) {
	const rel = "tools/grok/marketplace-entry.json"
	e := object(t, rel)
	if got := str(t, rel, e, "name"); got != grokName {
		t.Errorf("%s: name %q, want %q", rel, got, grokName)
	}
	if got := str(t, rel, e, "source.source"); got != "url" {
		t.Errorf("%s: source.source %q", rel, got)
	}
	if got := str(t, rel, e, "source.url"); got != "https://github.com/jevlinai/supersearch-plugin.git" {
		t.Errorf("%s: source.url %q", rel, got)
	}
	if got := str(t, rel, e, "source.path"); got != plugin {
		t.Errorf("%s: source.path %q, want %q", rel, got, plugin)
	}
	if got := str(t, rel, e, "source.sha"); !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(got) {
		t.Errorf("%s: source.sha %q is not a full lowercase commit", rel, got)
	}
	for _, p := range []string{"keywords", "domains"} {
		list, _ := at(t, rel, e, p).([]any)
		if len(list) == 0 {
			t.Errorf("%s: %s is empty", rel, p)
		}
		for _, v := range list {
			if l := strings.ToLower(v.(string)); !strings.Contains(l, "jevlin") && !strings.Contains(l, "supersearch") {
				t.Errorf("%s: %s %q is not brand-scoped", rel, p, v)
			}
		}
	}
	grok := object(t, plugin+"/.grok-plugin/plugin.json")
	if got := str(t, plugin+"/.grok-plugin/plugin.json", grok, "logo"); got != "icon.png" {
		t.Errorf(".grok-plugin/plugin.json: logo %q, want icon.png", got)
	}
}

// TestCursorMarketplace: Cursor's publish form takes a repository link and
// reads a plugin outside the root only through .cursor-plugin/marketplace.json.
// That catalog may never be called "jevlin" (see TestNoMarketplaceFiles), and
// its one entry must point at the plugin folder, whose Cursor manifest names
// the committed icon as its logo.
func TestCursorMarketplace(t *testing.T) {
	const rel = ".cursor-plugin/marketplace.json"
	m := object(t, rel)
	if got := str(t, rel, m, "name"); got != "supersearch-plugin" {
		t.Errorf("%s: name %q, want supersearch-plugin", rel, got)
	}
	str(t, rel, m, "owner.name")
	list, _ := at(t, rel, m, "plugins").([]any)
	if len(list) != 1 {
		t.Fatalf("%s: %d plugins, want 1", rel, len(list))
	}
	e, _ := list[0].(map[string]any)
	if got := str(t, rel, e, "name"); got != grokName {
		t.Errorf("%s: plugins[0].name %q, want %q", rel, got, grokName)
	}
	src := str(t, rel, e, "source")
	if filepath.ToSlash(filepath.Clean(src)) != plugin {
		t.Errorf("%s: plugins[0].source %q does not point at %s", rel, src, plugin)
	}
	cursor := object(t, plugin+"/.cursor-plugin/plugin.json")
	if got := str(t, plugin+"/.cursor-plugin/plugin.json", cursor, "logo"); got != "icon.png" {
		t.Errorf(".cursor-plugin/plugin.json: logo %q, want icon.png", got)
	}
}

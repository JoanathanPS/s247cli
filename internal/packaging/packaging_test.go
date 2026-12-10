// Package packaging holds tests only. They keep plugin.json, the npm wrapper and
// .goreleaser.yaml in step with the repository.
package packaging

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const (
	schemaURL = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json"
	extNS     = "io.github.joanathanps.s247cli"
)

func root(t *testing.T) string {
	t.Helper()
	r, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func readJSON(t *testing.T, rel string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(readFile(t, rel)), &m); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return m
}

func strList(t *testing.T, v any) []string {
	t.Helper()
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("want a list, got %T", v)
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		s, ok := e.(string)
		if !ok {
			t.Fatalf("want a string, got %T", e)
		}
		out = append(out, s)
	}
	return out
}

// Mirrors the rules of the published Agent Plugins 1.0.0 schema (it has no extra
// top-level keys, so skills and the MCP entry live under "extensions").
func TestPluginManifestMatchesSchema(t *testing.T) {
	m := readJSON(t, "plugin.json")
	allowed := map[string]bool{"$schema": true, "name": true, "version": true, "description": true,
		"author": true, "homepage": true, "repository": true, "license": true, "keywords": true, "extensions": true}
	for k := range m {
		if !allowed[k] {
			t.Errorf("plugin.json: %q is not allowed by the schema", k)
		}
	}
	if m["$schema"] != schemaURL {
		t.Errorf("$schema = %v", m["$schema"])
	}
	name, _ := m["name"].(string)
	if len(name) == 0 || len(name) > 64 || strings.Contains(name, "--") || strings.Contains(name, "..") ||
		!regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`).MatchString(name) {
		t.Errorf("bad name %q", name)
	}
	for _, k := range []string{"version", "description", "homepage", "repository", "license"} {
		if s, _ := m[k].(string); s == "" {
			t.Errorf("plugin.json: %s is empty", k)
		}
	}
	if m["repository"] != "https://github.com/JoanathanPS/s247cli" {
		t.Errorf("repository = %v", m["repository"])
	}
	if _, ok := m["extensions"].(map[string]any)[extNS].(map[string]any); !ok {
		t.Errorf("extensions.%s missing", extNS)
	}
}

func TestPluginListsEverySkillAndGuide(t *testing.T) {
	m := readJSON(t, "plugin.json")
	ext := m["extensions"].(map[string]any)[extNS].(map[string]any)
	skills := strList(t, ext["skills"])
	guides := strList(t, ext["guides"])

	for _, p := range append(append([]string{}, skills...), guides...) {
		if filepath.IsAbs(p) || strings.Contains(p, "..") || strings.Contains(p, `\`) {
			t.Errorf("%q must be a relative slash path", p)
			continue
		}
		if _, err := os.Stat(filepath.Join(root(t), filepath.FromSlash(p))); err != nil {
			t.Errorf("listed file missing: %s", p)
		}
	}

	wantSkills := []string{"SKILL.md"}
	dirs, err := filepath.Glob(filepath.Join(root(t), "skills", "*", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		rel, _ := filepath.Rel(root(t), d)
		wantSkills = append(wantSkills, filepath.ToSlash(rel))
	}
	var wantGuides []string
	files, _ := filepath.Glob(filepath.Join(root(t), "agents", "*.md"))
	for _, f := range files {
		if filepath.Base(f) == "README.md" {
			continue
		}
		rel, _ := filepath.Rel(root(t), f)
		wantGuides = append(wantGuides, filepath.ToSlash(rel))
	}
	same := func(kind string, got, want []string) {
		sort.Strings(got)
		sort.Strings(want)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("plugin.json %s differ from the repo:\n got %v\nwant %v", kind, got, want)
		}
	}
	same("skills", skills, wantSkills)
	same("guides", guides, wantGuides)
}

func TestPluginMCPAndInstall(t *testing.T) {
	m := readJSON(t, "plugin.json")
	ext := m["extensions"].(map[string]any)[extNS].(map[string]any)
	srv := ext["mcpServers"].(map[string]any)["s247cli"].(map[string]any)
	if srv["command"] != "s247cli" || strings.Join(strList(t, srv["args"]), " ") != "mcp" {
		t.Errorf("mcp server entry = %v", srv)
	}
	inst := ext["binary"].(map[string]any)["install"].(map[string]any)
	if !strings.Contains(inst["unix"].(string), "scripts/install.sh") || !strings.Contains(inst["windows"].(string), "scripts/install.ps1") {
		t.Errorf("install commands do not point at the install scripts: %v", inst)
	}
	for _, f := range []string{"scripts/install.sh", "scripts/install.ps1"} {
		if _, err := os.Stat(filepath.Join(root(t), filepath.FromSlash(f))); err != nil {
			t.Error(err)
		}
	}
}

// plugin.json has no hidden version of its own: it follows the newest released
// heading in CHANGELOG.md, and the npm package follows plugin.json.
func TestVersionsInSync(t *testing.T) {
	plugin := readJSON(t, "plugin.json")["version"].(string)
	pkg := readJSON(t, "npm/s247cli/package.json")
	if pkg["version"] != plugin {
		t.Errorf("npm package version %v != plugin.json version %s", pkg["version"], plugin)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(plugin) {
		t.Errorf("version %q is not x.y.z", plugin)
	}
	if m := regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`).FindStringSubmatch(readFile(t, "CHANGELOG.md")); m != nil && m[1] != plugin {
		t.Errorf("CHANGELOG newest release %s != plugin.json version %s", m[1], plugin)
	}
	if pkg["license"] != readJSON(t, "plugin.json")["license"] {
		t.Errorf("npm and plugin.json licenses differ")
	}
}

// An accidental npm publish must fail until the release step removes the guard.
func TestNPMPackageIsGuarded(t *testing.T) {
	pkg := readJSON(t, "npm/s247cli/package.json")
	if pkg["private"] != true {
		t.Error(`npm/s247cli/package.json must keep "private": true until the approved release`)
	}
	scripts, _ := pkg["scripts"].(map[string]any)
	if s, _ := scripts["prepublishOnly"].(string); !strings.Contains(s, "process.exit(1)") {
		t.Error("npm/s247cli/package.json must keep a failing prepublishOnly guard until the approved release")
	}
	if pkg["name"] != "s247cli" {
		t.Errorf("name = %v", pkg["name"])
	}
}

func jsConst(t *testing.T, js, name string) string {
	t.Helper()
	m := regexp.MustCompile(`const ` + name + ` = '([^']*)'`).FindStringSubmatch(js)
	if m == nil {
		t.Fatalf("platforms.js: const %s not found", name)
	}
	return m[1]
}

func TestNPMWrapperMatchesGoreleaser(t *testing.T) {
	gr := readFile(t, ".goreleaser.yaml")
	js := readFile(t, "npm/s247cli/lib/platforms.js")

	nt := regexp.MustCompile(`(?m)^\s*name_template: "(\{\{ \.ProjectName \}\}_\{\{ \.Version \}\}_\{\{ \.Os \}\}_\{\{ \.Arch \}\})"`).FindStringSubmatch(gr)
	if nt == nil {
		t.Fatal(".goreleaser.yaml: archive name_template not in the expected form")
	}
	want := strings.NewReplacer("{{ .ProjectName }}", "s247cli", "{{ .Version }}", "{version}", "{{ .Os }}", "{os}", "{{ .Arch }}", "{arch}").Replace(nt[1])
	if got := jsConst(t, js, "ARCHIVE_TEMPLATE"); got != want {
		t.Errorf("ARCHIVE_TEMPLATE %q != goreleaser %q", got, want)
	}

	if got := jsConst(t, js, "URL_TEMPLATE"); got != "https://github.com/JoanathanPS/s247cli/releases/download/v{version}/{file}" {
		t.Errorf("URL_TEMPLATE = %q (release tags are v<version> on JoanathanPS/s247cli)", got)
	}
	cs := regexp.MustCompile(`(?m)^\s*name_template: (checksums\.txt)\s*$`).FindStringSubmatch(gr)
	if cs == nil || jsConst(t, js, "CHECKSUMS_FILE") != cs[1] {
		t.Errorf("CHECKSUMS_FILE does not match goreleaser checksum name_template")
	}
	if !strings.Contains(gr, "algorithm: sha256") {
		t.Error("goreleaser checksums are no longer sha256; the wrapper verifies sha256")
	}

	// Archive format per OS and the os/arch pairs must be ones goreleaser builds.
	goos := listAfter(t, gr, "goos")
	goarch := listAfter(t, gr, "goarch")
	if !regexp.MustCompile(`goos: windows\s+formats: \[zip\]`).MatchString(gr) {
		t.Error("goreleaser no longer zips windows archives")
	}
	entries := regexp.MustCompile(`'[a-z0-9]+-[a-z0-9]+': \{os: '(\w+)', arch: '(\w+)', ext: '([\w.]+)', binary: '([\w.]+)'\}`).FindAllStringSubmatch(js, -1)
	if len(entries) == 0 {
		t.Fatal("no platform entries found in platforms.js")
	}
	seen := map[string]bool{}
	for _, e := range entries {
		osName, arch, ext, bin := e[1], e[2], e[3], e[4]
		seen[osName+"/"+arch] = true
		if !contains(goos, osName) || !contains(goarch, arch) {
			t.Errorf("%s/%s is not built by goreleaser", osName, arch)
		}
		wantExt, wantBin := "tar.gz", "s247cli"
		if osName == "windows" {
			wantExt, wantBin = "zip", "s247cli.exe"
		}
		if ext != wantExt || bin != wantBin {
			t.Errorf("%s/%s: ext %s binary %s, want %s %s", osName, arch, ext, bin, wantExt, wantBin)
		}
	}
	if len(seen) != len(goos)*len(goarch) {
		t.Errorf("platforms.js covers %d of %d goreleaser targets", len(seen), len(goos)*len(goarch))
	}
}

func listAfter(t *testing.T, yaml, key string) []string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^\s*` + key + `: \[([^\]]*)\]`).FindStringSubmatch(yaml)
	if m == nil {
		t.Fatalf("goreleaser: no %s list", key)
	}
	var out []string
	for _, s := range strings.Split(m[1], ",") {
		out = append(out, strings.TrimSpace(s))
	}
	return out
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

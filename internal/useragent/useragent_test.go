package useragent

import (
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	if got := build("0.1.0", "windows", "amd64", ""); got != "s247cli/0.1.0 (windows/amd64)" {
		t.Errorf("no agent: %q", got)
	}
	if got := build("0.1.0", "windows", "amd64", "claude-code"); got != "s247cli/0.1.0 (windows/amd64) ai-agent claude-code" {
		t.Errorf("agent: %q", got)
	}
	if got := Build("dev", ""); !strings.HasPrefix(got, "s247cli/dev (") {
		t.Errorf("Build: %q", got)
	}
}

func TestAgentNameOverride(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if got := AgentName(env(nil), "claude-code"); got != "claude-code" {
		t.Errorf("detected: %q", got)
	}
	if got := AgentName(env(map[string]string{EnvName: "My Bot"}), "claude-code"); got != "my-bot" {
		t.Errorf("override: %q", got)
	}
	if got := AgentName(env(map[string]string{EnvName: "My Bot"}), ""); got != "my-bot" {
		t.Errorf("override without detection: %q", got)
	}
	if got := AgentName(env(map[string]string{EnvName: "!!!"}), "codex"); got != "codex" {
		t.Errorf("junk override falls back: %q", got)
	}
	if got := AgentName(env(nil), ""); got != "" {
		t.Errorf("none: %q", got)
	}
}

func TestSanitizeHostile(t *testing.T) {
	long := strings.Repeat("a", 500)
	cases := map[string]string{
		"Claude Code":             "claude-code",
		"evil\r\nX-Injected: 1":   "evil-x-injected-1",
		"  spaces  ":              "spaces",
		"a/b;c(d)":                "a-b-c-d",
		"--x--":                   "x",
		"ünï":                     "n",
		"\x00\x1f":                "",
		"":                        "",
		long:                      strings.Repeat("a", MaxAgentLen),
		strings.Repeat("a-", 100): strings.TrimRight(strings.Repeat("a-", MaxAgentLen/2), "-"),
	}
	for in, want := range cases {
		got := Sanitize(in)
		if got != want {
			t.Errorf("Sanitize(%q) = %q, want %q", in, got, want)
		}
		if strings.ContainsAny(got, "\r\n \x00") || len(got) > MaxAgentLen {
			t.Errorf("unsafe output %q", got)
		}
	}
}

func TestBuildHostileInputs(t *testing.T) {
	got := build("1.0\r\nX: y", "linux", "arm64", "bad agent\r\nHost: x")
	if strings.ContainsAny(got, "\r\n") {
		t.Errorf("control chars in %q", got)
	}
	if !strings.HasSuffix(got, " ai-agent bad-agent-host-x") {
		t.Errorf("got %q", got)
	}
}

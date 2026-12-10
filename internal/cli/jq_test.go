package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestJQSimplePath(t *testing.T) {
	h := t8Harness(t)
	h.mustRun("tags", "list", "--jq", ".meta.count")
	if got := strings.TrimSpace(h.stdout.String()); got != "2" {
		t.Fatalf("want 2, got %q", got)
	}
	if strings.Contains(h.stdout.String(), `"data"`) {
		t.Errorf("envelope leaked: %q", h.stdout.String())
	}
}

func TestJQSeveralValues(t *testing.T) {
	h := t8Harness(t)
	h.mustRun("tags", "list", "--jq", ".data[] | .name")
	lines := strings.Split(strings.TrimSpace(h.stdout.String()), "\n")
	n := len(h.list("tags", "list"))
	if len(lines) != n || n < 2 {
		t.Fatalf("want %d lines, got %d: %q", n, len(lines), h.stdout.String())
	}
	for _, l := range lines {
		var s string
		if err := json.Unmarshal([]byte(l), &s); err != nil {
			t.Errorf("line %q is not a JSON string", l)
		}
	}
	h.mustRun("tags", "list", "--jq", ".data[0].name", "--jq-raw")
	if strings.HasPrefix(h.stdout.String(), `"`) {
		t.Errorf("--jq-raw kept quotes: %q", h.stdout.String())
	}
}

func TestJQInvalidExpressionBeforeNetwork(t *testing.T) {
	h := t8Harness(t)
	if code := h.run("tags", "list", "--jq", ".data[ |"); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	var e struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(h.stderr.Bytes(), &e); err != nil || e.Error.Code != "bad_jq" {
		t.Errorf("stderr %q", h.stderr.String())
	}
	if len(h.requests()) != 0 {
		t.Errorf("made %d API requests", len(h.requests()))
	}
	if h.stdout.Len() != 0 {
		t.Errorf("stdout not empty: %q", h.stdout.String())
	}
}

func TestJQRuntimeError(t *testing.T) {
	h := t8Harness(t)
	if code := h.run("tags", "list", "--jq", ".data | keys | .[0] | error(\"boom\")"); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(h.stderr.String(), `"code":"jq_error"`) || !strings.Contains(h.stderr.String(), "boom") {
		t.Errorf("stderr %q", h.stderr.String())
	}
	if h.stdout.Len() != 0 {
		t.Errorf("stdout not empty: %q", h.stdout.String())
	}
}

func TestJQOutputFormatRules(t *testing.T) {
	h := t8Harness(t)
	for _, f := range []string{"yaml", "table"} {
		if code := h.run("tags", "list", "-o", f, "--jq", ".data"); code != 2 {
			t.Errorf("-o %s: exit %d, want 2", f, code)
		}
	}
	if code := h.run("tags", "list", "-o", "json", "--jq", ".meta.count"); code != 0 {
		t.Errorf("-o json: exit %d: %s", code, h.stderr.String())
	}
	// A default (terminal table, S247_OUTPUT) is forced to JSON.
	h.tty = true
	h.env["S247_AGENT"] = "0"
	if code := h.run("tags", "list", "--jq", ".meta.count"); code != 0 {
		t.Fatalf("tty default: exit %d: %s", code, h.stderr.String())
	}
	if !json.Valid(h.stdout.Bytes()) {
		t.Errorf("not JSON: %q", h.stdout.String())
	}
	h.tty = false
	h.env["S247_OUTPUT"] = "table"
	if code := h.run("tags", "list", "--jq", ".meta.count"); code != 0 {
		t.Fatalf("S247_OUTPUT=table: exit %d: %s", code, h.stderr.String())
	}
}

func TestJQExcludedCommands(t *testing.T) {
	h := t8Harness(t)
	for _, args := range [][]string{{"mcp"}, {"watch"}, {"completion", "bash"}} {
		if code := h.run(append(args, "--jq", ".")...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if code := h.run("tags", "list", "--jq-raw"); code != 2 {
		t.Errorf("--jq-raw alone: exit %d, want 2", code)
	}
}

func TestJQDoesNotFilterStderrErrors(t *testing.T) {
	h := t8Harness(t)
	if code := h.run("tags", "get", "999", "--jq", ".data.name"); code != 4 {
		t.Fatalf("exit %d, want 4: %s", code, h.stderr.String())
	}
	var e struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(h.stderr.Bytes(), &e); err != nil || e.Error.Code != "not_found" {
		t.Errorf("stderr should keep the error shape: %q", h.stderr.String())
	}
	if h.stdout.Len() != 0 {
		t.Errorf("stdout not empty: %q", h.stdout.String())
	}
}

func TestJQSchemaAndHidesEnv(t *testing.T) {
	h := t8Harness(t)
	h.mustRun("schema", "--jq", ".data.name")
	if strings.TrimSpace(h.stdout.String()) != `"s247cli"` {
		t.Errorf("schema: %q", h.stdout.String())
	}
	h.env["S247_SECRET_PROBE"] = "hunter2"
	h.mustRun("version", "--jq", "env | length, ($ENV | length)")
	if strings.TrimSpace(h.stdout.String()) != "0\n0" {
		t.Errorf("env visible to jq: %q", h.stdout.String())
	}
}

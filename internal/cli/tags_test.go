package cli

import (
	"strings"
	"testing"
)

func TestTagsList(t *testing.T) {
	h := t8Harness(t)
	l := h.list("tags", "list")
	if len(l) != 2 {
		t.Fatalf("want 2 tags, got %v", l)
	}
	if l[0]["id"] != "113770000041271035" || l[0]["name"] != "Database_Tags" || l[0]["value"] != "MySQL" || l[0]["type"] != "user" {
		t.Errorf("first %v", l[0])
	}
	if l[1]["type"] != "aws" {
		t.Errorf("second %v", l[1])
	}
	if _, has := l[0]["tag_color"]; has || strings.Contains(h.stdout.String(), "#4895A8") {
		t.Error("colour should be left out of compact output")
	}
	if h.meta()["count"] != 2.0 || accept(h) != v20 || h.lastReq().URL != "/tags" {
		t.Errorf("meta %v req %+v", h.meta(), h.lastReq())
	}
}

func TestTagsListFilters(t *testing.T) {
	h := t8Harness(t)
	if l := h.list("tags", "list", "--name", "DATABASE"); len(l) != 1 {
		t.Errorf("--name: %v", l)
	}
	if l := h.list("tags", "list", "--type", "aws"); len(l) != 1 || l[0]["name"] != "aws:env" {
		t.Errorf("--type aws: %v", l)
	}
	checkEmpty(t, h, "tags", "list", "--name", "nothing-matches")
	checkLimit(t, h, "tags", "list")
	h.mustRun("tags", "list", "--full")
	if !strings.Contains(h.stdout.String(), "tag_color") {
		t.Error("--full should keep the API records")
	}
	checkTable(t, h, "tags", "list")
	if code := h.run("tags", "list", "--type", "other"); code != 2 {
		t.Errorf("bad --type: exit %d", code)
	}
}

func TestTagsGetAndMonitors(t *testing.T) {
	h := t8Harness(t)
	d := h.object("tags", "get", "113770000041271035")
	if d["name"] != "Database" || d["type"] != "user" {
		t.Errorf("%v", d)
	}
	m := h.object("tags", "monitors", "113770000041271035")
	ids, _ := m["monitor_ids"].([]any)
	if m["name"] != "Database" || len(ids) != 2 || ids[0] != "113770000041271075" {
		t.Errorf("%v", m)
	}
	if h.lastReq().URL != "/tags/113770000041271035/monitors" {
		t.Errorf("req %+v", h.lastReq())
	}
	h.mustRun("tags", "get", "113770000041271035", "--full")
	if !strings.Contains(h.stdout.String(), "tag_color") {
		t.Error("--full should print the record")
	}
	checkTable(t, h, "tags", "get", "113770000041271035")
	checkNotFound(t, h, "tags", "get", "999")
	checkNotFound(t, h, "tags", "monitors", "999")
	checkBadIDs(t, h, "tags", "get")
	checkBadIDs(t, h, "tags", "monitors")
}

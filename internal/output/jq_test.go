package output

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestJQRunLimits(t *testing.T) {
	j, err := CompileJQ("repeat(1)")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err = j.Run(nil, &buf)
	var e *Error
	ok := errors.As(err, &e)
	if !ok || e.Code != "jq_error" || e.Exit != ExitUsage {
		t.Fatalf("got %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("partial output written: %d bytes", buf.Len())
	}
}

func TestCompileJQBad(t *testing.T) {
	_, err := CompileJQ(".data[")
	var e *Error
	ok := errors.As(err, &e)
	if !ok || e.Code != "bad_jq" || e.Exit != ExitUsage {
		t.Fatalf("got %v", err)
	}
	if _, err := CompileJQ("$nope"); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("undefined variable not caught: %v", err)
	}
}

func TestRendererJQ(t *testing.T) {
	j, _ := CompileJQ(".data[] | select(.s==\"down\") | .n")
	var out bytes.Buffer
	r := &Renderer{Format: JSON, Out: &out, JQ: j}
	err := r.Write([]map[string]any{{"n": "a", "s": "up"}, {"n": "b", "s": "down"}, {"n": "c", "s": "down"}}, &Meta{Count: 3})
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != "\"b\"\n\"c\"\n" {
		t.Errorf("got %q", out.String())
	}
}

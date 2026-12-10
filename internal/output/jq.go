package output

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/itchyny/gojq"
)

// Guards against pathological expressions such as `repeat(.)` or
// `[range(1e9)]`: a wall-clock limit and a cap on what one run may print.
const (
	jqTimeout   = 10 * time.Second
	jqMaxValues = 100000
	jqMaxBytes  = 32 << 20
)

// JQ is a compiled --jq expression.
type JQ struct {
	expr string
	code *gojq.Code
	// Raw prints top-level strings without JSON quoting (--jq-raw).
	Raw bool
}

// CompileJQ parses and compiles expr. A bad expression is a usage error with
// code bad_jq. The environment is hidden from the expression, so `env` and
// `$ENV` cannot read secrets such as S247_ACCESS_TOKEN.
func CompileJQ(expr string) (*JQ, error) {
	q, err := gojq.Parse(expr)
	if err != nil {
		return nil, badJQ("invalid --jq expression: %v", err)
	}
	code, err := gojq.Compile(q, gojq.WithEnvironLoader(func() []string { return nil }))
	if err != nil {
		return nil, badJQ("invalid --jq expression: %v", err)
	}
	return &JQ{expr: expr, code: code}, nil
}

func badJQ(format string, args ...any) *Error {
	return &Error{Code: "bad_jq", Message: fmt.Sprintf(format, args...), Exit: ExitUsage,
		Hint: `quote the expression, e.g. --jq '.data[] | .name'; jq syntax: https://jqlang.org/manual/`}
}

// Run applies the expression to doc (plain JSON values) and writes each
// result on its own line, compact like `jq -c`.
func (j *JQ) Run(doc any, w io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), jqTimeout)
	defer cancel()
	var buf bytes.Buffer
	n := 0
	iter := j.code.RunWithContext(ctx, doc)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, isErr := v.(error); isErr {
			var halt *gojq.HaltError
			if errors.As(err, &halt) && halt.ExitCode() == 0 {
				break
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return jqRuntime("--jq expression ran longer than %s and was stopped", jqTimeout)
			}
			return jqRuntime("--jq runtime error: %v", err)
		}
		n++
		if n > jqMaxValues {
			return jqRuntime("--jq expression produced more than %d values; narrow it", jqMaxValues)
		}
		if s, isStr := v.(string); isStr && j.Raw {
			buf.WriteString(s)
			buf.WriteByte('\n')
		} else {
			b, err := Marshal(v, false)
			if err != nil {
				return jqRuntime("--jq result cannot be encoded as JSON: %v", err)
			}
			buf.Write(b)
			buf.WriteByte('\n')
		}
		if buf.Len() > jqMaxBytes {
			return jqRuntime("--jq output is larger than %d MiB; narrow the expression", jqMaxBytes>>20)
		}
	}
	// Nothing is printed when the run fails, so a half result never reaches a pipe.
	_, err := w.Write(buf.Bytes())
	return err
}

func jqRuntime(format string, args ...any) *Error {
	return &Error{Code: "jq_error", Message: fmt.Sprintf(format, args...), Exit: ExitUsage,
		Hint: "test the expression on a smaller result; remove --jq to see the full document"}
}

// plainDoc turns v into the plain maps, slices and float64 that gojq runs on.
func plainDoc(v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

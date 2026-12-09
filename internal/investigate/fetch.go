// Package investigate builds the incident investigation report behind
// "s247cli investigate": dependencies, outage history, alerting gaps,
// activity, maintenance and IT automation for one monitor. It only reads.
package investigate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
)

// Getter performs one GET request and returns the envelope's data.
type Getter interface {
	Get(ctx context.Context, path string, q url.Values, version string) (json.RawMessage, error)
}

// GetterFunc adapts a function to Getter.
type GetterFunc func(ctx context.Context, path string, q url.Values, version string) (json.RawMessage, error)

// Get calls f.
func (f GetterFunc) Get(ctx context.Context, path string, q url.Values, version string) (json.RawMessage, error) {
	return f(ctx, path, q, version)
}

// Versions documented by Site24x7.
const (
	v20 = "2.0"
	v21 = "2.1"
)

// fetcher dedupes identical calls and caps how many run at once.
type fetcher struct {
	g     Getter
	sem   chan struct{}
	mu    sync.Mutex
	cache map[string]*entry
	calls atomic.Int32
	fails atomic.Int32
}

type entry struct {
	once sync.Once
	raw  json.RawMessage
	err  error
}

func newFetcher(g Getter, concurrency int) *fetcher {
	if concurrency < 1 {
		concurrency = 3
	}
	return &fetcher{g: g, sem: make(chan struct{}, concurrency), cache: map[string]*entry{}}
}

func (f *fetcher) raw(ctx context.Context, path string, q url.Values, version string) (json.RawMessage, error) {
	key := version + " " + path + "?" + q.Encode()
	f.mu.Lock()
	e, ok := f.cache[key]
	if !ok {
		e = &entry{}
		f.cache[key] = e
	}
	f.mu.Unlock()
	e.once.Do(func() {
		select {
		case f.sem <- struct{}{}:
		case <-ctx.Done():
			e.err = ctx.Err()
			return
		}
		defer func() { <-f.sem }()
		f.calls.Add(1)
		e.raw, e.err = f.g.Get(ctx, path, q, version)
		if e.err != nil {
			f.fails.Add(1)
		}
	})
	return e.raw, e.err
}

// get decodes the response into v.
func (f *fetcher) get(ctx context.Context, path string, q url.Values, version string, v any) error {
	raw, err := f.raw(ctx, path, q, version)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("GET %s: unexpected response: %w", path, err)
	}
	return nil
}

// --- loose JSON helpers ---

type rec = map[string]any

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprintf("%g", x)
	case bool:
		return fmt.Sprint(x)
	default:
		return fmt.Sprint(x)
	}
}

func strs(v any) []string {
	l, _ := v.([]any)
	var out []string
	for _, x := range l {
		if s := str(x); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		var f float64
		if _, err := fmt.Sscanf(strings.TrimSpace(x), "%g", &f); err == nil {
			return f, true
		}
	}
	return 0, false
}

func toInt(v any, def int) int {
	if f, ok := num(v); ok {
		return int(f)
	}
	return def
}

func set(ids ...[]string) map[string]bool {
	m := map[string]bool{}
	for _, l := range ids {
		for _, id := range l {
			if id != "" {
				m[id] = true
			}
		}
	}
	return m
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Package cache is a small on-disk cache for Site24x7 GET responses. It is
// opt-in, short-lived and best effort: a cache problem never fails a command.
package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Default and maximum entry lifetimes.
const (
	DefaultTTL = 60 * time.Second
	MaxTTL     = 10 * time.Minute
)

// Dir returns the cache directory: S247_CACHE_DIR, else <user cache dir>/s247cli/responses.
func Dir(env func(string) string) (string, error) {
	if d := env("S247_CACHE_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "s247cli", "responses"), nil
}

// ClampTTL returns DefaultTTL for ttl <= 0 and at most MaxTTL.
func ClampTTL(ttl time.Duration) time.Duration {
	switch {
	case ttl <= 0:
		return DefaultTTL
	case ttl > MaxTTL:
		return MaxTTL
	}
	return ttl
}

// Cache stores response data by key (a hex digest) in Dir.
type Cache struct {
	Dir string
	TTL time.Duration
	Now func() time.Time
}

type entry struct {
	Expires time.Time       `json:"expires"`
	Data    json.RawMessage `json:"data"`
}

func (c *Cache) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Cache) path(key string) string {
	return filepath.Join(c.Dir, key+".json")
}

// Get returns the cached data for key if it has not expired.
func (c *Cache) Get(key string) (json.RawMessage, bool) {
	p := c.path(key)
	b, err := os.ReadFile(p) //nolint:gosec // p is a digest inside the cache dir
	if err != nil {
		return nil, false
	}
	var e entry
	if json.Unmarshal(b, &e) != nil || !c.now().Before(e.Expires) || len(e.Data) == 0 {
		_ = os.Remove(p)
		return nil, false
	}
	return e.Data, true
}

// Put stores data for key. Errors are ignored.
func (c *Cache) Put(key string, data json.RawMessage) {
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return
	}
	b, err := json.Marshal(entry{Expires: c.now().Add(ClampTTL(c.TTL)), Data: data})
	if err != nil {
		return
	}
	p := c.path(key)
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return
	}
	c.prune()
}

// prune removes entries long past any possible expiry.
func (c *Cache) prune() {
	list, err := os.ReadDir(c.Dir)
	if err != nil {
		return
	}
	for _, f := range list {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		info, err := f.Info()
		if err == nil && c.now().Sub(info.ModTime()) > 2*MaxTTL {
			_ = os.Remove(filepath.Join(c.Dir, f.Name()))
		}
	}
}

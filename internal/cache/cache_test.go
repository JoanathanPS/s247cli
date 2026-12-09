package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheGetPutExpire(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := &Cache{Dir: filepath.Join(t.TempDir(), "sub"), TTL: 30 * time.Second, Now: func() time.Time { return now }}
	if _, ok := c.Get("k"); ok {
		t.Fatal("empty cache hit")
	}
	c.Put("k", json.RawMessage(`{"a":1}`))
	if d, ok := c.Get("k"); !ok || string(d) != `{"a":1}` {
		t.Fatalf("got %s %v", d, ok)
	}
	now = now.Add(31 * time.Second)
	if _, ok := c.Get("k"); ok {
		t.Fatal("expired entry served")
	}
	if _, err := os.Stat(c.path("k")); err == nil {
		t.Error("expired entry not removed")
	}
}

func TestClampAndCorrupt(t *testing.T) {
	if ClampTTL(0) != DefaultTTL || ClampTTL(time.Hour) != MaxTTL || ClampTTL(5*time.Second) != 5*time.Second {
		t.Error("ClampTTL")
	}
	c := &Cache{Dir: t.TempDir()}
	_ = os.WriteFile(c.path("bad"), []byte("not json"), 0o600)
	if _, ok := c.Get("bad"); ok {
		t.Error("corrupt entry served")
	}
}

func TestDirOverride(t *testing.T) {
	d, err := Dir(func(k string) string {
		if k == "S247_CACHE_DIR" {
			return "/x"
		}
		return ""
	})
	if err != nil || d != "/x" {
		t.Errorf("%s %v", d, err)
	}
}

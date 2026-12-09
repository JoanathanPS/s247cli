package cli

import (
	"strings"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/cache"
	"github.com/JoanathanPS/s247cli/internal/dc"
)

// dcCode is the data center code a token's requests go to.
func dcCode(a *app, t *auth.Token) string {
	switch {
	case t != nil && t.DC != "":
		return t.DC
	case a.settings.DC != "":
		return a.settings.DC
	}
	return dc.Default
}

// cacheEnabled reports whether GET responses may be cached for this run.
// S247_CACHE=1 turns it on and 0 turns it off, for everyone. Without it the
// cache is off for agents, and on for people who ask with --cache or
// "cache = true" in the profile (--no-cache wins).
func (a *app) cacheEnabled() bool {
	switch strings.ToLower(a.deps.Env("S247_CACHE")) {
	case "1", "true", "on", "yes":
		return !a.flags.noCache
	case "0", "false", "off", "no":
		return false
	}
	if a.agent != "" || a.flags.noCache {
		return false
	}
	return a.flags.cache || a.settings.Cache
}

// responseCache returns the disk cache, or nil when caching is off or the
// cache directory cannot be found.
func (a *app) responseCache() api.ResponseCache {
	if !a.cacheEnabled() {
		return nil
	}
	dir, err := cache.Dir(a.deps.Env)
	if err != nil {
		return nil
	}
	return &cache.Cache{Dir: dir, TTL: cache.ClampTTL(a.settings.CacheTTL), Now: a.deps.Now}
}

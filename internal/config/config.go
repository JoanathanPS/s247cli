// Package config loads s247cli settings: flags > env > config file > defaults.
//
// File: <user config dir>/s247cli/config.toml, e.g.
//
//	default_profile = "default"
//
//	[profiles.default]
//	dc = "in"
//	client_id = "1000.XXXX"
//	port = 8765
//
// Secrets (client_secret) should come from S247_CLIENT_SECRET, not the file.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/BurntSushi/toml"
)

// DefaultClientID is the built-in OAuth client, stamped at build time with
// -ldflags "-X github.com/JoanathanPS/s247cli/internal/config.DefaultClientID=...".
// Empty until the official client is registered.
var DefaultClientID = ""

// Profile is one named account/data-center setup.
type Profile struct {
	DC           string `toml:"dc"`
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	Port         int    `toml:"port"`
	// Cache turns the short-lived response cache on for this profile.
	Cache    bool   `toml:"cache"`
	CacheTTL string `toml:"cache_ttl"` // e.g. "60s"
}

// File is the on-disk config.
type File struct {
	DefaultProfile string             `toml:"default_profile"`
	Profiles       map[string]Profile `toml:"profiles"`
}

// Settings are the resolved values a command uses.
type Settings struct {
	Profile      string
	DC           string
	ClientID     string
	ClientSecret string
	// ClientIDEnv and ClientSecretEnv say the value came from the environment,
	// which outranks a client file.
	ClientIDEnv, ClientSecretEnv bool
	ClientFile                   string // S247_CLIENT_FILE
	Port                         int
	Cache                        bool          // profile `cache = true`
	CacheTTL                     time.Duration // 0 = default (see internal/cache)
	AccessToken                  string        // S247_ACCESS_TOKEN
	// WriteAccessToken is S247_WRITE_ACCESS_TOKEN: used as-is by write
	// commands only. S247_ACCESS_TOKEN never authorizes a write.
	WriteAccessToken string
	ConfigDir        string
	ConfigPath       string
}

// Env reads an environment variable.
type Env func(string) string

// Dir returns the s247cli config directory. S247_CONFIG_DIR overrides it.
func Dir(env Env) (string, error) {
	if d := env("S247_CONFIG_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "s247cli"), nil
}

// Load reads the config file (missing is fine) and applies env overrides.
// profileFlag and dcFlag are the --profile and --dc values ("" if unset).
func Load(env Env, profileFlag, dcFlag string) (Settings, error) {
	dir, err := Dir(env)
	if err != nil {
		return Settings{}, err
	}
	s := Settings{ConfigDir: dir, ConfigPath: filepath.Join(dir, "config.toml")}

	var f File
	if _, err := toml.DecodeFile(s.ConfigPath, &f); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Settings{}, fmt.Errorf("reading %s: %w", s.ConfigPath, err)
	}

	s.Profile = first(profileFlag, env("S247_PROFILE"), f.DefaultProfile, DefaultProfile)
	if err := ValidProfileName(s.Profile); err != nil {
		return Settings{}, err
	}
	p := f.Profiles[s.Profile]
	s.Cache = p.Cache
	if v := first(env("S247_CACHE_TTL"), p.CacheTTL); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Settings{}, fmt.Errorf("cache TTL %q is not a positive duration like 60s", v)
		}
		s.CacheTTL = d
	}

	s.DC = first(dcFlag, env("S247_DC"), p.DC)
	s.ClientID = first(env("S247_CLIENT_ID"), p.ClientID, DefaultClientID)
	s.ClientSecret = first(env("S247_CLIENT_SECRET"), p.ClientSecret)
	s.ClientIDEnv = env("S247_CLIENT_ID") != ""
	s.ClientSecretEnv = env("S247_CLIENT_SECRET") != ""
	s.ClientFile = env("S247_CLIENT_FILE")
	s.AccessToken = env("S247_ACCESS_TOKEN")
	s.WriteAccessToken = env("S247_WRITE_ACCESS_TOKEN")
	s.Port = p.Port
	if v := env("S247_CALLBACK_PORT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > 65535 {
			return Settings{}, fmt.Errorf("S247_CALLBACK_PORT=%q is not a valid port", v)
		}
		s.Port = n
	}
	return s, nil
}

func first(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/BurntSushi/toml"
)

// DefaultProfile is the profile used when none is chosen. Its tokens live
// under the key "default", which is what releases before --profile used.
const DefaultProfile = "default"

var profileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// ValidProfileName rejects names that are unsafe as a token-store key or a
// config section.
func ValidProfileName(name string) error {
	if !profileName.MatchString(name) {
		return fmt.Errorf("invalid profile name %q: use letters, digits, '.', '_' or '-' (max 64, starting with a letter or digit)", name)
	}
	return nil
}

// ProfileNames lists the profiles in the config file plus the default one,
// sorted. A missing file is fine.
func ProfileNames(env Env) ([]string, error) {
	dir, err := Dir(env)
	if err != nil {
		return nil, err
	}
	var f File
	path := filepath.Join(dir, "config.toml")
	if _, err := toml.DecodeFile(path, &f); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	set := map[string]bool{DefaultProfile: true}
	for n := range f.Profiles {
		set[n] = true
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, nil
}

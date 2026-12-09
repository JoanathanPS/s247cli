package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ClientFileName is the file name looked up in the config folder (the one
// that holds config.toml) when no --client-file is given.
const ClientFileName = "s247cli-client.json"

// ClientFile is an OAuth client definition read from a JSON file:
//
//	{"client_id": "...", "client_secret": "..."}
//
// The format is ASSUMED. Zoho's API Console shows the two values on screen
// and its docs name the parameters client_id and client_secret; no
// downloadable JSON layout is documented, so these are the only keys read.
// client_secret is optional (public clients have none).
//
// The secret is read from the file when it is needed and kept in memory for
// that call only. It is never written to a token store or to config.toml.
type ClientFile struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// LoadClientFile reads and validates a client file.
func LoadClientFile(path string) (*ClientFile, error) {
	b, err := os.ReadFile(filepath.Clean(path)) // #nosec G304 -- the path is the user's own --client-file
	if err != nil {
		return nil, fmt.Errorf("reading client file: %w", err)
	}
	var f ClientFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("client file %s is not valid JSON with client_id and client_secret: %w", path, err)
	}
	f.ClientID = strings.TrimSpace(f.ClientID)
	f.ClientSecret = strings.TrimSpace(f.ClientSecret)
	if f.ClientID == "" {
		return nil, fmt.Errorf("client file %s has no client_id", path)
	}
	return &f, nil
}

// FindClientFile returns the client file to use. An explicit path must exist.
// Otherwise it looks for ClientFileName in dir; "" means there is none.
func FindClientFile(explicit, dir string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", fmt.Errorf("client file: %w", err)
		}
		return explicit, nil
	}
	if dir == "" {
		return "", nil
	}
	p := filepath.Join(dir, ClientFileName)
	if _, err := os.Stat(p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("client file: %w", err)
	}
	return p, nil
}

package auth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadClientFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	writeFile(t, good, `{"client_id":" id-1 ","client_secret":"sec-1"}`)
	f, err := LoadClientFile(good)
	if err != nil || f.ClientID != "id-1" || f.ClientSecret != "sec-1" {
		t.Fatalf("good: %+v %v", f, err)
	}
	pub := filepath.Join(dir, "pub.json")
	writeFile(t, pub, `{"client_id":"id-2"}`)
	if f, err := LoadClientFile(pub); err != nil || f.ClientSecret != "" {
		t.Fatalf("public client: %+v %v", f, err)
	}
	for name, body := range map[string]string{"noid.json": `{"client_secret":"x"}`, "bad.json": `not json`} {
		p := filepath.Join(dir, name)
		writeFile(t, p, body)
		if _, err := LoadClientFile(p); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := LoadClientFile(filepath.Join(dir, "missing.json")); err == nil {
		t.Error("missing file: expected error")
	}
}

func TestLoadClientFileErrorHasNoSecret(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	writeFile(t, p, `{"client_secret":"super-secret-value"}`)
	_, err := LoadClientFile(p)
	if err == nil || strings.Contains(err.Error(), "super-secret-value") {
		t.Fatalf("error must exist and not echo the secret: %v", err)
	}
}

func TestFindClientFile(t *testing.T) {
	dir := t.TempDir()
	if p, err := FindClientFile("", dir); err != nil || p != "" {
		t.Fatalf("no auto file: %q %v", p, err)
	}
	if _, err := FindClientFile(filepath.Join(dir, "nope.json"), dir); err == nil {
		t.Error("explicit missing file must error")
	}
	auto := filepath.Join(dir, ClientFileName)
	writeFile(t, auto, `{"client_id":"a"}`)
	if p, err := FindClientFile("", dir); err != nil || p != auto {
		t.Fatalf("auto: %q %v", p, err)
	}
	other := filepath.Join(dir, "other.json")
	writeFile(t, other, `{"client_id":"b"}`)
	if p, _ := FindClientFile(other, dir); p != other {
		t.Errorf("explicit beats auto: %q", p)
	}
}

func TestResolveClientPrecedence(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ClientFileName), `{"client_id":"file-id","client_secret":"file-sec"}`)
	tests := []struct {
		name         string
		p            ZohoProvider
		flag         string
		wantID, want string
	}{
		{"file wins over config", ZohoProvider{ClientID: "cfg-id", ClientSecret: "cfg-sec"}, "", "file-id", "file-sec"},
		{"env id wins over file", ZohoProvider{ClientID: "env-id", ClientIDFromEnv: true}, "", "env-id", ""},
		{"flag wins over env and file", ZohoProvider{ClientID: "env-id", ClientIDFromEnv: true}, "flag-id", "flag-id", ""},
		{"env secret wins over file", ZohoProvider{ClientSecret: "env-sec", SecretFromEnv: true}, "", "file-id", "env-sec"},
		{"flag id matching file keeps file secret", ZohoProvider{}, "file-id", "file-id", "file-sec"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.p.ConfigDir = dir
			id, sec, err := tt.p.resolveClient(tt.flag, "")
			if err != nil || id != tt.wantID || sec != tt.want {
				t.Errorf("got %q %q %v, want %q %q", id, sec, err, tt.wantID, tt.want)
			}
		})
	}
}

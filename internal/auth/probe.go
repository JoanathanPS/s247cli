package auth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// StoreStatus is what ProbeStore found out about the credential store.
type StoreStatus struct {
	Name   string // "keyring" or "file"
	OK     bool
	Detail string
}

// ProbeStore checks that tokens can be kept: the OS keyring answers, or the
// credentials file's folder is writable. It stores nothing.
func ProbeStore(s Store) StoreStatus {
	switch st := s.(type) {
	case *AutoStore:
		if _, err := st.Keyring.Load("doctor-probe"); err == nil || errors.Is(err, ErrNotLoggedIn) {
			return StoreStatus{Name: "keyring", OK: true, Detail: "OS keyring is available"}
		} else if fs := ProbeStore(st.File); fs.OK {
			return StoreStatus{Name: "file", OK: true, Detail: fmt.Sprintf("OS keyring unavailable (%v); using the credentials file. %s", err, fs.Detail)}
		} else {
			return StoreStatus{Name: "file", Detail: fmt.Sprintf("OS keyring unavailable (%v) and %s", err, fs.Detail)}
		}
	case *FileStore:
		dir := filepath.Dir(st.Path)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return StoreStatus{Name: "file", Detail: fmt.Sprintf("cannot create %s: %v", dir, err)}
		}
		f, err := os.CreateTemp(dir, ".doctor-*")
		if err != nil {
			return StoreStatus{Name: "file", Detail: fmt.Sprintf("cannot write in %s: %v", dir, err)}
		}
		_ = f.Close()
		_ = os.Remove(f.Name())
		return StoreStatus{Name: "file", OK: true, Detail: "credentials file " + st.Path + " is writable"}
	}
	return StoreStatus{Name: s.Name(), OK: true}
}

package auth

import (
	"context"
	"errors"
	"time"

	"github.com/JoanathanPS/s247cli/internal/dc"
)

// ErrNotRefreshable is returned by Provider.Refresh when the credential is
// supplied from outside (for example S247_ACCESS_TOKEN) and cannot be renewed.
var ErrNotRefreshable = errors.New("the current credential cannot be refreshed")

// LoginRequest carries the per-call choices for Provider.Login. Anything a
// provider needs that is not here (client, secrets, storage) is the
// provider's own business.
type LoginRequest struct {
	DC          dc.DC
	ClientID    string // optional override (--client-id)
	ClientFile  string // optional client file (--client-file)
	Scopes      []string
	Port        int
	ForceDevice bool
	NoBrowser   bool
	Timeout     time.Duration
	Notify      func(Event)
}

// LogoutRequest configures Provider.Logout.
type LogoutRequest struct {
	LocalOnly bool // skip revoking at the identity provider
}

// LogoutResult reports what Provider.Logout did.
type LogoutResult struct {
	WasLoggedIn bool
	Revoked     bool
	RevokeError string
}

// Provider is everything the commands need from authentication: log in,
// hand out a valid access token, refresh, revoke and store. Commands in
// internal/cli depend only on this interface, so Zoho OAuth can be replaced
// by another provider (for example Zoho's internal auth) without touching
// them. Implementations must never print or log tokens.
type Provider interface {
	// Login runs the interactive flow and stores the resulting token.
	Login(ctx context.Context, req LoginRequest) (*Token, error)
	// Current returns the stored credential without refreshing, plus the
	// name of where it came from ("keyring", "file", "env", ...).
	// ErrNotLoggedIn when there is none.
	Current() (*Token, string, error)
	// Token returns a credential valid for a short while, refreshing and
	// storing it if needed. force refreshes regardless (used after a 401).
	Token(ctx context.Context, force bool) (*Token, error)
	// Refresh renews the credential now. ErrNotRefreshable when it cannot be.
	Refresh(ctx context.Context) (*Token, error)
	// Logout revokes the credential (unless LocalOnly) and deletes it locally.
	Logout(ctx context.Context, req LogoutRequest) (LogoutResult, error)
	// StoreName names where credentials are kept, for status output.
	StoreName() string
}

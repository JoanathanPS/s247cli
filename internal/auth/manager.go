package auth

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

// Manager hands out valid access tokens for a profile, refreshing them
// shortly before they expire.
type Manager struct {
	Store        Store
	Profile      string
	ClientSecret string // used for refresh when the client is confidential
	// SecretFor, when set, supplies the secret for a client at refresh time
	// (read from the client file then, never kept). It overrides ClientSecret.
	SecretFor func(clientID string) string
	HTTP      *http.Client
	UserAgent string
	Now       func() time.Time
	// EnvToken, when set (S247_ACCESS_TOKEN), is used as-is and never refreshed.
	EnvToken string
	EnvDC    string
	// AccountsURL overrides the stored accounts server (tests only).
	AccountsURL string
	// Guard holds the refresh policy state. Share one between every Manager of
	// a profile in a process; nil gives this Manager a private one.
	Guard *RefreshGuard
}

// FreshTokenAge is how young a token must be for a 401 to be blamed on the
// resource instead of the token: no forced refresh is made for it.
const FreshTokenAge = 60 * time.Second

// failureMemory is how long a failed refresh is remembered, so parallel
// callers and later requests do not each hit the accounts server again.
const failureMemory = 60 * time.Second

// RefreshGuard is the per-process refresh state. Zoho rate-limits token
// refreshes (10 access tokens per 10 minutes per refresh token), so:
//   - a refresh forced by a 401 happens at most once per process;
//   - parallel callers wait on one refresh and share its result;
//   - a failed refresh is remembered for a minute instead of retried.
//
// Refreshes because the access token is about to expire are not limited.
type RefreshGuard struct {
	mu        sync.Mutex
	forced    bool // a refresh forced by a 401 was attempted
	err       error
	errAt     time.Time
	refreshes int
}

// Refreshes reports how many token refreshes this guard has seen succeed.
func (g *RefreshGuard) Refreshes() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.refreshes
}

// RefreshSkew is how long before expiry a token is refreshed.
const RefreshSkew = 60 * time.Second

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

// Current returns the stored token without refreshing.
func (m *Manager) Current() (*Token, string, error) {
	if m.EnvToken != "" {
		return &Token{AccessToken: m.EnvToken, DC: m.EnvDC, Flow: "env"}, "env", nil
	}
	t, err := m.Store.Load(m.Profile)
	if err != nil {
		return nil, "", err
	}
	return t, m.Store.Name(), nil
}

// Token returns a token that is valid for at least RefreshSkew, refreshing
// and saving it if needed.
//
// force is set after a 401. It refreshes at most once per process, and not at
// all when the token is under FreshTokenAge old: then the stored token is
// returned unchanged, and the caller must not retry with it. Callers that
// were waiting on another caller's refresh get the new token.
func (m *Manager) Token(ctx context.Context, force bool) (*Token, error) {
	t, src, err := m.Current()
	if err != nil {
		return nil, err
	}
	if src == "env" {
		if force {
			return nil, errors.New("S247_ACCESS_TOKEN was rejected and cannot be refreshed")
		}
		return t, nil
	}
	if !force && !t.ExpiringWithin(RefreshSkew, m.now()) {
		return t, nil
	}
	g := m.Guard
	if g == nil {
		g = &RefreshGuard{}
		m.Guard = g
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	// Another caller may have refreshed while this one waited.
	if t, _, err = m.Current(); err != nil {
		return nil, err
	}
	if g.err != nil && m.now().Sub(g.errAt) < failureMemory {
		return nil, g.err
	}
	if force {
		if g.forced || m.fresh(t) {
			return t, nil
		}
		g.forced = true
	} else if !t.ExpiringWithin(RefreshSkew, m.now()) {
		return t, nil
	}
	nt, err := m.Refresh(ctx, t)
	if err != nil {
		g.err, g.errAt = err, m.now()
		return nil, err
	}
	g.err = nil
	g.refreshes++
	return nt, nil
}

// RefreshNow renews the stored token because the user asked for it (auth
// refresh). The 401 policy does not apply, but the refresh still goes through
// the guard so it cannot run beside another one.
func (m *Manager) RefreshNow(ctx context.Context) (*Token, error) {
	g := m.Guard
	if g == nil {
		g = &RefreshGuard{}
		m.Guard = g
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	t, src, err := m.Current()
	if err != nil {
		return nil, err
	}
	if src == "env" {
		return nil, ErrNotRefreshable
	}
	nt, err := m.Refresh(ctx, t)
	if err != nil {
		return nil, err
	}
	g.err = nil
	g.refreshes++
	return nt, nil
}

// fresh reports whether t was issued less than FreshTokenAge ago. A token
// without a stored issue time is dated from its expiry and a one hour life.
func (m *Manager) fresh(t *Token) bool {
	at := t.ObtainedAt
	if at.IsZero() && !t.ExpiresAt.IsZero() {
		at = t.ExpiresAt.Add(-time.Hour)
	}
	return !at.IsZero() && m.now().Sub(at) < FreshTokenAge
}

// Refresh refreshes t and saves the result.
func (m *Manager) Refresh(ctx context.Context, t *Token) (*Token, error) {
	accounts := t.AccountsServer
	if m.AccountsURL != "" {
		accounts = m.AccountsURL
	}
	secret := m.ClientSecret
	if m.SecretFor != nil {
		secret = m.SecretFor(t.ClientID)
	}
	z := &Zoho{HTTP: m.HTTP, UserAgent: m.UserAgent, AccountsURL: accounts, ClientID: t.ClientID, ClientSecret: secret, Now: m.Now}
	nt, err := z.Refresh(ctx, t)
	if err != nil {
		return nil, err
	}
	nt.AccountsServer = t.AccountsServer
	if err := m.Store.Save(m.Profile, nt); err != nil {
		return nil, err
	}
	return nt, nil
}

package auth

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// ZohoProvider is the Provider for Zoho OAuth 2.0 (browser with PKCE, device
// flow), with tokens kept in a Store.
type ZohoProvider struct {
	Store   Store
	Profile string
	HTTP    *http.Client
	// UserAgent is sent on every request to the accounts server.
	UserAgent string
	Now       func() time.Time
	// Guard is shared by every request of this process, so a 401 refreshes at
	// most once. Nil means a private one per call (no sharing).
	Guard *RefreshGuard

	// Client settings, already merged from env and config.toml.
	ClientID        string
	ClientIDFromEnv bool   // S247_CLIENT_ID was set
	ClientSecret    string // S247_CLIENT_SECRET or config.toml
	SecretFromEnv   bool
	ClientFile      string // S247_CLIENT_FILE, optional
	ConfigDir       string // where the auto client file lives

	// EnvToken (S247_ACCESS_TOKEN) is used as-is and never refreshed.
	EnvToken string
	EnvDC    string

	// Hooks (tests override these).
	OpenBrowser      func(url string) error
	BrowserAvailable func() (bool, string)
	Sleep            func(context.Context, time.Duration) error
	AccountsURL      string
}

var _ Provider = (*ZohoProvider)(nil)

// StoreName names the token store.
func (p *ZohoProvider) StoreName() string { return p.Store.Name() }

// resolveClient picks the client ID and secret for a login.
// ID: flag, then S247_CLIENT_ID, then the client file, then config.toml / built-in.
// Secret: S247_CLIENT_SECRET, then the file (only if it names the same client), then config.toml.
func (p *ZohoProvider) resolveClient(flagID, flagFile string) (id, secret string, err error) {
	file := flagFile
	if file == "" {
		file = p.ClientFile
	}
	path, err := FindClientFile(file, p.ConfigDir)
	if err != nil {
		return "", "", err
	}
	var cf *ClientFile
	if path != "" {
		if cf, err = LoadClientFile(path); err != nil {
			return "", "", err
		}
	}
	switch {
	case flagID != "":
		id = flagID
	case p.ClientIDFromEnv:
		id = p.ClientID
	case cf != nil:
		id = cf.ClientID
	default:
		id = p.ClientID
	}
	return id, p.pickSecret(id, cf), nil
}

func (p *ZohoProvider) pickSecret(id string, cf *ClientFile) string {
	if p.SecretFromEnv {
		return p.ClientSecret
	}
	if cf != nil && cf.ClientSecret != "" && cf.ClientID == id {
		return cf.ClientSecret
	}
	return p.ClientSecret
}

// secretFor returns the secret for a stored token's client, reading the
// auto-located client file now. Nothing is cached.
func (p *ZohoProvider) secretFor(clientID string) string {
	var cf *ClientFile
	if path, err := FindClientFile(p.ClientFile, p.ConfigDir); err == nil && path != "" {
		cf, _ = LoadClientFile(path)
	}
	return p.pickSecret(clientID, cf)
}

func (p *ZohoProvider) manager() *Manager {
	return &Manager{
		Store: p.Store, Profile: p.Profile, SecretFor: p.secretFor, HTTP: p.HTTP, UserAgent: p.UserAgent, Now: p.Now,
		EnvToken: p.EnvToken, EnvDC: p.EnvDC, AccountsURL: p.AccountsURL, Guard: p.Guard,
	}
}

// Login runs the browser or device flow and stores the token.
func (p *ZohoProvider) Login(ctx context.Context, req LoginRequest) (*Token, error) {
	id, secret, err := p.resolveClient(req.ClientID, req.ClientFile)
	if err != nil {
		return nil, err
	}
	if id == "" {
		return nil, ErrNoClientID
	}
	t, err := Login(ctx, LoginOptions{
		DC: req.DC, ClientID: id, ClientSecret: secret, Scopes: req.Scopes,
		Port: req.Port, ForceDevice: req.ForceDevice, NoBrowser: req.NoBrowser, Timeout: req.Timeout,
		HTTP: p.HTTP, UserAgent: p.UserAgent, OpenBrowser: p.OpenBrowser, Sleep: p.Sleep, AccountsURL: p.AccountsURL,
		BrowserAvailable: p.BrowserAvailable, Notify: req.Notify,
	})
	if err != nil {
		return nil, err
	}
	t.ClientID = id
	if err := p.Store.Save(p.Profile, t); err != nil {
		return nil, err
	}
	return t, nil
}

// Current returns the stored token without refreshing.
func (p *ZohoProvider) Current() (*Token, string, error) { return p.manager().Current() }

// Token returns a valid token, refreshing when needed.
func (p *ZohoProvider) Token(ctx context.Context, force bool) (*Token, error) {
	return p.manager().Token(ctx, force)
}

// Refresh renews the stored token now.
func (p *ZohoProvider) Refresh(ctx context.Context) (*Token, error) {
	if p.EnvToken != "" {
		return nil, ErrNotRefreshable
	}
	return p.manager().RefreshNow(ctx)
}

// Logout revokes the refresh token at Zoho (unless LocalOnly) and deletes the
// stored token. A failed revoke is reported, not fatal.
func (p *ZohoProvider) Logout(ctx context.Context, req LogoutRequest) (LogoutResult, error) {
	t, err := p.Store.Load(p.Profile)
	if errors.Is(err, ErrNotLoggedIn) {
		return LogoutResult{}, nil
	}
	if err != nil {
		return LogoutResult{}, err
	}
	res := LogoutResult{WasLoggedIn: true}
	if !req.LocalOnly && t.RefreshToken != "" {
		accounts := t.AccountsServer
		if p.AccountsURL != "" {
			accounts = p.AccountsURL
		}
		z := &Zoho{HTTP: p.HTTP, UserAgent: p.UserAgent, AccountsURL: accounts, ClientID: t.ClientID, ClientSecret: p.secretFor(t.ClientID)}
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if err := z.Revoke(cctx, t.RefreshToken); err != nil {
			res.RevokeError = err.Error()
		} else {
			res.Revoked = true
		}
	}
	if err := p.Store.Delete(p.Profile); err != nil {
		return res, err
	}
	return res, nil
}

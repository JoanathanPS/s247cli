package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/dc"
	"github.com/JoanathanPS/s247cli/internal/output"
)

func newAuthCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Log in to Site24x7 (Zoho OAuth) and manage the stored token",
		Long: `Log in with your Zoho account in the browser (OAuth 2.0 + PKCE).
When no browser is available (SSH, headless, or the callback port is busy)
login switches to the device flow: open the printed URL on any device and
enter the code.

Tokens are stored in the OS keyring (Windows Credential Manager, macOS
Keychain, Linux Secret Service), or in <config dir>/s247cli/credentials.json
(mode 0600) when no keyring exists. Set S247_TOKEN_STORE=file to force the file.

Scopes requested (read): ` + strings.Join(auth.DefaultScopes, ", ") + `
The msp commands also need Site24x7.Msp.Read, which is not requested by default:
add it with --scopes (list every scope you want, the default list is replaced).

Environment:
  S247_CLIENT_ID       OAuth client ID (overrides config and the built-in default)
  S247_CLIENT_SECRET   OAuth client secret, only for confidential clients
  S247_CLIENT_FILE     JSON client file {"client_id","client_secret"} (see auth login)
  S247_ACCESS_TOKEN    use this access token as-is (no login, no refresh)
  S247_DC              data center, e.g. in, eu, us
  S247_CALLBACK_PORT   loopback port for the browser flow (default 8765)
  S247_NO_BROWSER      set to skip the browser and use the device flow`,
	}
	cmd.AddCommand(newLoginCmd(a), newStatusCmd(a), newRefreshCmd(a), newLogoutCmd(a))
	return cmd
}

func newLoginCmd(a *app) *cobra.Command {
	var (
		device, noBrowser bool
		clientID, scopes  string
		clientFile        string
		write             bool
		port              int
		timeout           time.Duration
	)
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in with your Zoho account (browser, or device code when no browser)",
		Long: `Log in with your Zoho account.

Browser flow: opens Zoho's consent page and receives the result on
http://127.0.0.1:<port>/callback (default port 8765; it must match the
redirect URI registered for the OAuth client). Falls back to the device flow
when no browser is available or the port is busy.

Device flow: prints a URL and a code on stderr. Agents receive it as one JSON
line: {"event":"device_code","url":...,"user_code":...}. Relay it to the user;
login waits until they approve (up to the code's expiry).

Client: --client-id and S247_CLIENT_ID win over a client file. The file is
--client-file, S247_CLIENT_FILE, or s247cli-client.json in the config folder
(next to config.toml), shaped {"client_id":"...","client_secret":"..."}. The
secret is read from the file only when needed and is never stored.

--write logs in separately for the write commands (maintenance, automations,
apply) with only the write scopes: ` + strings.Join(auth.WriteScopes, ", ") + `.
That token is stored apart from the read token, read commands never load it,
and "auth logout --write" removes only it.

On success prints {"data":{"logged_in":true,...}} to stdout.`,
		Example: `  s247cli auth login
  s247cli auth login --client-file ./client.json
  s247cli auth login --dc in
  s247cli auth login --device
  S247_CLIENT_ID=1000.ABC s247cli auth login --port 8765
  s247cli auth login --write`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			r := a.renderer(cmd)
			code := a.settings.DC
			if code == "" {
				code = dc.Default
			}
			d, err := dc.ByCode(code)
			if err != nil {
				return output.Usage("%s", err.Error())
			}
			p := port
			if p == 0 {
				p = a.settings.Port
			}
			var sc []string
			if scopes != "" {
				sc = auth.ParseScopes(scopes)
			}
			prov := a.provider()
			if write {
				if scopes != "" {
					return output.Usage("--write requests the write scopes; it cannot be combined with --scopes")
				}
				sc, prov = auth.WriteScopes, a.writeProvider()
			}
			t, err := prov.Login(cmd.Context(), auth.LoginRequest{
				DC: d, ClientID: clientID, ClientFile: clientFile, Scopes: sc,
				Port: p, ForceDevice: device, NoBrowser: noBrowser, Timeout: timeout,
				Notify: func(e auth.Event) { r.Notice(e, humanEvent(e)) },
			})
			if err != nil {
				if errors.Is(err, auth.ErrNoClientID) {
					return output.Errorf(output.ExitAuth, "no_client_id",
						"set S247_CLIENT_ID, pass --client-file, or put "+auth.ClientFileName+" in "+a.settings.ConfigDir+" (register a client at "+d.ConsoleURL+")",
						"no OAuth client ID configured")
				}
				return loginError(err)
			}
			s := statusData(a, t, prov.StoreName())
			if write {
				s.Login = "write"
			}
			return r.Write(s, nil, statusColumns...)
		},
	}
	f := cmd.Flags()
	f.BoolVar(&device, "device", false, "use the device-code flow (no local browser needed)")
	f.BoolVar(&noBrowser, "no-browser", false, "do not open a browser; same as --device")
	f.StringVar(&clientID, "client-id", "", "OAuth client ID (env S247_CLIENT_ID); overrides the client file")
	f.StringVar(&clientFile, "client-file", "", "JSON file with client_id and client_secret (env S247_CLIENT_FILE; default "+auth.ClientFileName+" in the config folder)")
	f.IntVar(&port, "port", 0, "loopback callback port (default 8765, env S247_CALLBACK_PORT)")
	f.StringVar(&scopes, "scopes", "", "comma-separated scopes (default: the read Site24x7 scopes)")
	f.DurationVar(&timeout, "timeout", 5*time.Minute, "how long to wait for the browser login")
	f.BoolVar(&write, "write", false, "log in for the write commands: write scopes only, stored apart from the read login")
	return apiDoc(cmd, "", "", `{"data":{"logged_in","login","profile","dc","api_base","flow","token_store","expires_at","expires_in_sec","expired","has_refresh_token","scopes"}}; device flow prints {"event":"device_code","url","user_code"} on stderr`)
}

var statusColumns = []string{"logged_in", "profile", "dc", "api_base", "flow", "token_store", "expires_at", "expires_in_sec", "expired", "has_refresh_token", "scopes"}

type statusOut struct {
	LoggedIn        bool         `json:"logged_in"`
	Login           string       `json:"login,omitempty"` // "write" for the write login
	Profile         string       `json:"profile"`
	DC              string       `json:"dc"`
	APIBase         string       `json:"api_base"`
	AccountsServer  string       `json:"accounts_server,omitempty"`
	Flow            string       `json:"flow,omitempty"`
	TokenStore      string       `json:"token_store"`
	ExpiresAt       string       `json:"expires_at,omitempty"`
	ExpiresInSec    int64        `json:"expires_in_sec"`
	Expired         bool         `json:"expired"`
	HasRefreshToken bool         `json:"has_refresh_token"`
	Scopes          []string     `json:"scopes"`
	Verified        *bool        `json:"verified,omitempty"`
	Write           *writeStatus `json:"write,omitempty"`
}

// writeStatus summarizes the separate write login in "auth status". It never
// includes the token and is never used to call the API.
type writeStatus struct {
	LoggedIn   bool     `json:"logged_in"`
	TokenStore string   `json:"token_store,omitempty"`
	ExpiresAt  string   `json:"expires_at,omitempty"`
	Expired    bool     `json:"expired,omitempty"`
	Scopes     []string `json:"scopes,omitempty"`
}

func writeStatusOf(a *app) *writeStatus {
	t, store, err := a.writeProvider().Current()
	if err != nil {
		return &writeStatus{LoggedIn: false}
	}
	s := statusData(a, t, store)
	return &writeStatus{LoggedIn: true, TokenStore: store, ExpiresAt: s.ExpiresAt, Expired: s.Expired, Scopes: s.Scopes}
}

// statusData describes a token without ever including the token itself.
func statusData(a *app, t *auth.Token, store string) statusOut {
	s := statusOut{
		LoggedIn: true, Profile: a.settings.Profile, DC: t.DC, AccountsServer: t.AccountsServer,
		Flow: t.Flow, TokenStore: store, HasRefreshToken: t.RefreshToken != "", Scopes: t.Scopes,
	}
	if s.Scopes == nil {
		s.Scopes = []string{}
	}
	if d, err := dc.ByCode(t.DC); err == nil {
		s.APIBase = d.APIURL
	}
	if !t.ExpiresAt.IsZero() {
		s.ExpiresAt = t.ExpiresAt.UTC().Format(time.RFC3339)
		left := t.ExpiresAt.Sub(a.deps.Now())
		s.ExpiresInSec = int64(left.Seconds())
		if left <= 0 {
			s.ExpiresInSec, s.Expired = 0, true
		}
	}
	return s
}

func newStatusCmd(a *app) *cobra.Command {
	var verify bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show login state: data center, scopes, expiry (never the token)",
		Long: `Show whether you are logged in, which data center and scopes the token
has, and when it expires. The token itself is never printed.

--verify also calls Site24x7 (GET /monitors/status/count) with the read token
to prove it works. Exit code 3 when not logged in or the token is rejected.

"write" shows the separate write login (auth login --write): logged in or not,
scopes and expiry. It is never verified or used here.`,
		Example: `  s247cli auth status
  s247cli auth status --verify -o json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			t, store, err := a.provider().Current()
			if err != nil {
				return authError(err)
			}
			s := statusData(a, t, store)
			s.Write = writeStatusOf(a)
			if verify {
				c, err := a.apiClient(t)
				if err != nil {
					return err
				}
				c.Cache = nil // verifying the token must hit the API
				if _, err := c.Get(cmd.Context(), "/monitors/status/count", nil); err != nil {
					return apiError(err)
				}
				ok := true
				s.Verified = &ok
			}
			cols := statusColumns
			if verify {
				cols = append(append([]string{}, cols...), "verified")
			}
			cols = append(append([]string{}, cols...), "write")
			return a.renderer(cmd).Write(s, nil, cols...)
		},
	}
	cmd.Flags().BoolVar(&verify, "verify", false, "call the API to check the token works")
	note(cmd, "calls Site24x7 only with --verify")
	return apiDoc(cmd, scopeReports, "2.0", `{"data":{"logged_in","profile","dc","api_base","flow","token_store","expires_at","expires_in_sec","expired","has_refresh_token","scopes","verified","write":{"logged_in","token_store","expires_at","expired","scopes"}}}`, "GET /monitors/status/count")
}

func newRefreshCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "refresh",
		Short:   "Get a new access token now (normally automatic)",
		Long:    "Exchange the stored refresh token for a new access token. Commands do this automatically 60s before expiry and after a 401.",
		Example: "  s247cli auth refresh",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			t, err := a.provider().Refresh(cmd.Context())
			if errors.Is(err, auth.ErrNotRefreshable) {
				return output.Errorf(output.ExitUsage, "env_token", "unset S247_ACCESS_TOKEN to use the stored login", "S247_ACCESS_TOKEN is set; it cannot be refreshed")
			}
			if err != nil {
				return authError(err)
			}
			return a.renderer(cmd).Write(statusData(a, t, a.provider().StoreName()), nil, statusColumns...)
		},
	}
	return apiDoc(cmd, "", "", `{"data":{"logged_in","profile","dc","api_base","flow","token_store","expires_at","expires_in_sec","expired","has_refresh_token","scopes"}}`)
}

func newLogoutCmd(a *app) *cobra.Command {
	var keepRemote, write bool
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Revoke the refresh token at Zoho and delete it locally",
		Long: `Revoke the stored refresh token at Zoho (which also invalidates its access
tokens), then delete it from this machine. If revoking fails (offline), the
local copy is still deleted and "revoked": false is reported.

--write logs out only the write login; without it only the read login.`,
		Example: "  s247cli auth logout\n  s247cli auth logout --profile work\n  s247cli auth logout --write",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			prov := a.provider()
			if write {
				prov = a.writeProvider()
			}
			res, err := prov.Logout(cmd.Context(), auth.LogoutRequest{LocalOnly: keepRemote})
			if err != nil {
				return fmt.Errorf("logging out: %w", err)
			}
			if !res.WasLoggedIn {
				return a.renderer(cmd).Write(map[string]any{"logged_out": true, "was_logged_in": false, "revoked": false}, nil, "logged_out", "was_logged_in", "revoked")
			}
			revoked, revokeErr := res.Revoked, res.RevokeError
			out := map[string]any{"logged_out": true, "was_logged_in": true, "revoked": revoked}
			if revokeErr != "" {
				out["revoke_error"] = revokeErr
			}
			return a.renderer(cmd).Write(out, nil, "logged_out", "was_logged_in", "revoked", "revoke_error")
		},
	}
	cmd.Flags().BoolVar(&keepRemote, "local-only", false, "only delete the local token; do not revoke at Zoho")
	cmd.Flags().BoolVar(&write, "write", false, "log out the write login (auth login --write) only")
	return apiDoc(cmd, "", "", `{"data":{"logged_out","was_logged_in","revoked","revoke_error"}}`)
}

func humanEvent(e auth.Event) string {
	switch e.Type {
	case "device_code":
		if e.CodeInURL {
			return fmt.Sprintf("To log in, open:\n  %s\nand approve. The page fills in the code; check it shows %s  (expires in %ds)\nWaiting for approval...", e.URL, e.UserCode, e.ExpiresInSecond)
		}
		return fmt.Sprintf("To log in, open:\n  %s\nand enter code: %s  (expires in %ds)\nWaiting for approval...", e.URL, e.UserCode, e.ExpiresInSecond)
	case "open_browser":
		return e.Message + "\n  " + e.URL
	default:
		if e.URL != "" {
			return e.Message + "\n  " + e.URL
		}
		return e.Message
	}
}

func authError(err error) error {
	if errors.Is(err, auth.ErrNotLoggedIn) {
		return output.Errorf(output.ExitAuth, "not_logged_in", "run: s247cli auth login", "not logged in")
	}
	if rl := rateLimitedError(err); rl != nil {
		return rl
	}
	var oe *auth.OAuthError
	if errors.As(err, &oe) {
		return &output.Error{Code: "auth_" + oe.Code, Message: oe.Error(), Hint: "run: s247cli auth login", Exit: output.ExitAuth, Err: err}
	}
	var e *output.Error
	if errors.As(err, &e) {
		return e
	}
	return &output.Error{Code: "auth_error", Message: err.Error(), Hint: "run: s247cli auth login", Exit: output.ExitAuth, Err: err}
}

func loginError(err error) error {
	if errors.Is(err, context.Canceled) {
		return output.Errorf(output.ExitAuth, "login_cancelled", "", "login cancelled")
	}
	return authError(err)
}

// codeInvalidMonitorID is Site24x7 error 2009, "Invalid Monitor ID.", seen
// with HTTP 400 from the poll log report for an ID that is not a monitor.
const codeInvalidMonitorID = 2009

// Error codes of the 401 and 429 handling. Exit 3 for the first two, 5 for the third.
const (
	// codeAuthRejected: the token is invalid even after a refresh (or Zoho refused
	// the refresh). The user has to log in again.
	codeAuthRejected = "auth_rejected"
	// codeAccessDenied: the token works or is fresh; this resource is refused
	// (wrong account, wrong data center, missing scope).
	codeAccessDenied = "access_denied"
	// codeRateLimited: HTTP 429 from Site24x7 or Zoho Accounts. Never refreshes.
	codeRateLimited = "rate_limited"
)

const (
	hintLogin        = "run: s247cli auth login"
	hintAccessDenied = "no access to this resource: wrong account, wrong data center, or missing scope"
)

// retryAfterText says when to come back, from a Retry-After header value.
func retryAfterText(ra string) string {
	switch {
	case ra == "":
		return ""
	case strings.Trim(ra, "0123456789") == "":
		return ra + " seconds"
	}
	return ra
}

func rateLimitedOutput(who, ra string, err error) *output.Error {
	msg := who + ": too many requests (HTTP 429)"
	hint := "wait, then retry; no token refresh was attempted"
	if t := retryAfterText(ra); t != "" {
		msg += "; retry-after " + t
		hint = "retry after " + t
	}
	return &output.Error{Code: codeRateLimited, Message: msg, Hint: hint, Exit: output.ExitRetry, Err: err}
}

// rateLimitedError returns the rate_limited error when err is Zoho Accounts
// refusing for too many requests, else nil.
func rateLimitedError(err error) *output.Error {
	var oe *auth.OAuthError
	if errors.As(err, &oe) && oe.RateLimited() {
		return rateLimitedOutput("Zoho Accounts rate limit", oe.RetryAfter, err)
	}
	return nil
}

// apiError maps Site24x7 API errors to CLI errors and exit codes.
func apiError(err error) error {
	if api.IsTimeout(err) {
		return &output.Error{Code: "network_timeout", Message: err.Error(), Hint: "network timeout, retry", Exit: output.ExitRetry, Err: err}
	}
	var ae *api.Error
	if !errors.As(err, &ae) {
		return err
	}
	e := &output.Error{Code: "api_error", Message: ae.Message, Exit: output.ExitAPI, Err: err}
	switch {
	case strings.Contains(strings.ToLower(ae.Message), "not supported for this pack"):
		// Token is fine; the Site24x7 subscription has no API access.
		e.Code, e.Exit, e.Hint = "plan_no_api", output.ExitAuth, "the Site24x7 plan on this account does not include API access; use an account whose plan supports the API"
	case ae.HTTPStatus == 429:
		return rateLimitedOutput("Site24x7", ae.RetryAfter, err)
	case ae.HTTPStatus == 401 && ae.Auth == api.AuthDenied:
		// Also the live answer for an ID that belongs to no record of this
		// account (another account's prefix): error_code 1100 on every endpoint.
		e.Code, e.Exit, e.Hint = codeAccessDenied, output.ExitAuth, hintAccessDenied
	case ae.HTTPStatus == 401 && ae.Auth == api.AuthInvalid:
		e.Code, e.Exit, e.Hint = codeAuthRejected, output.ExitAuth, hintLogin
	case ae.HTTPStatus == 401 || ae.HTTPStatus == 403:
		e.Code, e.Exit, e.Hint = codeAuthRejected, output.ExitAuth, "run: s247cli auth login (check the token has the needed scope)"
	case ae.HTTPStatus == 400 && ae.Code == codeInvalidMonitorID:
		// "Invalid Monitor ID." (logs monitor): the ID has the right form but is no monitor.
		e.Code, e.Exit, e.Hint = "not_found", output.ExitNotFound, "check the ID: s247cli monitors list"
	case ae.HTTPStatus == 404:
		e.Code, e.Exit, e.Hint = "not_found", output.ExitNotFound, "check the ID: s247cli monitors list, s247cli monitors groups list"
	case ae.HTTPStatus >= 500:
		e.Code, e.Exit, e.Hint = "temporary", output.ExitRetry, "retry later"
	}
	return e
}

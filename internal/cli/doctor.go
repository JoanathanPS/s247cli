package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/dc"
	"github.com/JoanathanPS/s247cli/internal/output"
)

// doctorCheck is one line of the doctor report.
type doctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, fail or skip
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
	exit   int    // exit code if this check is the first failure
}

const (
	checkOK   = "ok"
	checkFail = "fail"
	checkSkip = "skip"
)

func okCheck(name, detail string) doctorCheck {
	return doctorCheck{Name: name, Status: checkOK, Detail: detail}
}

func failCheck(name string, exit int, detail, fix string) doctorCheck {
	return doctorCheck{Name: name, Status: checkFail, Detail: detail, Fix: fix, exit: exit}
}

func newDoctorCmd(a *app) *cobra.Command {
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check login, data center, network and token store; say how to fix each problem",
		Long: `Run a set of checks and print ok, fail or skip for each, with a concrete fix
for every failure:

  version          the binary's version
  config           the config file and the profile in use
  token_store      the OS keyring, or the credentials file when there is none
  login            a stored (or S247_ACCESS_TOKEN) credential and its expiry
  data_center      the data center is known and matches the login
  network_accounts the Zoho accounts server answers
  network_api      the Site24x7 API host answers
  api_auth         one real API call (GET /monitors/status/count) succeeds

Needs no login. The API call skips when there is no login. Nothing is changed
and the response cache is never used.

Output (JSON): {"data":{"ok":true,"profile","dc","checks":[{"name","status","detail","fix"}]}}.
Exit code: 0 when every check passes; otherwise the first failure decides:
3 login or API auth, 5 network, 2 config or data center, 1 other. The report
is still printed on stdout.`,
		Example: `  s247cli doctor
  s247cli doctor --profile work -o json
  s247cli doctor --timeout 20s`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			checks := a.runDoctor(cmd.Context(), timeout)
			failed := 0
			firstExit := 0
			var names []string
			for _, c := range checks {
				if c.Status == checkFail {
					failed++
					names = append(names, c.Name)
					if firstExit == 0 {
						firstExit = c.exit
					}
				}
			}
			r := a.renderer(cmd)
			var err error
			if r.Format == output.Table {
				err = r.Write(checks, nil, "name", "status", "detail", "fix")
			} else {
				code := a.settings.DC
				if code == "" {
					code = dc.Default
				}
				err = r.Write(map[string]any{"ok": failed == 0, "profile": a.settings.Profile, "dc": code, "checks": checks}, nil)
			}
			if err != nil {
				return err
			}
			if failed > 0 {
				return output.Errorf(firstExit, "doctor_failed", "apply the fixes above, then run: s247cli doctor",
					"%d check(s) failed: %s", failed, strings.Join(names, ", "))
			}
			return nil
		},
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "time allowed for each network check")
	return apiDoc(cmd, scopeReports, "2.0", `{"data":{"ok","profile","dc","checks":[{"name","status":"ok|fail|skip","detail","fix"}]}}; exit 0 only when all pass`, "GET /monitors/status/count")
}

func (a *app) runDoctor(ctx context.Context, timeout time.Duration) []doctorCheck {
	var checks []doctorCheck
	checks = append(checks, okCheck("version", fmt.Sprintf("%s (commit %s, built %s)", version, commit, date)))

	cfg := "no config file; defaults and environment in use"
	if a.settings.ConfigPath != "" {
		cfg = "config " + a.settings.ConfigPath
	}
	checks = append(checks, okCheck("config", fmt.Sprintf("%s; profile %q", cfg, a.settings.Profile)))

	st := a.storeStatus()
	if st.OK {
		checks = append(checks, okCheck("token_store", st.Name+": "+st.Detail))
	} else {
		checks = append(checks, failCheck("token_store", output.ExitAPI, st.Detail,
			"set S247_TOKEN_STORE=file and make sure "+a.settings.ConfigDir+" is writable, or use S247_ACCESS_TOKEN"))
	}

	t, loginCheck := a.doctorLogin()
	checks = append(checks, loginCheck)

	code, dcCheck := a.doctorDC(t)
	checks = append(checks, dcCheck)

	accounts, apiBase := a.deps.AccountsURL, a.deps.APIURL
	if d, err := dc.ByCode(code); err == nil {
		if accounts == "" {
			accounts = d.AccountsURL
			if t != nil && t.AccountsServer != "" {
				accounts = t.AccountsServer
			}
		}
		if apiBase == "" {
			apiBase = d.APIURL
		}
	}
	if accounts == "" || apiBase == "" {
		checks = append(checks, doctorCheck{Name: "network_accounts", Status: checkSkip, Detail: "data center unknown"},
			doctorCheck{Name: "network_api", Status: checkSkip, Detail: "data center unknown"})
	} else {
		checks = append(checks, a.reach(ctx, "network_accounts", accounts, timeout), a.reach(ctx, "network_api", apiBase, timeout))
	}

	checks = append(checks, a.doctorAPI(ctx, t, loginCheck, timeout))
	return checks
}

func (a *app) doctorLogin() (*auth.Token, doctorCheck) {
	loginFix := "run: s247cli auth login"
	if a.settings.Profile != "default" {
		loginFix += " --profile " + a.settings.Profile
	}
	t, src, err := a.provider().Current()
	switch {
	case errors.Is(err, auth.ErrNotLoggedIn):
		return nil, failCheck("login", output.ExitAuth, fmt.Sprintf("not logged in (profile %q)", a.settings.Profile), loginFix)
	case err != nil:
		return nil, failCheck("login", output.ExitAuth, "cannot read the stored login: "+err.Error(),
			loginFix+" (or remove the corrupt credentials file shown in token_store)")
	case src == "env":
		return t, okCheck("login", "using S247_ACCESS_TOKEN (not refreshable)")
	}
	now := a.deps.Now()
	switch {
	case t.ExpiresAt.IsZero():
		return t, okCheck("login", "logged in via "+src)
	case t.ExpiresAt.After(now):
		return t, okCheck("login", fmt.Sprintf("logged in via %s; access token expires in %s", src, t.ExpiresAt.Sub(now).Round(time.Second)))
	case t.RefreshToken != "":
		return t, okCheck("login", "logged in via "+src+"; access token expired, it refreshes on the next call")
	}
	return t, failCheck("login", output.ExitAuth, "access token expired and there is no refresh token", loginFix)
}

// doctorDC returns the data center code in effect and its check.
func (a *app) doctorDC(t *auth.Token) (string, doctorCheck) {
	want := a.settings.DC
	have := ""
	if t != nil {
		have = t.DC
	}
	code := want
	if code == "" {
		code = have
	}
	if code == "" {
		return dc.Default, okCheck("data_center", "none configured; using the default "+dc.Default+" (set --dc or S247_DC if your account is elsewhere)")
	}
	d, err := dc.ByCode(code)
	if err != nil {
		return code, failCheck("data_center", output.ExitUsage, err.Error(), "use one of: "+strings.Join(dc.Codes(), ", "))
	}
	if want != "" && have != "" && !strings.EqualFold(want, have) {
		return code, failCheck("data_center", output.ExitUsage,
			fmt.Sprintf("--dc/S247_DC/config says %q but the login is for %q", want, have),
			"drop the override, or log in again: s247cli auth login --dc "+want)
	}
	return d.Code, okCheck("data_center", fmt.Sprintf("%s (%s)", d.Code, d.Name))
}

// reach reports whether the host answers HTTP at all; any status counts.
func (a *app) reach(ctx context.Context, name, url string, timeout time.Duration) doctorCheck {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return failCheck(name, output.ExitAPI, err.Error(), "check the URL")
	}
	req.Header.Set("User-Agent", "s247cli/"+version)
	hc := a.deps.HTTP
	if hc == nil {
		hc = &http.Client{}
	}
	resp, err := hc.Do(req)
	if err != nil {
		fix := "check your internet connection, proxy and firewall: " + url + " must be reachable over HTTPS"
		if api.IsTimeout(err) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			fix = "the host did not answer in time; retry, raise --timeout, or check the proxy/firewall for " + url
		}
		return failCheck(name, output.ExitRetry, err.Error(), fix)
	}
	_ = resp.Body.Close()
	return okCheck(name, fmt.Sprintf("%s answered HTTP %d", url, resp.StatusCode))
}

func (a *app) doctorAPI(ctx context.Context, t *auth.Token, login doctorCheck, timeout time.Duration) doctorCheck {
	if t == nil || login.Status != checkOK {
		return doctorCheck{Name: "api_auth", Status: checkSkip, Detail: "needs a valid login"}
	}
	c, err := a.apiClient(t)
	if err != nil {
		return failCheck("api_auth", output.ExitUsage, err.Error(), "check the data center")
	}
	c.Cache = nil
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if _, err := c.Get(ctx, "/monitors/status/count", nil); err != nil {
		e := output.AsError(apiError(err))
		fix := e.Hint
		if fix == "" {
			fix = "run: s247cli auth status --verify"
		}
		return failCheck("api_auth", e.Exit, e.Message, fix)
	}
	return okCheck("api_auth", "Site24x7 accepted the token (GET /monitors/status/count)")
}

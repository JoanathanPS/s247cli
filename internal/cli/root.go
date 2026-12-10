// Package cli builds the s247cli command tree. Commands are created by
// factories (no package-level command state) so tests can run them in-process.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/config"
	"github.com/JoanathanPS/s247cli/internal/dc"
	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/useragent"
)

// Build info, stamped by GoReleaser via -ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// Deps are the outside-world hooks. Zero values use the real thing.
type Deps struct {
	Stdout, Stderr io.Writer
	Env            func(string) string
	IsTTY          func() bool
	Store          auth.Store
	// Provider replaces Zoho OAuth entirely when set (Store is then unused).
	Provider auth.Provider
	// WriteProvider replaces the write login (auth login --write) when set.
	// Read commands never use it.
	WriteProvider auth.Provider
	HTTP          *http.Client
	Now           func() time.Time
	OpenBrowser   func(string) error
	GOOS          string
	// Overrides used by tests to point at mock servers.
	AccountsURL string
	APIURL      string
	// ReleasesURL overrides the GitHub "latest release" endpoint (tests only).
	ReleasesURL string
	Sleep       func(context.Context, time.Duration) error

	// Stdin feeds commands that read input (mcp). Nil means os.Stdin.
	Stdin io.Reader
}

func (d *Deps) fill() {
	if d.Stdout == nil {
		d.Stdout = os.Stdout
	}
	if d.Stderr == nil {
		d.Stderr = os.Stderr
	}
	if d.Env == nil {
		d.Env = os.Getenv
	}
	if d.IsTTY == nil {
		d.IsTTY = func() bool { return term.IsTerminal(int(os.Stdout.Fd())) }
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.OpenBrowser == nil {
		d.OpenBrowser = auth.OpenBrowser
	}
	if d.GOOS == "" {
		d.GOOS = runtime.GOOS
	}
}

// app holds per-invocation state shared by commands.
type app struct {
	deps     *Deps
	flags    globalFlags
	settings config.Settings
	render   *output.Renderer
	agent    string

	guardMu sync.Mutex
	guards  map[string]*auth.RefreshGuard
}

// guard returns the refresh guard for a store key, one per key and process, so
// every request of a run shares one refresh budget.
func (a *app) guard(key string) *auth.RefreshGuard {
	a.guardMu.Lock()
	defer a.guardMu.Unlock()
	if a.guards == nil {
		a.guards = map[string]*auth.RefreshGuard{}
	}
	g := a.guards[key]
	if g == nil {
		g = &auth.RefreshGuard{}
		a.guards[key] = g
	}
	return g
}

type globalFlags struct {
	output  string
	profile string
	dc      string
	pretty  bool
	jq      string
	jqRaw   bool
	cache   bool
	noCache bool
}

// NewRootCmd builds the full command tree.
func NewRootCmd(deps *Deps) *cobra.Command {
	root, _ := newRoot(deps)
	return root
}

func newRoot(deps *Deps) (*cobra.Command, *app) {
	if deps == nil {
		deps = &Deps{}
	}
	deps.fill()
	a := &app{deps: deps}

	root := &cobra.Command{
		Use:   "s247cli",
		Short: "Site24x7 from the command line, for AI agents and people",
		Long: `s247cli reads Site24x7 monitoring data: current status, monitors, reports,
dashboards and logs. It reads by default; the write commands (maintenance,
automations, apply) dry-run first and change Site24x7 only with --yes.

Output: compact JSON on stdout when piped or run by an AI agent, a table in an
interactive terminal. Force a format with -o json|yaml|table. JSON is indented
on a terminal (unless an agent is detected); --pretty forces indentation.
Success is one JSON document: {"data":...,"meta":{...}}.
Errors go to stderr as {"error":{"code","message","hint"}}.
--jq EXPR filters that document with a jq expression and prints each result
on its own line, compact. It works with JSON output only (not mcp, watch or
completion). Errors on stderr are never filtered.

Exit codes: 0 ok, 1 API error, 2 usage, 3 auth, 4 not found, 5 rate limited,
6 needs confirmation (a write ran as a dry run; nothing was sent).

Start with:  s247cli auth login
Agents: run "s247cli schema" for every command, flag and output shape.`,
		Example: `  s247cli auth login --dc in
  s247cli auth status
  s247cli auth status -o json
  s247cli status --jq '.data[] | select(.status=="down") | .name'
  s247cli monitors list --jq '.data | length'`,
		Version:       fmt.Sprintf("%s (commit %s, built %s)", version, commit, date),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return a.init(cmd)
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true // newCompletionCmd has install help
	root.SetOut(deps.Stdout)
	root.SetErr(deps.Stderr)
	if deps.Stdin != nil {
		root.SetIn(deps.Stdin)
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return output.Usage("%s", err.Error()) })

	pf := root.PersistentFlags()
	pf.StringVarP(&a.flags.output, "output", "o", "", "output format: json, yaml, table, markdown (investigate only) (default: json when piped or run by an agent, else table)")
	pf.StringVar(&a.flags.jq, "jq", "", "filter the JSON document with a jq expression; prints each result on its own line like jq -c. JSON output only, not with -o yaml/table. Example: --jq '.data[].name'")
	pf.BoolVar(&a.flags.jqRaw, "jq-raw", false, "with --jq, print string results without JSON quotes")
	pf.StringVar(&a.flags.profile, "profile", "", "named profile from the config file (env S247_PROFILE)")
	pf.BoolVar(&a.flags.pretty, "pretty", false, "indent JSON by 2 spaces (default: indented on a terminal, compact when piped or run by an agent)")
	pf.BoolVar(&a.flags.cache, "cache", false, "reuse recent API responses from a small disk cache (60s by default; env S247_CACHE, config cache = true). Agents need S247_CACHE=1")
	pf.BoolVar(&a.flags.noCache, "no-cache", false, "never use the response cache, even if the config turns it on")
	pf.StringVar(&a.flags.dc, "dc", "", "data center: "+strings.Join(dc.Codes(), ", ")+" (env S247_DC)")

	root.AddCommand(newAuthCmd(a), newCurrentStatusCmd(a), newMonitorsCmd(a), newReportsCmd(a), newLogsCmd(a), newDashboardsCmd(a), newInvestigateCmd(a), newMaintenanceCmd(a), newAutomationsCmd(a), newApplyCmd(a), newAPICmd(a), newSchemaCmd(a), newExplainCmd(a), newVersionCmd(a), newDoctorCmd(a), newWatchCmd(a), newCompletionCmd(a), newProfilesCmd(a))
	root.AddCommand(readGroupCmds(a)...)
	root.AddCommand(newMCPCmd(a))
	registerFlagCompletions(root)
	return root, a
}

func (a *app) init(cmd *cobra.Command) error {
	a.agent = output.DetectAgent(a.deps.Env)
	format, err := output.Resolve(a.flags.output, a.deps.Env, a.deps.IsTTY(), a.agent)
	a.render = &output.Renderer{Format: output.JSON, Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), Agent: a.agent,
		Pretty: output.PrettyJSON(a.flags.pretty, a.deps.IsTTY(), a.agent)}
	if err != nil {
		return err
	}
	if format == output.Markdown && cmd.Annotations[output.MarkdownAnnotation] == "" {
		return output.Usage("-o markdown is only supported by investigate; use json, yaml or table")
	}
	a.render.Format = format
	if err := a.initJQ(cmd, format); err != nil {
		return err
	}
	if a.flags.dc != "" {
		if _, err := dc.ByCode(a.flags.dc); err != nil {
			return output.Usage("%s", err.Error())
		}
	}
	s, err := config.Load(a.deps.Env, a.flags.profile, a.flags.dc)
	if err != nil {
		return output.Errorf(output.ExitUsage, "config_error", "check the config file", "%s", err.Error())
	}
	a.settings = s
	if a.deps.Store == nil && a.deps.Provider == nil {
		a.deps.Store = auth.DefaultStore(s.ConfigDir, a.deps.Env)
	}
	return nil
}

// initJQ compiles --jq before any network call. The expression filters the
// JSON document, so it needs JSON output: an explicit -o other than json is a
// usage error, and a default (terminal table, S247_OUTPUT) is forced to JSON.
func (a *app) initJQ(cmd *cobra.Command, format string) error {
	if !cmd.Flags().Changed("jq") {
		if a.flags.jqRaw {
			return output.Usage("--jq-raw needs --jq")
		}
		return nil
	}
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "mcp", "watch", "completion":
			return output.Usage("--jq is not supported by %s", c.Name())
		}
	}
	if a.flags.output != "" && format != output.JSON {
		return output.Usage("--jq works with JSON output only; drop -o %s or use -o json", a.flags.output)
	}
	j, err := output.CompileJQ(a.flags.jq)
	if err != nil {
		return err
	}
	j.Raw = a.flags.jqRaw
	a.render.JQ = j
	a.render.Format = output.JSON
	return nil
}

// renderer returns the renderer, building a fallback if init never ran
// (e.g. flag parse errors).
func (a *app) renderer(cmd *cobra.Command) *output.Renderer {
	if a.render != nil {
		return a.render
	}
	agent := output.DetectAgent(a.deps.Env)
	f, err := output.Resolve(a.flags.output, a.deps.Env, a.deps.IsTTY(), agent)
	if err != nil {
		f = output.JSON
	}
	return &output.Renderer{Format: f, Out: cmd.OutOrStdout(), Err: cmd.ErrOrStderr(), Agent: agent,
		Pretty: output.PrettyJSON(a.flags.pretty, a.deps.IsTTY(), agent)}
}

// userAgent is the one User-Agent every HTTP request of this process sends.
func (a *app) userAgent() string {
	detected := output.DetectAgent(a.deps.Env)
	return useragent.Build(version, useragent.AgentName(a.deps.Env, detected))
}

// provider returns the auth provider. Commands use only this interface.
func (a *app) provider() auth.Provider { return a.providerFor(a.settings.Profile) }

// providerFor is provider for another profile: its login lives under its
// own key in the token store.
func (a *app) providerFor(profile string) auth.Provider {
	if a.deps.Provider != nil {
		return a.deps.Provider
	}
	envToken := a.settings.AccessToken
	if profile != a.settings.Profile {
		envToken = "" // S247_ACCESS_TOKEN belongs to the profile in use only
	}
	return &auth.ZohoProvider{
		Store: a.deps.Store, Profile: profile, HTTP: a.deps.HTTP, UserAgent: a.userAgent(), Now: a.deps.Now,
		ClientID: a.settings.ClientID, ClientIDFromEnv: a.settings.ClientIDEnv,
		ClientSecret: a.settings.ClientSecret, SecretFromEnv: a.settings.ClientSecretEnv,
		ClientFile: a.settings.ClientFile, ConfigDir: a.settings.ConfigDir,
		EnvToken: envToken, EnvDC: a.settings.DC, Guard: a.guard(profile),
		OpenBrowser: a.deps.OpenBrowser, Sleep: a.deps.Sleep, AccountsURL: a.deps.AccountsURL,
		BrowserAvailable: func() (bool, string) { return auth.BrowserAvailable(a.deps.GOOS, a.deps.Env) },
	}
}

// writeProvider returns the provider of the separate write login. Its token
// sits under auth.WriteKey(profile) in the same store, and its env token is
// S247_WRITE_ACCESS_TOKEN only: S247_ACCESS_TOKEN never authorizes a write.
// Only auth login/status/logout --write and the write commands call this.
func (a *app) writeProvider() auth.Provider {
	if a.deps.WriteProvider != nil {
		return a.deps.WriteProvider
	}
	p := a.provider()
	zp, ok := p.(*auth.ZohoProvider)
	if !ok {
		return noWriteProvider{}
	}
	w := *zp
	w.Profile = auth.WriteKey(a.settings.Profile)
	w.Guard = a.guard(w.Profile)
	w.EnvToken = a.settings.WriteAccessToken
	return &w
}

// noWriteProvider stands in when a custom read provider has no write login.
type noWriteProvider struct{}

func (noWriteProvider) Login(context.Context, auth.LoginRequest) (*auth.Token, error) {
	return nil, errNoWriteProvider
}
func (noWriteProvider) Current() (*auth.Token, string, error) { return nil, "", auth.ErrNotLoggedIn }
func (noWriteProvider) Token(context.Context, bool) (*auth.Token, error) {
	return nil, auth.ErrNotLoggedIn
}
func (noWriteProvider) Refresh(context.Context) (*auth.Token, error) {
	return nil, auth.ErrNotRefreshable
}
func (noWriteProvider) Logout(context.Context, auth.LogoutRequest) (auth.LogoutResult, error) {
	return auth.LogoutResult{}, nil
}
func (noWriteProvider) StoreName() string { return "none" }

var errNoWriteProvider = errors.New("this auth provider has no write login")

// apiClient returns a Site24x7 client for the logged-in data center.
func (a *app) apiClient(t *auth.Token) (*api.Client, error) {
	base := a.deps.APIURL
	if base == "" {
		code := t.DC
		if code == "" {
			code = a.settings.DC
		}
		if code == "" {
			code = dc.Default
		}
		d, err := dc.ByCode(code)
		if err != nil {
			return nil, err
		}
		base = d.APIURL
	}
	p := a.provider()
	ua := a.userAgent()
	cl := &api.Client{
		BaseURL:   base,
		HTTP:      a.deps.HTTP,
		UserAgent: ua,
		Token: func(ctx context.Context, force bool) (string, error) {
			tok, err := p.Token(ctx, force)
			if err != nil {
				return "", authError(err)
			}
			return tok.AccessToken, nil
		},
	}
	if rc := a.responseCache(); rc != nil {
		cl.Cache = rc
		cl.CacheScope = a.settings.Profile + "|" + dcCode(a, t)
	}
	return cl, nil
}

// Execute runs the CLI and returns the process exit code. Errors are
// rendered once, here.
func Execute(ctx context.Context, deps *Deps, args []string) int {
	root, a := newRoot(deps)
	root.SetArgs(args)
	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		return output.ExitOK
	}
	e := output.AsError(mapErr(err))
	a.renderer(cmd).WriteError(e)
	return e.Exit
}

// mapErr turns cobra's untyped usage errors into typed ones.
func mapErr(err error) error {
	msg := err.Error()
	for _, p := range []string{"unknown command", "unknown flag", "unknown shorthand", "accepts ", "requires at least", "invalid argument", "flag needs an argument"} {
		if strings.Contains(msg, p) {
			return output.Usage("%s", msg)
		}
	}
	return err
}

// storeStatus probes the credential store for `doctor`.
func (a *app) storeStatus() auth.StoreStatus {
	if a.deps.Store == nil {
		return auth.StoreStatus{Name: a.provider().StoreName(), OK: true, Detail: "custom auth provider"}
	}
	return auth.ProbeStore(a.deps.Store)
}

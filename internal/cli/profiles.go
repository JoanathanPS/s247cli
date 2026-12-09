package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/config"
	"github.com/JoanathanPS/s247cli/internal/output"
)

func newProfilesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profiles",
		Short: "List the named profiles (accounts) on this machine",
		Long: `A profile is a named account setup: its own [profiles.<name>] section in the
config file and its own stored login. Choose one for any command with the
global --profile <name> flag or S247_PROFILE. Without either, the config's
default_profile applies, else "default" (the profile earlier versions used,
so existing logins keep working).

  s247cli auth login --profile work      log in as "work"
  s247cli status --profile work          use that login
  s247cli auth logout --profile work     remove only that login

Profile names: letters, digits, '.', '_' or '-'.`,
		Example: `  s247cli profiles list
  s247cli profiles list -o table`,
	}
	cmd.AddCommand(newProfilesListCmd(a))
	return cmd
}

func newProfilesListCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List profiles with their data center and login state",
		Long: `List the profiles in the config file plus "default", and whether each has a
stored login. Tokens are never printed. The profile in use is marked "current".

Logins made only through S247_ACCESS_TOKEN are not stored and not listed.`,
		Example: `  s247cli profiles list
  s247cli profiles list --profile work`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			names, err := config.ProfileNames(a.deps.Env)
			if err != nil {
				return output.Errorf(output.ExitUsage, "config_error", "check the config file", "%s", err.Error())
			}
			if !contains(names, a.settings.Profile) {
				names = append(names, a.settings.Profile)
			}
			type row struct {
				Name     string `json:"name"`
				Current  bool   `json:"current"`
				LoggedIn bool   `json:"logged_in"`
				DC       string `json:"dc,omitempty"`
				Flow     string `json:"flow,omitempty"`
			}
			rows := make([]row, 0, len(names))
			for _, n := range names {
				r := row{Name: n, Current: n == a.settings.Profile}
				t, _, err := a.providerFor(n).Current()
				switch {
				case err == nil:
					r.LoggedIn, r.DC, r.Flow = true, t.DC, t.Flow
				case errors.Is(err, auth.ErrNotLoggedIn):
				default:
					return err
				}
				rows = append(rows, r)
			}
			return a.renderer(cmd).Write(rows, &output.Meta{Count: len(rows)}, "name", "current", "logged_in", "dc", "flow")
		},
	}
	return apiDoc(cmd, "", "", `{"data":[{"name","current","logged_in","dc","flow"}],"meta":{"count"}}`)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

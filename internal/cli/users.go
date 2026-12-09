package cli

import (
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const userShape = `{"id","name","role","user_groups","notify_by","is_contact","invited","email"}`

func newUsersCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "users",
		Aliases: []string{"user"},
		Short:   "List users and user groups",
		Long: `Users of the Site24x7 account, and the user groups that receive alerts.

Email addresses and phone numbers are personal data: users print without them.
--email adds the address; the mobile number is never printed (--full redacts it).

API: GET /users, /users/{id} (scope Site24x7.Account.Read);
GET /user_groups, /user_groups/{id} (scope Site24x7.Admin.Read).`,
		Example: `  s247cli users list
  s247cli users list --role admin --email -o table
  s247cli users groups list`,
	}
	cmd.AddCommand(newUsersListCmd(a), newUsersGetCmd(a), newUserGroupsCmd(a))
	return cmd
}

func newUsersListCmd(a *app) *cobra.Command {
	var (
		name, role, group string
		email             bool
	)
	return listCmd[site24x7.User]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List users",
		Long: `List users.

Output (JSON):
  {"data":[` + userShape + `],"meta":{"count":N,"truncated":false}}
"role" is one of ` + strings.Join(site24x7.UserRoleNames(), ", ") + `. "notify_by" names the alert mediums
(email, sms, voice_call, im, twitter). "email" appears only with --email.

--name matches part of the name, any case. --role matches the role name.
--group keeps users in that user group ID.`,
		Example: `  s247cli users list
  s247cli users list --role operator
  s247cli users list --group 113770000014101149 --email`,
		Noun: "users", Path: "/users",
		Scope: scopeAccount, Endpoints: []string{"GET /users"},
		Shape:  `{"data":[` + userShape + `],"meta":{"count","truncated"}}; --full: the API records (mobile numbers redacted)`,
		Cols:   site24x7.UserColumns,
		Redact: true,
		Conv:   func(rec map[string]any) site24x7.User { return site24x7.UserFrom(rec, email) },
		Keep: func(u site24x7.User) bool {
			if name != "" && !containsFold(u.Name, name) {
				return false
			}
			if role != "" && !strings.EqualFold(u.Role, role) {
				return false
			}
			if group != "" {
				for _, g := range u.UserGroups {
					if g == group {
						return true
					}
				}
				return false
			}
			return true
		},
		Query: func() (url.Values, error) {
			if group != "" {
				if err := checkID("group", group); err != nil {
					return nil, err
				}
			}
			if role != "" && !containsString(site24x7.UserRoleNames(), strings.ToLower(role)) {
				return nil, output.Usage("bad --role %q: want one of %s", role, strings.Join(site24x7.UserRoleNames(), ", "))
			}
			return nil, nil
		},
		Flags: func(cmd *cobra.Command) {
			f := cmd.Flags()
			f.StringVar(&name, "name", "", "only users whose name contains this text (any case)")
			f.StringVar(&role, "role", "", "only users with this role: "+strings.Join(site24x7.UserRoleNames(), ", "))
			f.StringVar(&group, "group", "", "only users in this user group ID")
			f.BoolVar(&email, "email", false, "add each user's email address")
		},
	}.build(a)
}

func newUsersGetCmd(a *app) *cobra.Command {
	var email bool
	cmd := getCmd[site24x7.User]{
		Use:   "get <user_id>",
		Short: "Show one user",
		Long: `Show one user by numeric ID (from "s247cli users list").

Output: ` + userShape + `. "email" appears only with --email. --full returns the API's record with
the mobile number redacted. Exit code 4 if the user does not exist.`,
		Example: "  s247cli users get 113770000041267039 --email",
		IDName:  "user_id", Path: "/users/%s",
		Scope: scopeAccount, Endpoints: []string{"GET /users/{id}"},
		Shape:  `{"data":` + userShape + `}; --full: the API record (mobile number redacted)`,
		Cols:   append(append([]string{}, site24x7.UserColumns...), "is_contact", "invited"),
		Redact: true,
		Conv:   func(rec map[string]any) site24x7.User { return site24x7.UserFrom(rec, email) },
	}.build(a)
	cmd.Flags().BoolVar(&email, "email", false, "add the user's email address")
	return cmd
}

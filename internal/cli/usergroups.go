package cli

import (
	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const userGroupShape = `{"id","name","product","user_ids","user_count","attribute_group_id"}`

func newUserGroupsCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "groups",
		Aliases: []string{"group"},
		Short:   "List user groups (who gets alerts)",
		Long: `User groups are sets of users that notification profiles and on-call schedules alert.

API: GET /user_groups, /user_groups/{id} (scope Site24x7.Admin.Read).`,
		Example: `  s247cli users groups list
  s247cli users groups get 113770000041195204`,
	}
	cmd.AddCommand(newUserGroupsListCmd(a), newUserGroupsGetCmd(a))
	return cmd
}

func newUserGroupsListCmd(a *app) *cobra.Command {
	var name string
	return listCmd[site24x7.UserGroup]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List user groups",
		Long: `List user groups.

Output (JSON):
  {"data":[` + userGroupShape + `],"meta":{"count":N,"truncated":false}}
"product" is site24x7, statusiq or cloudspend. "user_ids" are user IDs: use
"s247cli users get <id>" for a user.

--name matches part of the name, any case.`,
		Example: `  s247cli users groups list
  s247cli users groups list --name manager -o table`,
		Noun: "user groups", Path: "/user_groups",
		Scope: scopeAdmin, Endpoints: []string{"GET /user_groups"},
		Shape:    `{"data":[` + userGroupShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.UserGroupColumns,
		FullCols: []string{"user_group_id", "display_name", "product_id", "users"},
		Conv:     site24x7.UserGroupFrom,
		Keep:     func(g site24x7.UserGroup) bool { return name == "" || containsFold(g.Name, name) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only groups whose name contains this text (any case)")
		},
	}.build(a)
}

func newUserGroupsGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.UserGroup]{
		Use:   "get <user_group_id>",
		Short: "Show one user group",
		Long: `Show one user group by numeric ID.

Output: ` + userGroupShape + `. --full returns the API's record unchanged.
Exit code 4 if it does not exist.`,
		Example: "  s247cli users groups get 113770000041195204",
		IDName:  "user_group_id", Path: "/user_groups/%s",
		Scope: scopeAdmin, Endpoints: []string{"GET /user_groups/{id}"},
		Shape: `{"data":` + userGroupShape + `}; --full: the API record`,
		Cols:  site24x7.UserGroupColumns,
		Conv:  site24x7.UserGroupFrom,
	}.build(a)
}

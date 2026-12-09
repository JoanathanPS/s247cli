package cli

import "github.com/spf13/cobra"

// Scopes of the read groups that are not in schema.go.
const scopeAccount = "Site24x7.Account.Read"

// readGroupCmds are the top-level read command groups for the rest of the
// API (tags, profiles, users, maintenance, ...). root.go adds them in one go.
func readGroupCmds(a *app) []*cobra.Command {
	return []*cobra.Command{
		newTagsCmd(a),
		newMonitorProfilesCmd(a),
		newUsersCmd(a),
		newAuditCmd(a),
		newOnCallCmd(a),
		newStatusPagesCmd(a),
		newAnomaliesCmd(a),
		newAPMCmd(a),
		newRUMCmd(a),
		newMSPCmd(a),
	}
}

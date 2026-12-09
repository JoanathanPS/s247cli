package cli

import "github.com/spf13/cobra"

// readGroupCmds are the top-level read command groups for the rest of the
// API (tags, profiles, users, maintenance, ...). root.go adds them in one go.
func readGroupCmds(a *app) []*cobra.Command {
	return []*cobra.Command{
		newTagsCmd(a),
		newMonitorProfilesCmd(a),
	}
}

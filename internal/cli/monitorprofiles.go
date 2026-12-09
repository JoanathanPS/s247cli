package cli

import "github.com/spf13/cobra"

// newMonitorProfilesCmd is the parent of the profile commands a monitor
// uses: threshold, notification and location profiles. ("profiles" is the
// account-profile command.)
func newMonitorProfilesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "monitor-profiles",
		Aliases: []string{"mprofiles"},
		Short:   "Threshold, notification and location profiles",
		Long: `The configuration profiles that monitors point to: when a poll counts as trouble
or down (threshold), who is told and how (notification), and where polls run
from (location). Not the same as "s247cli profiles", which lists login profiles.

API: GET /threshold_profiles (version 2.1), /notification_profiles,
/location_profiles (scope Site24x7.Admin.Read).`,
		Example: `  s247cli monitor-profiles threshold list
  s247cli monitor-profiles notification get 113770000041409003
  s247cli mprofiles location list`,
	}
	cmd.AddCommand(newThresholdProfilesCmd(a), newNotificationProfilesCmd(a), newLocationProfilesCmd(a))
	return cmd
}

package cli

import "github.com/spf13/cobra"

func newMaintenanceCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "maintenance",
		Short: "Scheduled maintenance windows",
		Long: `Scheduled maintenance windows.

create, update and delete write to Site24x7. They are dry runs unless --yes is
given: they print the plan and exit 6 without sending anything. --yes needs the
separate write login (s247cli auth login --write).`,
		Example: `  s247cli maintenance create --name "DB patch" --monitor 123 --type once --start-date 2026-12-20 --start-time 22:00 --end-date 2026-12-20 --end-time 23:00
  s247cli maintenance delete 456 --confirm-name "DB patch" --yes`,
	}
	cmd.AddCommand(maintenanceReadCmds(a)...)
	cmd.AddCommand(maintenanceWriteCmds(a)...)
	return cmd
}

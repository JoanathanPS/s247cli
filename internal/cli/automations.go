package cli

import "github.com/spf13/cobra"

func newAutomationsCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "automations",
		Short: "IT automations (actions run when a monitor changes state)",
		Long: `IT automations.

create, update and map write to Site24x7. They are dry runs unless --yes is
given: they print the plan and exit 6 without sending anything. --yes needs the
separate write login (s247cli auth login --write).`,
		Example: `  s247cli automations create --name "Page on-call" --url https://hooks.example.com/site24x7
  s247cli automations map 25000001020037 --monitor 123412341234123411 --on down`,
	}
	cmd.AddCommand(automationsReadCmds(a)...)
	cmd.AddCommand(automationsWriteCmds(a)...)
	return cmd
}

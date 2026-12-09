package cli

import (
	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const (
	onCallShape  = `{"id","name","timezone","shift_count","user_group_ids"}`
	onCallDetail = `"shifts":[{"name","start","duration_h","user_group_ids"}],"rotation","excluded_days"`
)

func newOnCallCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "oncall",
		Aliases: []string{"on-call"},
		Short:   "On-call schedules",
		Long: `On-call schedules say which user groups are alerted in which shift.

API: GET /on_call_schedules, /on_call_schedules/{id} (scope Site24x7.Admin.Read).`,
		Example: `  s247cli oncall list
  s247cli oncall get 113770000041197744`,
	}
	cmd.AddCommand(newOnCallListCmd(a), newOnCallGetCmd(a))
	return cmd
}

func newOnCallListCmd(a *app) *cobra.Command {
	var name string
	return listCmd[site24x7.OnCall]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List on-call schedules",
		Long: `List on-call schedules.

Output (JSON):
  {"data":[` + onCallShape + `],"meta":{"count":N,"truncated":false}}
"user_group_ids" are the groups used in any shift; use "s247cli users groups get <id>".
"oncall get" adds the shifts, rotation and excluded days.

--name matches part of the schedule name, any case.`,
		Example: `  s247cli oncall list
  s247cli oncall list --name devops -o table`,
		Noun: "schedules", Path: "/on_call_schedules",
		Scope: scopeAdmin, Endpoints: []string{"GET /on_call_schedules"},
		Shape:    `{"data":[` + onCallShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.OnCallColumns,
		FullCols: []string{"on_call_schedule_id", "schedule_name", "timezone"},
		Conv:     site24x7.OnCallFrom,
		Keep:     func(o site24x7.OnCall) bool { return name == "" || containsFold(o.Name, name) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only schedules whose name contains this text (any case)")
		},
	}.build(a)
}

func newOnCallGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.OnCall]{
		Use:   "get <schedule_id>",
		Short: "Show one on-call schedule with its shifts",
		Long: `Show one on-call schedule by numeric ID.

Output: {"data":{` + onCallShape[1:len(onCallShape)-1] + `,` + onCallDetail + `}}.
"duration_h" is the shift length in hours. --full returns the API's record unchanged.
Exit code 4 if it does not exist.`,
		Example: "  s247cli oncall get 113770000041197744",
		IDName:  "schedule_id", Path: "/on_call_schedules/%s",
		Scope: scopeAdmin, Endpoints: []string{"GET /on_call_schedules/{id}"},
		Shape: `{"data":{"id","name","timezone","shift_count","user_group_ids",` + onCallDetail + `}}; --full: the API record`,
		Cols:  []string{"id", "name", "timezone", "shift_count", "shifts", "rotation", "excluded_days"},
		Conv:  site24x7.OnCallDetailFrom,
	}.build(a)
}

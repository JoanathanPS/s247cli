package cli

import (
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const maintenanceShape = `{"id","name","type","status","schedule","timezone","starts_on","ends_on","perform_monitoring","monitor_ids","group_ids","tag_ids"}`

// maintenanceReadCmds are the read subcommands of "maintenance".
func maintenanceReadCmds(a *app) []*cobra.Command {
	return []*cobra.Command{newMaintenanceListCmd(a), newMaintenanceGetCmd(a)}
}

func newMaintenanceListCmd(a *app) *cobra.Command {
	var (
		name, status string
		monitor      string
	)
	return listCmd[site24x7.Maintenance]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List scheduled maintenance windows",
		Long: `List scheduled maintenance windows.

Output (JSON):
  {"data":[` + maintenanceShape + `],"meta":{"count":N,"truncated":false}}
"type" is daily, weekly_by_time, weekly_by_day, once, monthly_by_date,
monthly_by_day or yearly. "status" is in_progress, completed or scheduled (a
recurring window waiting for its next run). "perform_monitoring" false means no
data is collected during the window.

--status filters by status. --monitor <id> keeps windows that list that monitor
directly; windows that cover it through a group or tag are not matched.
--name matches part of the name, any case.`,
		Example: `  s247cli maintenance list
  s247cli maintenance list --status in_progress
  s247cli maintenance list --monitor 113770000039133011 -o table`,
		Noun: "windows", Path: "/maintenance",
		Scope: scopeOperations, Endpoints: []string{"GET /maintenance"},
		Shape:    `{"data":[` + maintenanceShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.MaintenanceColumns,
		FullCols: []string{"maintenance_id", "display_name", "maintenance_type", "maintenance_status"},
		Conv:     site24x7.MaintenanceFrom,
		Query: func() (url.Values, error) {
			if status != "" && !containsString(site24x7.MaintenanceStatusNames(), strings.ToLower(status)) {
				return nil, output.Usage("bad --status %q: want one of %s", status, strings.Join(site24x7.MaintenanceStatusNames(), ", "))
			}
			if monitor != "" {
				return nil, checkID("monitor", monitor)
			}
			return nil, nil
		},
		Keep: func(m site24x7.Maintenance) bool {
			return (name == "" || containsFold(m.Name, name)) &&
				(status == "" || strings.EqualFold(m.Status, status)) &&
				(monitor == "" || containsString(m.MonitorIDs, monitor))
		},
		Flags: func(cmd *cobra.Command) {
			f := cmd.Flags()
			f.StringVar(&name, "name", "", "only windows whose name contains this text (any case)")
			f.StringVar(&status, "status", "", "only windows with this status: "+strings.Join(site24x7.MaintenanceStatusNames(), ", "))
			f.StringVar(&monitor, "monitor", "", "only windows that list this monitor ID directly (not via a group or tag)")
		},
	}.build(a)
}

func newMaintenanceGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.Maintenance]{
		Use:   "get <maintenance_id>",
		Short: "Show one maintenance window",
		Long: `Show one maintenance window by numeric ID (from "s247cli maintenance list").

Output: ` + maintenanceShape + `. --full returns the API's record unchanged.
Exit code 4 if it does not exist.`,
		Example: "  s247cli maintenance get 113770000041409009",
		IDName:  "maintenance_id", Path: "/maintenance/%s",
		Scope: scopeOperations, Endpoints: []string{"GET /maintenance/{id}"},
		Shape: `{"data":` + maintenanceShape + `}; --full: the API record`,
		Cols:  site24x7.MaintenanceColumns,
		Conv:  site24x7.MaintenanceFrom,
	}.build(a)
}

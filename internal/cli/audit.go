package cli

import (
	"net/url"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
	"github.com/JoanathanPS/s247cli/internal/timeutil"
)

const auditShape = `{"time","resource_type","resource_id","resource","action","changed_keys"}`

func newAuditCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "audit",
		Aliases: []string{"audit-logs"},
		Short:   "Who changed what in Site24x7 (audit log)",
		Long: `The audit log records changes made in the Site24x7 account.

API: GET /audit_logs (scope Site24x7.Operations.Read).`,
		Example: `  s247cli audit list
  s247cli audit list --from 7d --resource-type monitors`,
	}
	cmd.AddCommand(newAuditListCmd(a))
	return cmd
}

func newAuditListCmd(a *app) *cobra.Command {
	var from, to, rtype, resource string
	return listCmd[site24x7.AuditEntry]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List audit log entries in a time window",
		Long: `List audit log entries between --from and --to.

Output (JSON):
  {"data":[` + auditShape + `],"meta":{"count":N,"truncated":false}}
"action" is the log's remark (Created, Updated, Deleted, Login...). "changed_keys"
names the settings that differ from the previous values; the values and the
user who made the change are left out (they can hold names). --full returns
the API's records unchanged.

--from is RFC3339, YYYY-MM-DD or relative like 2h or 3d (default 24h);
--to defaults to now. --resource-type matches part of the type, any case.
--resource keeps one resource ID.`,
		Example: `  s247cli audit list
  s247cli audit list --from 7d --resource-type monitors -o table
  s247cli audit list --resource 19013000000006003`,
		Noun: "entries", Path: "/audit_logs",
		Scope: scopeOperations, Endpoints: []string{"GET /audit_logs"},
		Shape:    `{"data":[` + auditShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.AuditColumns,
		FullCols: []string{"time", "resource_type", "resource_name", "remarks", "modified_by"},
		Conv:     site24x7.AuditFrom,
		Query: func() (url.Values, error) {
			now := a.deps.Now()
			if from == "" {
				from = "24h"
			}
			start, err := timeutil.ParseTime(from, now)
			if err != nil {
				return nil, output.Usage("bad --from: %s", err.Error())
			}
			end := now
			if to != "" {
				if end, err = timeutil.ParseTime(to, now); err != nil {
					return nil, output.Usage("bad --to: %s", err.Error())
				}
			}
			if !end.After(start) {
				return nil, output.Usage("--to must be after --from")
			}
			if resource != "" {
				if err := checkID("resource", resource); err != nil {
					return nil, err
				}
			}
			return url.Values{"time_greater_than": {timeutil.FormatDate(start)}, "time_less_than": {timeutil.FormatDate(end)}}, nil
		},
		Keep: func(e site24x7.AuditEntry) bool {
			return (rtype == "" || containsFold(e.ResourceType, rtype)) && (resource == "" || e.ResourceID == resource)
		},
		Flags: func(cmd *cobra.Command) {
			f := cmd.Flags()
			f.StringVar(&from, "from", "", "window start: RFC3339, YYYY-MM-DD or relative (2h, 3d) (default 24h)")
			f.StringVar(&to, "to", "", "window end (default now)")
			f.StringVar(&rtype, "resource-type", "", "only entries whose resource type contains this text (any case)")
			f.StringVar(&resource, "resource", "", "only entries for this resource ID")
		},
	}.build(a)
}

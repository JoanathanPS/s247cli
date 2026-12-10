package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
)

func newApplyCmd(a *app) *cobra.Command {
	var o writeOpts
	var only []string
	cmd := &cobra.Command{
		Use:   "apply <plan.json>",
		Short: "Apply a saved write plan (dry run unless --yes)",
		Long: `Apply a plan written by a write command's --plan-out. Each change is
planned again from live state; if any change's hash differs from the one in
the file, nothing is sent and the command exits 6 (plan_changed).

Dry run by default: prints the plan and exits 6 (needs_confirmation). --yes
applies it with the write login, change by change, reading each one back and
logging it to <config dir>/writes.log. It stops at the first failure.
At most 5 changes per run (--max-changes can only lower it); pick changes
with --only. A delete in the plan still needs its confirm_name.`,
		Example: `  s247cli maintenance create --name "DB patch" --monitor 123 --type daily --start-time 01:00 --end-time 01:30 --plan-out plan.json
  s247cli apply plan.json
  s247cli apply plan.json --only chg-1 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pf, err := loadPlan(args[0])
			if err != nil {
				return output.Errorf(output.ExitUsage, "bad_plan", "make the plan with a write command's --plan-out", "%s", err)
			}
			want := map[string]bool{}
			for _, r := range only {
				want[strings.TrimSpace(r)] = true
			}
			o.fromPlan = map[string]string{}
			var specs []writeSpec
			for _, c := range pf.Changes {
				if len(want) > 0 && !want[c.Ref] {
					continue
				}
				delete(want, c.Ref)
				specs = append(specs, c.Spec)
				o.refs = append(o.refs, c.Ref)
				o.fromPlan[c.Ref] = c.Hash
			}
			for r := range want {
				return output.Usage("--only: no change %q in the plan", r)
			}
			return runWrite(cmd, a, specs, o)
		},
	}
	f := cmd.Flags()
	f.BoolVar(&o.yes, "yes", false, "apply the plan (default: dry run, print it and exit 6)")
	f.StringVar(&o.expect, "expect", "", "plan_hash of the selected changes from the dry run; refuse if it differs")
	f.StringSliceVar(&only, "only", nil, "apply only these change refs, e.g. chg-1,chg-3")
	f.BoolVar(&o.full, "full", false, "print before, after, payload and the whole diff")
	f.IntVar(&o.maxChanges, "max-changes", maxChangesLimit, "refuse plans with more changes than this (at most 5)")
	cmd = apiDoc(cmd, "per change: Site24x7.Operations.Create|Update|Delete or Site24x7.Admin.Update", "2.0|2.1",
		`{"data":{"dry_run","plan_hash","changes":[{"ref","command","action","endpoint","after" (create),"diff" (update, delete),"hash","applied","verified","result_id"}],"apply"}}; dry run exits 6`,
		"POST /maintenance", "PUT /maintenance/{maintenance_id}", "DELETE /maintenance/{maintenance_id}",
		"POST /it_automation", "PUT /it_automation/{action_id}", "PUT /monitors/{monitor_id}")
	cmd.Annotations[annWrite] = "per change"
	return note(cmd, "WRITE: runs the write commands' changes from a plan file; same dry run, --yes, read-back and log.")
}

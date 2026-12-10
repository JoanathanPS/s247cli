package cli

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
	"github.com/JoanathanPS/s247cli/internal/timeutil"
)

const (
	slaRowShape = `{"sla_id","sla","monitor_id","monitor","type","expected_pct","achieved_pct","result","downtime","targets":[{"name","achieved_pct"}],"group_ids"}`
	slaSumShape = `{"info":{"report","period","period_name","resource_id","resource_name","resource_type","start_time","end_time","generated_time"},"summary":{"availability_pct","response_time_pct","best_response_time_ms"},"sla_details":[{"id","name","availability_pct","availability_sla","availability_expected_pct","availability_sla_achieved_pct","availability_result","response_time_ms","response_sla","response_targets":[{"name","achieved_pct"}]}]}`
)

func newReportsSLACmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sla",
		Short: "SLA reports: did each monitor meet its SLA",
		Long: `SLA reports show, per monitor and SLA, the share achieved against the target.
The SLAs themselves are set up in Site24x7; this command only reads results.

API: GET /reports/sla_reports/{availability,response,composite} and
/reports/sla_reports/executive_summary/{group_id} (scope Site24x7.Reports.Read).`,
		Example: `  s247cli reports sla availability --period 30d
  s247cli reports sla availability --failed
  s247cli reports sla summary 113770000041271035`,
	}
	cmd.AddCommand(newSLAKindCmd(a, "availability"), newSLAKindCmd(a, "response"), newSLAKindCmd(a, "composite"), newSLASummaryCmd(a))
	return cmd
}

func newSLAKindCmd(a *app, kind string) *cobra.Command {
	var (
		pf             periodFlags
		monitor, res   string
		failed         bool
		what, resultIs string
	)
	conv := site24x7.SLARowFrom
	switch kind {
	case "availability":
		what, resultIs = "availability SLA", "Success, or the name of the missed target"
	case "response":
		what, resultIs = "response time SLA", "the outcome with the largest share of time (Success, Trouble, Failed...)"
		conv = site24x7.SLAResponseRowFrom
	default:
		what, resultIs = "composite SLA (availability and response time together)", "Success, or the name of the missed target (Poor...)"
	}
	return listCmd[site24x7.SLARow]{
		Use:   kind,
		Short: "Results of the " + what + " per monitor",
		Long: fmt.Sprintf(`Results of the %s for each monitor it applies to.

Output (JSON):
  {"data":[%s],"meta":{"count":N,"truncated":false}}
"expected_pct" and "achieved_pct" are percentages; "result" is %s.
The response time report has no expected_pct: its "targets" give the share of
time in each outcome. --failed keeps rows whose result is not Success.

--monitor keeps one monitor ID; --result matches the result, any case.
%s`, what, slaRowShape, resultIs, fmt.Sprintf(periodHelp, "30d", strings.Join(timeutil.Names(), ", "))),
		Example: fmt.Sprintf(`  s247cli reports sla %[1]s
  s247cli reports sla %[1]s --from 7d --failed
  s247cli reports sla %[1]s --monitor 113770000000027001 -o table`, kind),
		Noun: "SLA rows", Path: "/reports/sla_reports/" + kind, Key: site24x7.SLAKey[kind],
		Scope: scopeReports, Endpoints: []string{"GET /reports/sla_reports/" + kind},
		Shape:    `{"data":[` + slaRowShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.SLAColumns,
		FullCols: []string{"sla_name", "monitor_name", "monitor_type", "expected", "achieved", "targetname"},
		Conv:     conv,
		Query: func() (url.Values, error) {
			if monitor != "" {
				if err := checkID("monitor", monitor); err != nil {
					return nil, err
				}
			}
			return pf.query(a, "30d")
		},
		Keep: func(r site24x7.SLARow) bool {
			return (monitor == "" || r.MonitorID == monitor) &&
				(res == "" || strings.EqualFold(r.Result, res)) &&
				(!failed || site24x7.SLAMissed(r))
		},
		Flags: func(cmd *cobra.Command) {
			pf.add(cmd, "30d")
			f := cmd.Flags()
			f.StringVar(&monitor, "monitor", "", "only this monitor ID")
			f.StringVar(&res, "result", "", "only rows with this result, e.g. Success")
			f.BoolVar(&failed, "failed", false, "only rows that did not reach Success")
		},
	}.build(a)
}

func newSLASummaryCmd(a *app) *cobra.Command {
	var pf periodFlags
	return getCmd[site24x7.SLASummary]{
		Use:   "summary <group_id>",
		Short: "Executive summary of the SLAs of one monitor group",
		Long: `Executive summary SLA report of one monitor group: the report window ("info"),
group-wide figures ("summary") and, per monitor, its availability and response
time ("sla_details").

Output (JSON):
  {"data":` + slaSumShape + `}
"response_time_ms" is the monitor's average response time. The SLA fields
(availability_sla, *_expected_pct, *_result, response_sla, response_targets and
the two summary percentages) appear only when SLAs are set up for the monitors;
without them you get just availability_pct and response_time_ms. Colours and
other display fields are left out. Exit code 4 if the group does not exist.

` + fmt.Sprintf(periodHelp, "30d", strings.Join(timeutil.Names(), ", ")),
		Example: `  s247cli reports sla summary 113770000041271035
  s247cli reports sla summary 113770000041271035 --from 7d -o table`,
		IDName: "group_id", Path: "/reports/sla_reports/executive_summary/%s",
		Scope: scopeReports, Endpoints: []string{"GET /reports/sla_reports/executive_summary/{group_id}"},
		Shape: `{"data":` + slaSumShape + `}; --full: the API record`,
		Cols:  site24x7.SLADetailColumns,
		Conv:  site24x7.SLASummaryFrom,
		Query: func() (url.Values, error) { return pf.query(a, "30d") },
		Flags: func(cmd *cobra.Command) { pf.add(cmd, "30d") },
		Table: func(s site24x7.SLASummary) any { return s.SLADetail },
	}.build(a)
}

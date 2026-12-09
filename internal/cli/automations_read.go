package cli

import (
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const (
	automationShape = `{"id","name","type","timeout_sec","monitor_ids"}`
	runShape        = `{"time","action_id","action","type","monitor","status","reason","response"}`
)

// automationsReadCmds are the read subcommands of "automations".
func automationsReadCmds(a *app) []*cobra.Command {
	return []*cobra.Command{newAutomationsListCmd(a), newAutomationsGetCmd(a), newAutomationsLogsCmd(a)}
}

func newAutomationsListCmd(a *app) *cobra.Command {
	var name, atype string
	return listCmd[site24x7.Automation]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List IT automations",
		Long: `List IT automations.

Output (JSON):
  {"data":[` + automationShape + `],"meta":{"count":N,"truncated":false}}
"type" is the action type: invoke_url, server_script, server_command,
windows_service, ec2_action and so on. The action URL, user name and password
are never printed; --full returns the API's records with every secret
redacted ("REDACTED").

--name matches part of the name, any case. --type matches the action type.`,
		Example: `  s247cli automations list
  s247cli automations list --type invoke_url -o table`,
		Noun: "automations", Path: "/it_automation",
		Scope: scopeOperations, Endpoints: []string{"GET /it_automation"},
		Shape:    `{"data":[` + automationShape + `],"meta":{"count","truncated"}}; --full: the API records, secrets redacted`,
		Cols:     site24x7.AutomationColumns,
		FullCols: []string{"action_id", "action_name", "action_type", "action_timeout"},
		Redact:   true,
		Conv:     site24x7.AutomationFrom,
		Keep: func(x site24x7.Automation) bool {
			return (name == "" || containsFold(x.Name, name)) && (atype == "" || strings.EqualFold(x.Type, atype))
		},
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only automations whose name contains this text (any case)")
			cmd.Flags().StringVar(&atype, "type", "", "only automations of this action type, e.g. invoke_url")
		},
	}.build(a)
}

func newAutomationsGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.Automation]{
		Use:   "get <action_id>",
		Short: "Show one IT automation",
		Long: `Show one IT automation by numeric ID (from "s247cli automations list").

Output: ` + automationShape + `. Credentials and the action URL are never printed;
--full returns the API's record with secrets redacted. Exit code 4 if it does not exist.`,
		Example: "  s247cli automations get 25000001020037",
		IDName:  "action_id", Path: "/it_automation/%s",
		Scope: scopeOperations, Endpoints: []string{"GET /it_automation/{id}"},
		Shape:  `{"data":` + automationShape + `}; --full: the API record, secrets redacted`,
		Cols:   site24x7.AutomationColumns,
		Redact: true,
		Conv:   site24x7.AutomationFrom,
	}.build(a)
}

func newAutomationsLogsCmd(a *app) *cobra.Command {
	var date, action string
	var failed bool
	return listCmd[site24x7.AutomationRun]{
		Use:   "logs",
		Short: "Show automation runs for one day",
		Long: `Show the runs of IT automations on one day, newest as the API returns them.

Output (JSON):
  {"data":[` + runShape + `],"meta":{"count":N,"truncated":false}}
"status" is success or failed. "reason" is why it ran (for example "Execute
on Down"); "response" is what the action returned, often the failure message.

--date is a day, YYYY-MM-DD (default: today). --action keeps one automation ID.
--failed keeps failed runs.`,
		Example: `  s247cli automations logs
  s247cli automations logs --date 2026-12-01 --failed
  s247cli automations logs --action 25000001020037 -o table`,
		Noun: "runs", Path: "/it_automation/log_report",
		Scope: scopeOperations, Endpoints: []string{"GET /it_automation/log_report"},
		Shape:    `{"data":[` + runShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.AutomationRunColumns,
		FullCols: []string{"executed_time", "action_name", "monitor_name", "action_status", "incident_reason"},
		Conv:     site24x7.AutomationRunFrom,
		Query: func() (url.Values, error) {
			d := date
			if d == "" {
				d = a.deps.Now().Format("2006-01-02")
			} else if _, err := time.Parse("2006-01-02", d); err != nil {
				return nil, output.Usage("bad --date %q: want YYYY-MM-DD", d)
			}
			if action != "" {
				if err := checkID("action", action); err != nil {
					return nil, err
				}
			}
			return url.Values{"date": {d}}, nil
		},
		Keep: func(r site24x7.AutomationRun) bool {
			return (action == "" || r.ActionID == action) && (!failed || r.Status == "failed")
		},
		Flags: func(cmd *cobra.Command) {
			f := cmd.Flags()
			f.StringVar(&date, "date", "", "day to show, YYYY-MM-DD (default today)")
			f.StringVar(&action, "action", "", "only runs of this automation ID")
			f.BoolVar(&failed, "failed", false, "only failed runs")
		},
	}.build(a)
}

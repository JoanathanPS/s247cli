package cli

import (
	"net/url"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const (
	apmAppShape  = `{"id","name","availability","response_ms","throughput","requests","errors","apdex","instance_count","host_count"}`
	apmInstShape = `{"id","name","app_id","app","type","agent_version","availability","response_ms","requests","errors","cpu_time"}`
)

func newAPMCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apm",
		Short: "APM Insight applications and instances",
		Long: `APM Insight monitors application servers (Java, .NET, Node.js and others) through
an agent. These commands read its applications and instances.

API: GET /apminsight/app/{time_window}, /apminsight/app/{id}/{time_window},
/apminsight/ins/{time_window} (scope Site24x7.Reports.Read).`,
		Example: `  s247cli apm apps
  s247cli apm app 101071000000034001 --window D
  s247cli apm instances --date 2026-12-01`,
	}
	cmd.AddCommand(newAPMAppsCmd(a), newAPMAppCmd(a), newAPMInstancesCmd(a))
	return cmd
}

func newAPMAppsCmd(a *app) *cobra.Command {
	var w windowFlags
	var name string
	return listCmd[site24x7.APMApp]{
		Use:     "apps",
		Aliases: []string{"list"},
		Short:   "List APM Insight applications with their performance",
		Long: `List APM Insight applications with their performance in the time window.

Output (JSON):
  {"data":[` + apmAppShape + `],"meta":{"count":N,"truncated":false}}
"response_ms" is the average response time, "throughput" is requests per minute
as the API reports it, "apdex" is 0 to 1. The link to a RUM application (with
its key) and the report URLs are left out; --full keeps the record with every
secret redacted.

--name matches part of the application name, any case.

` + windowHelp,
		Example: `  s247cli apm apps
  s247cli apm apps --window D -o table
  s247cli apm apps --date 2026-12-01`,
		Noun: "applications", Path: "/apminsight/app/",
		Suffix: w.suffix(false),
		Scope:  scopeReports, Endpoints: []string{"GET /apminsight/app/{time_window}"},
		Shape:    `{"data":[` + apmAppShape + `],"meta":{"count","truncated"}}; --full: the API records, keys redacted`,
		Cols:     site24x7.APMAppColumns,
		FullCols: []string{"application_info", "response_time_data", "apdex_data"},
		Redact:   true,
		Conv:     site24x7.APMAppFrom,
		Keep:     func(x site24x7.APMApp) bool { return name == "" || containsFold(x.Name, name) },
		Flags: func(cmd *cobra.Command) {
			w.add(cmd)
			cmd.Flags().StringVar(&name, "name", "", "only applications whose name contains this text (any case)")
		},
	}.build(a)
}

func newAPMAppCmd(a *app) *cobra.Command {
	var w windowFlags
	return getCmd[site24x7.APMApp]{
		Use:   "app <application_id>",
		Short: "Show one APM Insight application",
		Long: `Show one APM Insight application by numeric ID (from "s247cli apm apps").

Output: ` + apmAppShape[:len(apmAppShape)-1] + `,"instance_ids"}. --full returns the API's record
with keys redacted. Exit code 4 if it does not exist.

` + windowHelp,
		Example: "  s247cli apm app 101071000000034001 --window D",
		IDName:  "application_id", Path: "/apminsight/app/%s/",
		Suffix: w.suffix(false),
		Scope:  scopeReports, Endpoints: []string{"GET /apminsight/app/{id}/{time_window}"},
		Shape:  `{"data":` + apmAppShape[:len(apmAppShape)-1] + `,"instance_ids"}}; --full: the API record, keys redacted`,
		Cols:   append(append([]string{}, site24x7.APMAppColumns...), "instance_ids"),
		Redact: true,
		Conv:   site24x7.APMAppDetailFrom,
		Flags:  w.add,
	}.build(a)
}

func newAPMInstancesCmd(a *app) *cobra.Command {
	var w windowFlags
	var app, name string
	return listCmd[site24x7.APMInstance]{
		Use:     "instances",
		Aliases: []string{"ins"},
		Short:   "List APM Insight instances with their performance",
		Long: `List APM Insight instances (one agent each) with their performance in the time window.

Output (JSON):
  {"data":[` + apmInstShape + `],"meta":{"count":N,"truncated":false}}
"name" is host:port. "type" is the agent type (java, dotnet, ...).

--app keeps one application ID; --name matches part of the instance name.

` + windowHelp,
		Example: `  s247cli apm instances
  s247cli apm instances --app 101071000000034001 --window H6 -o table`,
		Noun: "instances", Path: "/apminsight/ins/",
		Suffix: w.suffix(false),
		Scope:  scopeReports, Endpoints: []string{"GET /apminsight/ins/{time_window}"},
		Shape:    `{"data":[` + apmInstShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.APMInstanceColumns,
		FullCols: []string{"instance_info", "response_time_data", "apdex_data"},
		Redact:   true,
		Conv:     site24x7.APMInstanceFrom,
		Keep: func(x site24x7.APMInstance) bool {
			return (app == "" || x.AppID == app) && (name == "" || containsFold(x.Name, name))
		},
		Query: func() (url.Values, error) {
			if app != "" {
				return nil, checkID("app", app)
			}
			return nil, nil
		},
		Flags: func(cmd *cobra.Command) {
			w.add(cmd)
			cmd.Flags().StringVar(&app, "app", "", "only instances of this application ID")
			cmd.Flags().StringVar(&name, "name", "", "only instances whose name contains this text (any case)")
		},
	}.build(a)
}

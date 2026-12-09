package cli

import (
	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const rumShape = `{"id","name","type","apdex_threshold_ms","users","sessions","errors","response_ms","satisfied","tolerated","frustrated"}`

func newRUMCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rum",
		Short: "Real User Monitoring applications",
		Long: `Real User Monitoring (RUM) measures what real visitors experience in a web or
mobile application, through a script or SDK. These commands read its applications.

API: GET /rum/web/view/userapps/{time_window}, /rum/web/view/{id}/{time_window}
(scope Site24x7.Reports.Read).`,
		Example: `  s247cli rum apps
  s247cli rum app 1000000005003 --window D`,
	}
	cmd.AddCommand(newRUMAppsCmd(a), newRUMAppCmd(a))
	return cmd
}

func newRUMAppsCmd(a *app) *cobra.Command {
	var w windowFlags
	var name, typ string
	return listCmd[site24x7.RUMApp]{
		Use:     "apps",
		Aliases: []string{"list"},
		Short:   "List RUM applications with their user experience",
		Long: `List RUM applications with their user experience in the time window.

Output (JSON):
  {"data":[` + rumShape + `],"meta":{"count":N,"truncated":false}}
"users" are unique users, "satisfied", "tolerated" and "frustrated" are user
counts by Apdex class. "response_ms" is the application's total response
time; the API does not document its unit or whether it is an average. The
application key, license key and rum_config are never printed; --full keeps
the record with them redacted.

--name matches part of the name, any case; --type is web, android, ios and so on.

` + windowHelp,
		Example: `  s247cli rum apps
  s247cli rum apps --type web --window D -o table`,
		Noun: "applications", Path: "/rum/web/view/userapps/", Key: "app_list",
		Suffix: w.suffix(false),
		Scope:  scopeReports, Endpoints: []string{"GET /rum/web/view/userapps/{time_window}"},
		Shape:    `{"data":[` + rumShape + `],"meta":{"count","truncated"}}; --full: the API records, keys redacted`,
		Cols:     site24x7.RUMAppColumns,
		FullCols: []string{"app_info", "app_data", "uniq_users", "sessions_count"},
		Redact:   true,
		Conv:     site24x7.RUMAppFrom,
		Keep: func(x site24x7.RUMApp) bool {
			return (name == "" || containsFold(x.Name, name)) && (typ == "" || containsFold(x.Type, typ))
		},
		Flags: func(cmd *cobra.Command) {
			w.add(cmd)
			cmd.Flags().StringVar(&name, "name", "", "only applications whose name contains this text (any case)")
			cmd.Flags().StringVar(&typ, "type", "", "only applications of this type, e.g. web")
		},
	}.build(a)
}

func newRUMAppCmd(a *app) *cobra.Command {
	var w windowFlags
	return getCmd[site24x7.RUMApp]{
		Use:   "app <application_id>",
		Short: "Show one RUM application",
		Long: `Show one RUM application by numeric ID (from "s247cli rum apps").

Output: ` + rumShape[:len(rumShape)-1] + `,"page_views","min_response_ms","max_response_ms"}.
The keys are never printed; --full returns the API's record with them
redacted. Exit code 4 if it does not exist.

` + windowHelp,
		Example: "  s247cli rum app 1000000005003 --window D",
		IDName:  "application_id", Path: "/rum/web/view/%s/",
		Suffix: w.suffix(false),
		Scope:  scopeReports, Endpoints: []string{"GET /rum/web/view/{id}/{time_window}"},
		Shape:  `{"data":` + rumShape[:len(rumShape)-1] + `,"page_views","min_response_ms","max_response_ms"}}; --full: the API record, keys redacted`,
		Cols:   append(append([]string{}, site24x7.RUMAppColumns...), "page_views"),
		Redact: true,
		Conv:   site24x7.RUMAppDetailFrom,
		Flags:  w.add,
	}.build(a)
}

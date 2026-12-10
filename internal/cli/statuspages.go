package cli

import (
	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const (
	statusPageShape    = `{"id","name","description","selection","monitor_group_ids","monitor_ids","custom_domain","report_period"}`
	announcementShape  = `{"id","title","description","time","expiry_time","show_on_top"}`
	statusPageLeftOut  = "Share links (permalink, embed_code) and the domain verification key are left out; --full keeps the links and redacts the key."
	statusPagesAPINote = "GET /announcement/{status_viewid} needs Site24x7.Operations.Read; the other endpoints need Site24x7.Reports.Read. The public form GET /announcement?id= is not supported."
)

func newStatusPagesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "status-pages",
		Aliases: []string{"statuspages", "sp"},
		Short:   "Public status pages and their announcements",
		Long: `Status pages show service status to your customers. Not the same as Operations
Dashboards ("s247cli dashboards") or the live status ("s247cli status").

API: GET /status_dashboards, /status_dashboards/{id} (scope Site24x7.Reports.Read);
GET /announcement/{status_viewid} (scope Site24x7.Operations.Read).`,
		Example: `  s247cli status-pages list
  s247cli sp get 113770000041403071
  s247cli sp announcements 113770000041403071`,
	}
	cmd.AddCommand(newStatusPagesListCmd(a), newStatusPagesGetCmd(a), newAnnouncementsCmd(a))
	return cmd
}

func newStatusPagesListCmd(a *app) *cobra.Command {
	var name string
	return listCmd[site24x7.StatusPage]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List status pages",
		Long: `List status pages.

Output (JSON):
  {"data":[` + statusPageShape + `],"meta":{"count":N,"truncated":false}}
"selection" is all_monitors, monitor_groups or monitors: it says which of
monitor_group_ids / monitor_ids applies. ` + statusPageLeftOut + `

--name matches part of the name, any case.`,
		Example: `  s247cli status-pages list
  s247cli status-pages list --name api -o table`,
		Noun: "status pages", Path: "/status_dashboards",
		Scope: scopeReports, Endpoints: []string{"GET /status_dashboards"},
		Shape:    `{"data":[` + statusPageShape + `],"meta":{"count","truncated"}}; --full: the API records, verification key redacted`,
		Cols:     site24x7.StatusPageColumns,
		FullCols: []string{"status_viewid", "display_name", "selection_type", "custom_domain"},
		Redact:   true,
		Conv:     site24x7.StatusPageFrom,
		Keep:     func(p site24x7.StatusPage) bool { return name == "" || containsFold(p.Name, name) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only pages whose name contains this text (any case)")
		},
	}.build(a)
}

func newStatusPagesGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.StatusPage]{
		Use:   "get <status_page_id>",
		Short: "Show one status page",
		Long: `Show one status page by numeric ID (the status_viewid from "s247cli status-pages list").

Output: ` + statusPageShape + `. ` + statusPageLeftOut + `
Exit code 4 if it does not exist.`,
		Example: "  s247cli status-pages get 113770000041403071",
		IDName:  "status_page_id", Path: "/status_dashboards/%s",
		Scope: scopeReports, Endpoints: []string{"GET /status_dashboards/{id}"},
		Shape:  `{"data":` + statusPageShape + `}; --full: the API record, verification key redacted`,
		Cols:   site24x7.StatusPageColumns,
		Redact: true,
		Conv:   site24x7.StatusPageFrom,
	}.build(a)
}

func newAnnouncementsCmd(a *app) *cobra.Command {
	var title string
	return listCmd[site24x7.Announcement]{
		Use:   "announcements <status_page_id>",
		Short: "List a status page's announcements",
		Long: `List the announcements of one status page.

Output (JSON):
  {"data":[` + announcementShape + `],"meta":{"count":N,"truncated":false}}
"title" is the announcement heading; "time" is when it starts; "expiry_time" is
the API's value (its unit is not documented).

Exit code 4 if the status page does not exist. The announcement endpoint answers
an unknown ID with an empty list, so when the list is empty one more call
(GET /status_dashboards/{id}) tells an unknown ID from a page with no announcements.

--title matches part of the title, any case.`,
		Example: `  s247cli status-pages announcements 113770000041403071`,
		Noun:    "announcements", Path: "/announcement/%s", Key: "announcements", IDName: "status_page_id",
		Scope: scopeOperations, Endpoints: []string{"GET /announcement/{status_viewid}", "GET /status_dashboards/{id} (only when the list is empty, to tell an unknown ID from no announcements; needs Site24x7.Reports.Read)"},
		Exists:   existsVia(a, "/status_dashboards/%s", "2.0"),
		Shape:    `{"data":[` + announcementShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Note:     statusPagesAPINote,
		Cols:     site24x7.AnnouncementColumns,
		FullCols: []string{"id", "heading", "time", "show_on_top"},
		Conv:     site24x7.AnnouncementFrom,
		Keep:     func(x site24x7.Announcement) bool { return title == "" || containsFold(x.Title, title) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&title, "title", "", "only announcements whose title contains this text (any case)")
		},
	}.build(a)
}

package cli

import (
	"net/url"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const (
	scopeMSP      = "Site24x7.Msp.Read"
	mspNote       = "Needs the scope Site24x7.Msp.Read, which the default login does not request: log in again with --scopes (see \"auth login --help\") and include it. An account that is not an MSP gets an authorization error (exit 3). Calls made on behalf of one customer (the customerZaaid header) are not supported."
	mspCustShape  = `{"name","zaaid"}`
	mspMonShape   = `{"customer","zaaid","monitor_id","monitor","type","status","last_polled","reason"}`
	mspCountShape = `{"customer","zaaid","total","up","down","trouble","critical","maintenance","suspended","discovery","configuration_error"}`
	mspStatusHelp = `--status keeps monitors in these statuses, comma separated (down, trouble, critical, ...); --customer matches part of the customer name, any case.`
	mspCountsPage = 100
)

func newMSPCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "msp",
		Short: "Managed service provider (MSP) view across customer accounts",
		Long: `For Site24x7 MSP accounts: the customer accounts and the status of their monitors.

API: GET /short/msp/customers, /msp/monitors/status, /msp/customers/monitors/status,
/msp/customers/monitors/status/count (scope Site24x7.Msp.Read).

` + mspNote,
		Example: `  s247cli msp customers
  s247cli msp monitors --status down,trouble
  s247cli msp counts -o table`,
	}
	cmd.AddCommand(newMSPCustomersCmd(a), newMSPMonitorsCmd(a), newMSPStatusCmd(a), newMSPCountsCmd(a))
	return cmd
}

// parseMSPStatuses turns --status into a status ID set.
func parseMSPStatuses(s string) (map[int]bool, error) {
	if s == "" {
		return nil, nil
	}
	ids, err := site24x7.ParseStatusList(s)
	if err != nil {
		return nil, output.Usage("%s", err.Error())
	}
	set := map[int]bool{}
	for _, id := range ids {
		set[id] = true
	}
	return set, nil
}

func newMSPCustomersCmd(a *app) *cobra.Command {
	var name string
	cmd := listCmd[site24x7.MSPCustomer]{
		Use:     "customers",
		Aliases: []string{"list"},
		Short:   "List the customer accounts of an MSP",
		Long: `List the customer accounts of an MSP account.

Output (JSON):
  {"data":[` + mspCustShape + `],"meta":{"count":N,"truncated":false}}
"zaaid" is the customer's account ID.

--name matches part of the customer name, any case.

` + mspNote,
		Example: `  s247cli msp customers
  s247cli msp customers --name zylker -o table`,
		Noun: "customers", Path: "/short/msp/customers",
		Scope: scopeMSP, Endpoints: []string{"GET /short/msp/customers"},
		Shape: `{"data":[` + mspCustShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:  site24x7.MSPCustomerColumns,
		Conv:  site24x7.MSPCustomerFrom,
		Keep:  func(c site24x7.MSPCustomer) bool { return name == "" || containsFold(c.Name, name) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only customers whose name contains this text (any case)")
		},
		Note: mspNote + " The docs list no scope for this endpoint; Site24x7.Msp.Read is assumed.",
	}.build(a)
	return cmd
}

func newMSPMonitorsCmd(a *app) *cobra.Command {
	var statuses, customer string
	var set map[int]bool
	return listCmd[site24x7.MSPMonitor]{
		Use:   "monitors",
		Short: "Status of the monitors of all customer accounts",
		Long: `Status of the monitors across all customer accounts (global monitor status).

Output (JSON):
  {"data":[` + mspMonShape + `],"meta":{"count":N,"truncated":false}}
"status" is up, down, trouble, critical and so on; "reason" says why a monitor
is down or in trouble. Use --status down,trouble to see only what needs attention.

` + mspStatusHelp + `

` + mspNote,
		Example: `  s247cli msp monitors --status down,trouble
  s247cli msp monitors --customer zylker -o table`,
		Noun: "monitors", Path: "/msp/monitors/status",
		Scope: scopeMSP, Endpoints: []string{"GET /msp/monitors/status"},
		Shape:    `{"data":[` + mspMonShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.MSPMonitorColumns,
		FullCols: []string{"customer_name", "monitor_name", "monitor_type", "status_name", "last_polled_time", "reason"},
		Conv:     site24x7.MSPMonitorFrom,
		Query: func() (url.Values, error) {
			var err error
			set, err = parseMSPStatuses(statuses)
			return nil, err
		},
		Keep: func(m site24x7.MSPMonitor) bool {
			return (set == nil || set[m.StatusID]) && (customer == "" || containsFold(m.Customer, customer))
		},
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&statuses, "status", "", "only these statuses, comma separated (down, trouble, ...)")
			cmd.Flags().StringVar(&customer, "customer", "", "only customers whose name contains this text (any case)")
		},
		Note: mspNote,
	}.build(a)
}

// newMSPStatusCmd builds "msp status": per-customer monitor status. The API
// returns each customer with a monitors array; one row is printed per monitor.
func newMSPStatusCmd(a *app) *cobra.Command {
	var (
		statuses, customer string
		limit              int
		full               bool
	)
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Monitor status per customer account",
		Long: `Monitor status per customer account, one row per monitor.

Output (JSON):
  {"data":[` + mspMonShape + `],"meta":{"count":N,"truncated":false}}
Same rows as "msp monitors", but taken from the customer-wise report, which
also carries each customer's zaaid. With --full the records stay as the API
sends them: one per customer with its "monitors".

--customer is the customer's zaaid (exact) or part of its name, any case.
--status keeps monitors in these statuses, comma separated.

` + mspNote,
		Example: `  s247cli msp status --status down
  s247cli msp status --customer 54289191 -o table`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			set, err := parseMSPStatuses(statuses)
			if err != nil {
				return err
			}
			raw, err := a.getV(cmd.Context(), "/msp/customers/monitors/status", nil, "2.0")
			if err != nil {
				return err
			}
			recs, err := decodeRecords(raw, "")
			if err != nil {
				return err
			}
			var rows []site24x7.MSPMonitor
			var fulls []map[string]any
			for _, rec := range recs {
				keep := false
				for _, m := range site24x7.MSPCustomerMonitors(rec) {
					if (set != nil && !set[m.StatusID]) ||
						(customer != "" && m.ZAAID != customer && !containsFold(m.Customer, customer)) {
						continue
					}
					rows = append(rows, m)
					keep = true
				}
				if keep {
					fulls = append(fulls, rec)
				}
			}
			cols := site24x7.MSPMonitorColumns
			return writeList(a.renderer(cmd), rows, fulls, full, limit, cols...)
		},
	}
	listFlags(cmd, &limit, &full, "monitors")
	cmd.Flags().StringVar(&statuses, "status", "", "only these statuses, comma separated (down, trouble, ...)")
	cmd.Flags().StringVar(&customer, "customer", "", "only this customer: its zaaid, or part of its name (any case)")
	note(cmd, mspNote)
	return apiDoc(cmd, scopeMSP, "2.0", `{"data":[`+mspMonShape+`],"meta":{"count","truncated"}}; --full: the API records (a customer with its monitors)`, "GET /msp/customers/monitors/status")
}

func newMSPCountsCmd(a *app) *cobra.Command {
	var search, group string
	var from int
	return listCmd[site24x7.MSPCount]{
		Use:   "counts",
		Short: "Number of monitors per status for each customer account",
		Long: `Number of monitors in each status for each customer account.

Output (JSON):
  {"data":[` + mspCountShape + `],"meta":{"count":N,"truncated":false}}
This report is paged by the API: one call returns up to ` + strconv.Itoa(mspCountsPage) + ` customers starting at
--from (default 0). Use --from ` + strconv.Itoa(mspCountsPage) + ` for the next page.

--search keeps customers whose name starts with the text (sent to the API);
--group keeps one customer group by ID (sent to the API).

` + mspNote,
		Example: `  s247cli msp counts
  s247cli msp counts --search Zy -o table
  s247cli msp counts --from 100`,
		Noun: "customers", Path: "/msp/customers/monitors/status/count", Version: apiV21, Key: "customers",
		Scope: scopeMSP, Endpoints: []string{"GET /msp/customers/monitors/status/count"},
		Shape:    `{"data":[` + mspCountShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.MSPCountColumns,
		FullCols: []string{"customer_name", "zaaid", "total", "up", "down"},
		Conv:     site24x7.MSPCountFrom,
		Query: func() (url.Values, error) {
			if from < 0 {
				return nil, output.Usage("--from must be 0 or more")
			}
			q := url.Values{"from": {strconv.Itoa(from)}, "limit": {strconv.Itoa(mspCountsPage)}}
			if search != "" {
				q.Set("search", search)
			}
			if group != "" {
				if err := checkID("group", group); err != nil {
					return nil, err
				}
				q.Set("group_id", group)
			}
			return q, nil
		},
		Flags: func(cmd *cobra.Command) {
			f := cmd.Flags()
			f.IntVar(&from, "from", 0, "first customer to return (the API pages by "+strconv.Itoa(mspCountsPage)+")")
			f.StringVar(&search, "search", "", "only customers whose name starts with this text")
			f.StringVar(&group, "group", "", "only this customer group ID")
		},
		Note: mspNote + " This endpoint uses API version 2.1.",
	}.build(a)
}

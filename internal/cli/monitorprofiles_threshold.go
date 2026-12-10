package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const (
	thresholdShape = `{"id","name","type","profile_type","attribute_count"}`
	thresholdRule  = `"thresholds":[{"attribute","scope","severity","operator","value","strategy","polls","text_attribute"}]`
)

func newThresholdProfilesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "threshold",
		Aliases: []string{"thresholds"},
		Short:   "Threshold profiles: when a monitor goes trouble or down",
		Long: `Threshold profiles hold the limits that turn a poll result into trouble, critical or
down. Time-based threshold profiles use the same endpoint.

API: GET /threshold_profiles, /threshold_profiles/{id} (version 2.1, scope Site24x7.Admin.Read).`,
		Example: `  s247cli monitor-profiles threshold list
  s247cli monitor-profiles threshold get 113770000041195208`,
	}
	cmd.AddCommand(newThresholdListCmd(a), newThresholdGetCmd(a))
	return cmd
}

func newThresholdListCmd(a *app) *cobra.Command {
	var name, mtype string
	return listCmd[site24x7.ThresholdProfile]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List threshold profiles",
		Long: `List threshold profiles.

Output (JSON):
  {"data":[` + thresholdShape + `],"meta":{"count":N,"truncated":false}}
"type" is the monitor type the profile is for (URL, SERVER...). "profile_type"
is static, zia_based or time_based. "attribute_count" is how many attributes
have limits; "monitor-profiles threshold get" lists the limits.

--name matches part of the name, any case. --type matches the monitor type.`,
		Example: `  s247cli monitor-profiles threshold list
  s247cli monitor-profiles threshold list --type url -o table`,
		Noun: "profiles", Path: "/threshold_profiles", Version: apiV21,
		Scope: scopeAdmin, Endpoints: []string{"GET /threshold_profiles"},
		Shape:    `{"data":[` + thresholdShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.ThresholdProfileColumns,
		FullCols: []string{"profile_id", "profile_name", "type", "profile_type"},
		Conv:     site24x7.ThresholdProfileFrom,
		Keep: func(p site24x7.ThresholdProfile) bool {
			return (name == "" || containsFold(p.Name, name)) && (mtype == "" || strings.EqualFold(p.Type, mtype))
		},
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only profiles whose name contains this text (any case)")
			cmd.Flags().StringVar(&mtype, "type", "", "only profiles for this monitor type, e.g. URL")
		},
	}.build(a)
}

func newThresholdGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.ThresholdProfile]{
		Use:   "get <profile_id>",
		Short: "Show one threshold profile and its limits",
		Long: `Show one threshold profile by numeric ID.

Output: {"data":{` + strings.Trim(thresholdShape, "{}") + `,` + thresholdRule + `}}.
Each threshold is: when the attribute's value is "operator" "value" for "polls" polls
(by "strategy"), the monitor goes "severity" (down, trouble or critical).
"scope" is primary or secondary for response time limits, empty otherwise.
"operator" is empty for state limits (for example notify when the site is down:
value true); "text_attribute" is true for text limits, whose operator is equals,
contains and so on. A setting such as {"notify": "true"} is not a limit and is left out.
--full returns the API's record unchanged. Exit code 4 if it does not exist.`,
		Example: "  s247cli monitor-profiles threshold get 113770000041195208",
		IDName:  "profile_id", Path: "/threshold_profiles/%s", Version: apiV21,
		Scope: scopeAdmin, Endpoints: []string{"GET /threshold_profiles/{id}"},
		Shape: `{"data":{"id","name","type","profile_type","attribute_count",` + thresholdRule + `}}; --full: the API record`,
		Cols:  []string{"id", "name", "type", "profile_type", "attribute_count", "thresholds"},
		Conv:  site24x7.ThresholdProfileDetailFrom,
	}.build(a)
}

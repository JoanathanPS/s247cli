package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const locationShape = `{"id","name","primary_location","secondary_locations","restrict_alt_loc","secondary_check_frequency"}`

func newLocationProfilesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "location",
		Aliases: []string{"locations"},
		Short:   "Location profiles: where polls run from",
		Long: `Location profiles say which locations poll a monitor: one primary and optional
secondary locations. Location IDs are shown as names (from GET /location_template);
IDs show if that call fails.

API: GET /location_profiles, /location_profiles/{id}, GET /location_template
(scope Site24x7.Admin.Read).`,
		Example: `  s247cli monitor-profiles location list
  s247cli monitor-profiles location get 726000000002465`,
	}
	cmd.AddCommand(newLocationListCmd(a), newLocationGetCmd(a))
	return cmd
}

func newLocationListCmd(a *app) *cobra.Command {
	var (
		name  string
		names map[string]string
	)
	return listCmd[site24x7.LocationProfile]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List location profiles",
		Long: `List location profiles.

Output (JSON):
  {"data":[` + locationShape + `],"meta":{"count":N,"truncated":false}}
Locations are names when the lookup works, IDs otherwise.
"secondary_check_frequency" is the API's value; its unit is not documented.

--name matches part of the profile name, any case.`,
		Example: `  s247cli monitor-profiles location list
  s247cli monitor-profiles location list --name europe -o table`,
		Noun: "profiles", Path: "/location_profiles",
		Scope: scopeAdmin, Endpoints: []string{"GET /location_profiles", "GET /location_template"},
		Shape:    `{"data":[` + locationShape + `],"meta":{"count","truncated"}}; --full: the API records (location IDs)`,
		Note:     "location names come from GET /location_template (Site24x7.Admin.Read); IDs are shown if that call fails",
		Cols:     site24x7.LocationProfileColumns,
		FullCols: []string{"profile_id", "profile_name", "primary_location", "secondary_locations"},
		Prepare:  func(ctx context.Context) { names = a.locationNames(ctx) },
		Conv:     func(rec map[string]any) site24x7.LocationProfile { return site24x7.LocationProfileFrom(rec, names) },
		Keep:     func(p site24x7.LocationProfile) bool { return name == "" || containsFold(p.Name, name) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only profiles whose name contains this text (any case)")
		},
	}.build(a)
}

func newLocationGetCmd(a *app) *cobra.Command {
	var names map[string]string
	return getCmd[site24x7.LocationProfile]{
		Use:   "get <profile_id>",
		Short: "Show one location profile",
		Long: `Show one location profile by numeric ID.

Output: ` + locationShape + `. --full returns the API's record unchanged (location IDs).
Exit code 4 if it does not exist.`,
		Example: "  s247cli monitor-profiles location get 726000000002465",
		IDName:  "profile_id", Path: "/location_profiles/%s",
		Scope: scopeAdmin, Endpoints: []string{"GET /location_profiles/{id}", "GET /location_template"},
		Shape:   `{"data":` + locationShape + `}; --full: the API record`,
		Note:    "location names come from GET /location_template (Site24x7.Admin.Read); IDs are shown if that call fails",
		Cols:    []string{"id", "name", "primary_location", "secondary_locations", "restrict_alt_loc", "secondary_check_frequency"},
		Prepare: func(ctx context.Context) { names = a.locationNames(ctx) },
		Conv:    func(rec map[string]any) site24x7.LocationProfile { return site24x7.LocationProfileFrom(rec, names) },
	}.build(a)
}

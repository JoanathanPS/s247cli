package cli

import (
	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const notificationShape = `{"id","name","rca_needed","suppress_automation","notify_after_actions","template_id","alert_mediums"}`

func newNotificationProfilesCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "notification",
		Aliases: []string{"notifications"},
		Short:   "Notification profiles: how and when alerts are sent",
		Long: `Notification profiles decide how alerts go out: which mediums, delays, repeats and
escalations.

API: GET /notification_profiles, /notification_profiles/{id} (scope Site24x7.Admin.Read).`,
		Example: `  s247cli monitor-profiles notification list
  s247cli monitor-profiles notification get 113770000041409003`,
	}
	cmd.AddCommand(newNotificationListCmd(a), newNotificationGetCmd(a))
	return cmd
}

func newNotificationListCmd(a *app) *cobra.Command {
	var name string
	return listCmd[site24x7.NotificationProfile]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List notification profiles",
		Long: `List notification profiles.

Output (JSON):
  {"data":[` + notificationShape + `],"meta":{"count":N,"truncated":false}}
"alert_mediums" is every medium used in the profile's alert configuration:
email, sms, voice_call, im, twitter. Delays, repeats and escalation levels are
in --full.

--name matches part of the name, any case.`,
		Example: `  s247cli monitor-profiles notification list
  s247cli monitor-profiles notification list --name email -o table`,
		Noun: "profiles", Path: "/notification_profiles",
		Scope: scopeAdmin, Endpoints: []string{"GET /notification_profiles"},
		Shape:    `{"data":[` + notificationShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.NotificationProfileColumns,
		FullCols: []string{"profile_id", "profile_name", "rca_needed", "suppress_automation"},
		Conv:     site24x7.NotificationProfileFrom,
		Keep:     func(p site24x7.NotificationProfile) bool { return name == "" || containsFold(p.Name, name) },
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only profiles whose name contains this text (any case)")
		},
	}.build(a)
}

func newNotificationGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.NotificationProfile]{
		Use:   "get <profile_id>",
		Short: "Show one notification profile",
		Long: `Show one notification profile by numeric ID.

Output: ` + notificationShape + `. --full returns the API's record unchanged, with the delay,
persistent alert and escalation settings. Exit code 4 if it does not exist.`,
		Example: "  s247cli monitor-profiles notification get 113770000041409003",
		IDName:  "profile_id", Path: "/notification_profiles/%s",
		Scope: scopeAdmin, Endpoints: []string{"GET /notification_profiles/{id}"},
		Shape: `{"data":` + notificationShape + `}; --full: the API record`,
		Cols:  site24x7.NotificationProfileColumns,
		Conv:  site24x7.NotificationProfileFrom,
	}.build(a)
}

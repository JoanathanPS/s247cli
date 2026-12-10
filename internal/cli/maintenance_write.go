package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/apiwrite"
	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/tzname"
)

const scopeOperationsRead = "Site24x7.Operations.Read"

// defaultMaintenanceDescription has no clock in it: a timestamp would change
// plan_hash on every run and --yes --expect could never match the dry run.
const defaultMaintenanceDescription = "created by s247cli"

// Maintenance types s247cli writes (Schedule Maintenance Constants).
var maintenanceTypes = map[string]int{"once": 3, "daily": 1, "weekly": 8}

// maintenanceWritable are the request parameters of Create/Update
// Maintenance in the API reference. Anything else in a GET record is dropped
// before a PUT.
var maintenanceWritable = []string{
	"display_name", "description", "maintenance_type", "start_date", "start_time", "end_date", "end_time",
	"monthly_start_date", "start_week", "start_day", "duration", "end_day", "week_days", "execute_every",
	"start_after", "timezone", "maintenance_start_on", "maintenance_end_type", "maintenance_end_after_times",
	"maintenance_end_on", "selection_type", "monitors", "monitor_groups", "tags", "subgroup_monitors",
	"perform_monitoring",
}

// maintenanceCommon survive a change of maintenance_type in an update.
var maintenanceCommon = []string{"display_name", "description", "selection_type", "monitors", "monitor_groups",
	"tags", "subgroup_monitors", "perform_monitoring", "timezone"}

var dayCodes = map[string]int{"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6}

func init() {
	writeKinds["maintenance.create"] = &writeKind{
		command: "maintenance create", action: "create", ep: apiwrite.CreateMaintenanceEP,
		plan: planMaintenanceCreate,
		send: func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error) {
			return c.CreateMaintenance(ctx, ch.Payload)
		},
		verify: verifyMaintenance, newID: idFrom("maintenance_id"),
	}
	writeKinds["maintenance.update"] = &writeKind{
		command: "maintenance update", action: "update", ep: apiwrite.UpdateMaintenanceEP,
		plan: planMaintenanceUpdate,
		send: func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error) {
			return c.UpdateMaintenance(ctx, ch.Target, ch.Payload)
		},
		verify: verifyMaintenance,
	}
	writeKinds["maintenance.delete"] = &writeKind{
		command: "maintenance delete", action: "delete", ep: apiwrite.DeleteMaintenanceEP,
		plan: planMaintenanceDelete,
		send: func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error) {
			return c.DeleteMaintenance(ctx, ch.Target)
		},
		verify: verifyGone("/maintenance/"),
	}
}

func idFrom(key string) func(json.RawMessage) string {
	return func(raw json.RawMessage) string {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		if v, ok := m[key]; ok {
			return fmt.Sprint(v)
		}
		return ""
	}
}

// maintenanceWriteCmds are the write subcommands of "maintenance".
func maintenanceWriteCmds(a *app) []*cobra.Command {
	return []*cobra.Command{newMaintenanceCreateCmd(a), newMaintenanceUpdateCmd(a), newMaintenanceDeleteCmd(a)}
}

// maintenanceFlags are the shared create/update flags.
type maintenanceFlags struct {
	name, description, typ, startDate, endDate, startTime, endTime, tz string
	days                                                               []string
	duration                                                           int
	monitors, groups, tags                                             []string
	performMonitoring                                                  bool
}

func (m *maintenanceFlags) add(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringVar(&m.name, "name", "", "display name")
	f.StringVar(&m.description, "description", "", `description (create default: "created by s247cli")`)
	f.StringVar(&m.typ, "type", "", "once, daily or weekly")
	f.StringVar(&m.startDate, "start-date", "", "start date yyyy-mm-dd (once)")
	f.StringVar(&m.endDate, "end-date", "", "end date yyyy-mm-dd (once)")
	f.StringVar(&m.startTime, "start-time", "", "start time hh:mm")
	f.StringVar(&m.endTime, "end-time", "", "end time hh:mm (once, daily)")
	f.StringSliceVar(&m.days, "days", nil, "weekdays for weekly: sun,mon,tue,wed,thu,fri,sat")
	f.IntVar(&m.duration, "duration", 0, "minutes, 1 to 1400 (weekly)")
	f.StringVar(&m.tz, "tz", "", "time zone: an IANA name such as Asia/Kolkata, or an abbreviation (IST, PST, CET, ...); default: the account's. Abbreviations are ambiguous (IST is also Irish and Israel time); see \"s247cli explain timezone\"")
	f.StringSliceVar(&m.monitors, "monitor", nil, "monitor ID (repeatable)")
	f.StringSliceVar(&m.groups, "group", nil, "monitor group ID (repeatable)")
	f.StringSliceVar(&m.tags, "tag", nil, "tag ID (repeatable)")
	f.BoolVar(&m.performMonitoring, "perform-monitoring", true, "keep monitoring during the window")
}

// fields turns the flags that were given into API keys.
func (m *maintenanceFlags) fields(cmd *cobra.Command) (map[string]any, error) {
	f := cmd.Flags()
	out := map[string]any{}
	set := func(flag, key string, v any) {
		if f.Changed(flag) {
			out[key] = v
		}
	}
	set("name", "display_name", m.name)
	set("description", "description", m.description)
	if f.Changed("type") {
		t, ok := maintenanceTypes[m.typ]
		if !ok {
			return nil, output.Usage("--type must be once, daily or weekly")
		}
		out["maintenance_type"] = t
	}
	set("start-date", "start_date", m.startDate)
	set("end-date", "end_date", m.endDate)
	set("start-time", "start_time", m.startTime)
	set("end-time", "end_time", m.endTime)
	set("duration", "duration", m.duration)
	if f.Changed("tz") {
		tz, err := normalizeTimezone(m.tz)
		if err != nil {
			return nil, err
		}
		out["timezone"] = tz
	}
	set("perform-monitoring", "perform_monitoring", m.performMonitoring)
	if f.Changed("days") {
		var codes []int
		for _, d := range m.days {
			c, ok := dayCodes[strings.ToLower(strings.TrimSpace(d))]
			if !ok {
				return nil, output.Usage("--days: unknown day %q (use sun..sat)", d)
			}
			codes = append(codes, c)
		}
		out["week_days"] = codes
	}
	n := 0
	for _, sel := range []struct {
		flag, key string
		code      int
		ids       []string
	}{{"monitor", "monitors", 2, m.monitors}, {"group", "monitor_groups", 1, m.groups}, {"tag", "tags", 3, m.tags}} {
		if !f.Changed(sel.flag) {
			continue
		}
		if err := checkIDs("--"+sel.flag, sel.ids); err != nil {
			return nil, err
		}
		n++
		out["selection_type"] = sel.code
		out[sel.key] = sel.ids
	}
	if n > 1 {
		return nil, output.Usage("use only one of --monitor, --group, --tag")
	}
	return out, nil
}

// validateMaintenance checks a full create/update body against the docs'
// mandatory parameters. It also guards plan files edited by hand.
func validateMaintenance(b map[string]any) error {
	for k := range b {
		if !contains(maintenanceWritable, k) {
			return output.Usage("maintenance field %q is not supported", k)
		}
	}
	if s, _ := b["display_name"].(string); strings.TrimSpace(s) == "" {
		return output.Usage("a maintenance needs --name")
	}
	sel := canon(generic(b["selection_type"]))
	key := map[string]string{"1": "monitor_groups", "2": "monitors", "3": "tags"}[sel]
	if key == "" {
		return output.Errorf(output.ExitUsage, "selection_required", "pass --monitor, --group or --tag",
			"select monitors, groups or tags; all-monitors maintenance is refused")
	}
	ids, _ := generic(b[key]).([]any)
	if len(ids) == 0 {
		return output.Usage("selection_type %s needs a non-empty %s", sel, key)
	}
	for _, id := range ids {
		if !digitsRe.MatchString(canon(id)) {
			return output.Usage("%s: %q is not a numeric ID", key, canon(id))
		}
	}
	str := func(k string) string { s, _ := b[k].(string); return s }
	needTime := func(k string) error {
		if !hhmmRe.MatchString(str(k)) {
			return output.Usage("%s must be hh:mm, got %q", k, str(k))
		}
		return nil
	}
	switch canon(generic(b["maintenance_type"])) {
	case "3": // once
		for _, k := range []string{"start_date", "end_date"} {
			if !dateRe.MatchString(str(k)) {
				return output.Usage("a once maintenance needs %s as yyyy-mm-dd", k)
			}
		}
		if err := errors.Join(needTime("start_time"), needTime("end_time")); err != nil {
			return output.AsError(err)
		}
		start, err1 := time.Parse("2006-01-02 15:04", str("start_date")+" "+str("start_time"))
		end, err2 := time.Parse("2006-01-02 15:04", str("end_date")+" "+str("end_time"))
		if err1 != nil || err2 != nil || !end.After(start) {
			return output.Usage("the window must end after it starts")
		}
	case "1": // daily
		if err := errors.Join(needTime("start_time"), needTime("end_time")); err != nil {
			return output.AsError(err)
		}
	case "8": // weekly by day
		if err := needTime("start_time"); err != nil {
			return err
		}
		if d, _ := generic(b["week_days"]).([]any); len(d) == 0 {
			return output.Usage("a weekly maintenance needs --days")
		}
		dur := canon(generic(b["duration"]))
		var n int
		if _, err := fmt.Sscan(dur, &n); err != nil || n < 1 || n > 1400 {
			return output.Usage("a weekly maintenance needs --duration from 1 to 1400 minutes")
		}
	case "":
		return output.Usage("a maintenance needs --type once, daily or weekly")
	default:
		// Other types exist in Site24x7 (monthly, yearly); s247cli updates them
		// only when the type itself is not changed.
	}
	return nil
}

// normalizeTimezone maps an abbreviation to its IANA name or checks that the
// name is known; it runs before any request. The accepted list is IANA's, not
// the API's (the API reference gives no list).
func normalizeTimezone(s string) (string, error) {
	if name, _, ok := tzname.Normalize(s); ok {
		return name, nil
	}
	hint := "use an IANA name such as Asia/Kolkata or America/New_York; see \"s247cli explain timezone\""
	if sug := tzname.Suggest(s, 5); len(sug) > 0 {
		hint = "did you mean: " + strings.Join(sug, ", ") + "? Also see \"s247cli explain timezone\""
	}
	return "", output.Errorf(output.ExitUsage, "bad_timezone", hint, "--tz %q is not a known time zone; nothing was sent", s)
}

// checkSpecTimezone applies normalizeTimezone to a spec that may come from a
// hand-edited plan file.
func checkSpecTimezone(fields map[string]any) error {
	v, ok := fields["timezone"]
	if !ok {
		return nil
	}
	s, _ := v.(string)
	tz, err := normalizeTimezone(s)
	if err != nil {
		return err
	}
	fields["timezone"] = tz
	return nil
}

func newMaintenanceCreateCmd(a *app) *cobra.Command {
	var m maintenanceFlags
	var o writeOpts
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Schedule a maintenance window (dry run unless --yes)",
		Long: `Schedule a maintenance window for monitors, monitor groups or tags.
Dry run by default: prints the plan and exits 6. --yes creates it with the
write login (Site24x7.Operations.Create) and reads it back.

Types: once (--start-date --start-time --end-date --end-time), daily
(--start-time --end-time), weekly (--days --start-time --duration).`,
		Example: `  s247cli maintenance create --name "DB patch" --monitor 123 --type once --start-date 2026-12-20 --start-time 22:00 --end-date 2026-12-20 --end-time 23:00
  s247cli maintenance create --name "Nightly backup" --group 789 --type daily --start-time 01:00 --end-time 01:30 --tz IST
  s247cli maintenance create --name "Sunday deploy" --tag 55 --type weekly --days sun --start-time 03:00 --duration 60 --yes --expect <plan_hash>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			f, err := m.fields(cmd)
			if err != nil {
				return err
			}
			if _, ok := f["description"]; !ok {
				f["description"] = defaultMaintenanceDescription
			}
			if _, ok := f["perform_monitoring"]; !ok {
				f["perform_monitoring"] = true
			}
			return runWrite(cmd, a, []writeSpec{{Kind: "maintenance.create", Fields: f}}, o)
		},
	}
	m.add(cmd)
	addWriteFlags(cmd, &o)
	return writeDoc(cmd, apiwrite.CreateMaintenanceEP, scopeOperationsRead, "GET /maintenance", "GET /maintenance/{maintenance_id}")
}

func planMaintenanceCreate(ctx context.Context, a *app, s writeSpec) (*change, error) {
	if err := checkSpecTimezone(s.Fields); err != nil {
		return nil, err
	}
	payload := genericMap(s.Fields)
	if err := validateMaintenance(payload); err != nil {
		return nil, err
	}
	ch := &change{After: payload, Payload: payload, Name: fmt.Sprint(payload["display_name"]), Diff: diffMaps(nil, payload)}
	list, err := getList(ctx, a, "/maintenance")
	if err != nil {
		return nil, err
	}
	for _, m := range list {
		if m["display_name"] == payload["display_name"] {
			ch.Notes = append(ch.Notes, fmt.Sprintf("a maintenance named %q already exists (%v); this creates another", payload["display_name"], m["maintenance_id"]))
		}
	}
	return ch, nil
}

func newMaintenanceUpdateCmd(a *app) *cobra.Command {
	var m maintenanceFlags
	var o writeOpts
	cmd := &cobra.Command{
		Use:   "update <maintenance_id>",
		Short: "Change a maintenance window (dry run unless --yes)",
		Long: `Change a scheduled maintenance. Reads it first and sends the full body the
API needs, with only the given flags changed. Dry run by default (exit 6);
--yes applies with the write login (Site24x7.Operations.Update).`,
		Example: `  s247cli maintenance update 456 --end-time 23:30
  s247cli maintenance update 456 --monitor 123 --monitor 124
  s247cli maintenance update 456 --name "DB patch v2" --yes --expect <plan_hash>`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkID("maintenance_id", args[0]); err != nil {
				return err
			}
			f, err := m.fields(cmd)
			if err != nil {
				return err
			}
			if len(f) == 0 {
				return output.Usage("nothing to change: pass at least one flag")
			}
			return runWrite(cmd, a, []writeSpec{{Kind: "maintenance.update", ID: args[0], Fields: f}}, o)
		},
	}
	m.add(cmd)
	addWriteFlags(cmd, &o)
	return writeDoc(cmd, apiwrite.UpdateMaintenanceEP, scopeOperationsRead, "GET /maintenance/{maintenance_id}")
}

func planMaintenanceUpdate(ctx context.Context, a *app, s writeSpec) (*change, error) {
	if err := checkID("maintenance_id", s.ID); err != nil {
		return nil, err
	}
	if err := checkSpecTimezone(s.Fields); err != nil {
		return nil, err
	}
	before, err := getRecord(ctx, a, "/maintenance/"+s.ID, "2.0")
	if err != nil {
		return nil, err
	}
	fields := genericMap(s.Fields)
	keep := maintenanceWritable
	if t, ok := fields["maintenance_type"]; ok && !sameValue(t, before["maintenance_type"]) {
		keep = maintenanceCommon
	}
	base := pick(before, keep)
	if _, ok := fields["selection_type"]; ok { // a new selection replaces the old one
		for _, k := range []string{"monitors", "monitor_groups", "tags", "subgroup_monitors"} {
			delete(base, k)
		}
	}
	payload := genericMap(base)
	for k, v := range fields {
		payload[k] = v
	}
	if err := validateMaintenance(payload); err != nil {
		return nil, err
	}
	old := pick(before, maintenanceWritable)
	ch := &change{Target: s.ID, Name: fmt.Sprint(before["display_name"]), Before: old, After: payload, Payload: payload,
		Diff: diffMaps(old, payload)}
	if len(ch.Diff) == 0 {
		return nil, output.Errorf(output.ExitUsage, "no_change", "", "maintenance %s already has these values", s.ID)
	}
	return ch, nil
}

func newMaintenanceDeleteCmd(a *app) *cobra.Command {
	var o writeOpts
	var confirm string
	cmd := &cobra.Command{
		Use:   "delete <maintenance_id>",
		Short: "Delete a maintenance window (dry run unless --yes; needs --confirm-name)",
		Long: `Delete one scheduled maintenance. Dry run by default (exit 6). Applying
needs --yes and --confirm-name with the maintenance's exact display name, and
the write login (Site24x7.Operations.Delete). Deleting cannot be undone; the
plan's "before" holds the full configuration to recreate it.`,
		Example: `  s247cli maintenance delete 456
  s247cli maintenance delete 456 --confirm-name "DB patch" --yes --expect <plan_hash>`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkID("maintenance_id", args[0]); err != nil {
				return err
			}
			return runWrite(cmd, a, []writeSpec{{Kind: "maintenance.delete", ID: args[0], ConfirmName: confirm}}, o)
		},
	}
	cmd.Flags().StringVar(&confirm, "confirm-name", "", "the maintenance's exact display name (required with --yes)")
	addWriteFlags(cmd, &o)
	return writeDoc(cmd, apiwrite.DeleteMaintenanceEP, scopeOperationsRead, "GET /maintenance/{maintenance_id}")
}

func planMaintenanceDelete(ctx context.Context, a *app, s writeSpec) (*change, error) {
	if err := checkID("maintenance_id", s.ID); err != nil {
		return nil, err
	}
	before, err := getRecord(ctx, a, "/maintenance/"+s.ID, "2.0")
	if err != nil {
		return nil, err
	}
	name := fmt.Sprint(before["display_name"])
	ch := &change{Target: s.ID, Name: name, Before: before,
		Diff: []diffEntry{{Key: "maintenance", Before: name, After: nil}}}
	if s.ConfirmName != name {
		ch.Notes = append(ch.Notes, fmt.Sprintf("applying needs --confirm-name %q", name))
	}
	return ch, nil
}

func verifyMaintenance(ctx context.Context, a *app, ch *change, id string) error {
	if !digitsRe.MatchString(id) {
		return output.Errorf(output.ExitAPI, "verify_failed", "check the console", "%s: the response had no maintenance_id to read back", ch.Ref)
	}
	rec, err := getRecord(ctx, a, "/maintenance/"+id, "2.0")
	if err != nil {
		return output.Errorf(output.ExitAPI, "verify_failed", "check the console", "%s was sent, but reading it back failed: %s", ch.Ref, err)
	}
	ch.After = pick(rec, maintenanceWritable)
	return verifyKeys(ch, rec)
}

// verifyGone checks a deleted object now reads as not found.
func verifyGone(prefix string) func(context.Context, *app, *change, string) error {
	return func(ctx context.Context, a *app, ch *change, id string) error {
		_, err := getRecord(ctx, a, prefix+id, "2.0")
		if e := output.AsError(err); err != nil && e.Exit == output.ExitNotFound {
			ch.After = nil
			return nil
		}
		return output.Errorf(output.ExitAPI, "verify_failed", "check the console", "%s was sent, but %s%s still reads back", ch.Ref, prefix, id)
	}
}

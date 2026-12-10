package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/apiwrite"
	"github.com/JoanathanPS/s247cli/internal/output"
)

// invokeURLWritable are the Invoke URL parameters (IT Automation Parameters >
// Invoke URL) s247cli sends. Credentials (username, password, oauth2) are
// never taken or copied.
var invokeURLWritable = []string{
	"action_type", "action_name", "action_url", "action_timeout", "action_method", "suppress_alert",
	"send_incident_parameters", "send_custom_parameters", "custom_parameters", "send_in_json_format", "user_agent",
}

// httpMethods for Invoke URL (HTTP Methods constants), by flag value.
var httpMethods = map[string]string{"POST": "P", "GET": "G", "PUT": "U", "DELETE": "D", "PATCH": "A", "HEAD": "H"}

// alertTypes maps --on values to action rule constants (alert_type).
var alertTypes = map[string]int{"down": 0, "up": 1, "trouble": 2, "any": -1}

// monitorReadOnly are Retrieve Monitor keys that are not Update Monitor
// parameters.
var monitorReadOnly = []string{"monitor_id", "state", "is_upgrade_available", "status", "created_time", "modified_time"}

// automationsMapEnabled gates "automations map". It stays false until the
// command has been run against a test monitor; flipping it to true is the only
// change needed to enable the command and plan files that map an automation.
var automationsMapEnabled = false

// errMapNotEnabled is the refusal returned while automationsMapEnabled is false.
func errMapNotEnabled() error {
	return output.Errorf(output.ExitUsage, "not_enabled",
		"automations map needs a live test on a test monitor first; map the automation in the Site24x7 console (IT Automation settings)",
		"automations map is not enabled yet")
}

func init() {
	writeKinds["automation.create"] = &writeKind{
		command: "automations create", action: "create", ep: apiwrite.CreateAutomationEP,
		plan: planAutomationCreate,
		send: func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error) {
			return c.CreateAutomation(ctx, ch.Payload)
		},
		verify: verifyAutomation, newID: idFrom("action_id"),
	}
	writeKinds["automation.update"] = &writeKind{
		command: "automations update", action: "update", ep: apiwrite.UpdateAutomationEP,
		plan: planAutomationUpdate,
		send: func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error) {
			return c.UpdateAutomation(ctx, ch.Target, ch.Payload)
		},
		verify: verifyAutomation,
	}
	writeKinds["automation.map"] = &writeKind{
		command: "automations map", action: "map", ep: apiwrite.UpdateMonitorEP,
		plan: planAutomationMap,
		send: func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error) {
			return c.UpdateMonitor(ctx, ch.Target, ch.Payload)
		},
		verify: verifyMonitorActions,
	}
}

// automationsWriteCmds are the write subcommands of "automations".
func automationsWriteCmds(a *app) []*cobra.Command {
	return []*cobra.Command{newAutomationsCreateCmd(a), newAutomationsUpdateCmd(a), newAutomationsMapCmd(a)}
}

type invokeURLFlags struct {
	name, url, method string
	timeout           int
	incident, json    bool
}

func (f *invokeURLFlags) add(cmd *cobra.Command, create bool) {
	fs := cmd.Flags()
	fs.StringVar(&f.name, "name", "", "display name")
	fs.StringVar(&f.url, "url", "", "http(s) URL to call when the action runs")
	def, defT := "", 0
	if create {
		def, defT = "POST", 15
	}
	fs.StringVar(&f.method, "method", def, "HTTP method: POST, GET, PUT, DELETE, PATCH or HEAD")
	fs.IntVar(&f.timeout, "timeout", defT, "seconds to wait, 1 to 90")
	fs.BoolVar(&f.incident, "send-incident-parameters", true, "send the incident details with the call")
	fs.BoolVar(&f.json, "json", true, "send the parameters as JSON")
}

func (f *invokeURLFlags) fields(cmd *cobra.Command, create bool) (map[string]any, error) {
	fs := cmd.Flags()
	out := map[string]any{}
	ch := func(n string) bool { return create || fs.Changed(n) }
	if ch("name") {
		out["action_name"] = f.name
	}
	if ch("url") {
		out["action_url"] = f.url
	}
	if ch("method") {
		m, ok := httpMethods[strings.ToUpper(f.method)]
		if !ok {
			return nil, output.Usage("--method must be POST, GET, PUT, DELETE, PATCH or HEAD")
		}
		out["action_method"] = m
	}
	if ch("timeout") {
		out["action_timeout"] = f.timeout
	}
	if ch("send-incident-parameters") {
		out["send_incident_parameters"] = f.incident
	}
	if ch("json") {
		out["send_in_json_format"] = f.json
	}
	if create {
		out["action_type"] = 1
	}
	return out, nil
}

// validateInvokeURL checks a full Invoke URL body.
func validateInvokeURL(b map[string]any) error {
	for k := range b {
		if !contains(invokeURLWritable, k) {
			return output.Usage("automation field %q is not supported", k)
		}
	}
	if canon(generic(b["action_type"])) != "1" {
		return output.Usage("only Invoke URL automations (action_type 1) are supported")
	}
	if s, _ := b["action_name"].(string); strings.TrimSpace(s) == "" {
		return output.Usage("an automation needs --name")
	}
	raw, _ := b["action_url"].(string)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return output.Usage("--url must be an http(s) URL")
	}
	if u.User != nil {
		return output.Usage("--url must not contain credentials")
	}
	var t int
	if _, err := fmt.Sscan(canon(generic(b["action_timeout"])), &t); err != nil || t < 1 || t > 90 {
		return output.Usage("--timeout must be 1 to 90 seconds")
	}
	m := canon(generic(b["action_method"]))
	found := false
	for _, v := range httpMethods {
		found = found || v == m
	}
	if !found {
		return output.Usage("unsupported action_method %q", m)
	}
	return nil
}

func newAutomationsCreateCmd(a *app) *cobra.Command {
	var f invokeURLFlags
	var o writeOpts
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an Invoke URL automation (dry run unless --yes)",
		Long: `Create an IT automation of type Invoke URL (a webhook Site24x7 calls when a
mapped monitor changes state). Other action types, and URL credentials, are
not offered. Dry run by default (exit 6); --yes creates it with the write
login (Site24x7.Operations.Create) and reads it back. Map it to a monitor
with "automations map".`,
		Example: `  s247cli automations create --name "Page on-call" --url https://hooks.example.com/site24x7
  s247cli automations create --name "Restart hook" --url https://ops.example.com/restart --method POST --timeout 30 --yes --expect <plan_hash>`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fields, err := f.fields(cmd, true)
			if err != nil {
				return err
			}
			return runWrite(cmd, a, []writeSpec{{Kind: "automation.create", Fields: fields}}, o)
		},
	}
	f.add(cmd, true)
	addWriteFlags(cmd, &o)
	return writeDoc(cmd, apiwrite.CreateAutomationEP, scopeOperationsRead, "GET /it_automation", "GET /it_automation/{action_id}")
}

func planAutomationCreate(ctx context.Context, a *app, s writeSpec) (*change, error) {
	payload := genericMap(s.Fields)
	if err := validateInvokeURL(payload); err != nil {
		return nil, err
	}
	ch := &change{After: payload, Payload: payload, Name: fmt.Sprint(payload["action_name"]), Diff: diffMaps(nil, payload)}
	list, err := getList(ctx, a, "/it_automation")
	if err != nil {
		return nil, err
	}
	for _, m := range list {
		if m["action_name"] == payload["action_name"] {
			ch.Notes = append(ch.Notes, fmt.Sprintf("an automation named %q already exists (%v); consider reusing it with \"automations map\"", payload["action_name"], m["action_id"]))
		}
	}
	return ch, nil
}

func newAutomationsUpdateCmd(a *app) *cobra.Command {
	var f invokeURLFlags
	var o writeOpts
	cmd := &cobra.Command{
		Use:   "update <action_id>",
		Short: "Change an Invoke URL automation (dry run unless --yes)",
		Long: `Change an Invoke URL automation. Reads it first and sends the full body with
only the given flags changed. Refused for other action types and for
automations that hold credentials (username, password, OAuth), so a masked
secret is never written back. Dry run by default (exit 6); --yes applies with
the write login (Site24x7.Operations.Update).`,
		Example: `  s247cli automations update 25000001020037 --timeout 30
  s247cli automations update 25000001020037 --url https://hooks.example.com/v2 --yes --expect <plan_hash>`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkID("action_id", args[0]); err != nil {
				return err
			}
			fields, err := f.fields(cmd, false)
			if err != nil {
				return err
			}
			if len(fields) == 0 {
				return output.Usage("nothing to change: pass at least one flag")
			}
			return runWrite(cmd, a, []writeSpec{{Kind: "automation.update", ID: args[0], Fields: fields}}, o)
		},
	}
	f.add(cmd, false)
	addWriteFlags(cmd, &o)
	return writeDoc(cmd, apiwrite.UpdateAutomationEP, scopeOperationsRead, "GET /it_automation", "GET /it_automation/{action_id}")
}

// automationRecord reads one automation and fills action_type from the list
// when the single-record response leaves it out (as the docs example does).
func automationRecord(ctx context.Context, a *app, id string) (map[string]any, error) {
	rec, err := getRecord(ctx, a, "/it_automation/"+id, "2.0")
	if err != nil {
		return nil, err
	}
	if _, ok := rec["action_type"]; !ok {
		list, err := getList(ctx, a, "/it_automation")
		if err != nil {
			return nil, err
		}
		for _, m := range list {
			if fmt.Sprint(m["action_id"]) == id {
				rec["action_type"] = m["action_type"]
			}
		}
	}
	return rec, nil
}

func planAutomationUpdate(ctx context.Context, a *app, s writeSpec) (*change, error) {
	if err := checkID("action_id", s.ID); err != nil {
		return nil, err
	}
	before, err := automationRecord(ctx, a, s.ID)
	if err != nil {
		return nil, err
	}
	if canon(generic(before["action_type"])) != "1" {
		return nil, output.Errorf(output.ExitUsage, "unsupported_automation", "change it in the Site24x7 console",
			"automation %s is not an Invoke URL automation (action_type %v)", s.ID, before["action_type"])
	}
	creds := secretsIn(before)
	for _, k := range []string{"username", "auth_method", "oauth2_provider"} {
		if v, ok := before[k].(string); ok && v != "" {
			creds = append(creds, k)
		}
	}
	if len(creds) > 0 {
		return nil, output.Errorf(output.ExitUsage, "unsafe_full_body", "change it in the Site24x7 console",
			"automation %s holds credentials (%s); s247cli will not send them back", s.ID, strings.Join(creds, ", "))
	}
	old := pick(before, invokeURLWritable)
	payload := genericMap(old)
	for k, v := range genericMap(s.Fields) {
		payload[k] = v
	}
	if err := validateInvokeURL(payload); err != nil {
		return nil, err
	}
	ch := &change{Target: s.ID, Name: fmt.Sprint(before["action_name"]), Before: old, After: payload, Payload: payload,
		Diff: diffMaps(old, payload)}
	if len(ch.Diff) == 0 {
		return nil, output.Errorf(output.ExitUsage, "no_change", "", "automation %s already has these values", s.ID)
	}
	return ch, nil
}

func verifyAutomation(ctx context.Context, a *app, ch *change, id string) error {
	if !digitsRe.MatchString(id) {
		return output.Errorf(output.ExitAPI, "verify_failed", "check the console", "%s: the response had no action_id to read back", ch.Ref)
	}
	rec, err := getRecord(ctx, a, "/it_automation/"+id, "2.0")
	if err != nil {
		return output.Errorf(output.ExitAPI, "verify_failed", "check the console", "%s was sent, but reading it back failed: %s", ch.Ref, err)
	}
	ch.After = pick(rec, invokeURLWritable)
	return verifyKeys(ch, rec)
}

func newAutomationsMapCmd(a *app) *cobra.Command {
	var o writeOpts
	var monitor string
	var on []string
	cmd := &cobra.Command{
		Use:   "map <action_id>",
		Short: "Run an existing automation when a monitor changes state (not enabled yet)",
		Long: `Not enabled yet: this command is hidden and refuses to run (not_enabled, exit 2)
until it has been tested on a test monitor.

Map (reuse) an existing IT automation on a monitor: adds entries to the
monitor's action_ids. Update Monitor needs the monitor's full body, so the
command reads the monitor (version 2.1) and sends it back with only
action_ids changed; the diff shows only that key. Refused when the monitor
record holds credentials, so a masked secret is never written back.

--on: down, up, trouble or any (status change); repeatable.
Dry run by default (exit 6); --yes applies with the write login
(Site24x7.Admin.Update).`,
		Example: `  s247cli automations map 25000001020037 --monitor 123412341234123411
  s247cli automations map 25000001020037 --monitor 123412341234123411 --on down --on trouble --yes --expect <plan_hash>`,
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !automationsMapEnabled {
				return errMapNotEnabled()
			}
			if err := checkID("action_id", args[0]); err != nil {
				return err
			}
			if err := checkID("monitor_id", monitor); err != nil {
				return err
			}
			return runWrite(cmd, a, []writeSpec{{Kind: "automation.map", ID: args[0], Monitor: monitor, On: on}}, o)
		},
	}
	cmd.Flags().StringVar(&monitor, "monitor", "", "monitor ID (required)")
	cmd.Flags().StringSliceVar(&on, "on", []string{"down"}, "when to run: down, up, trouble, any")
	addWriteFlags(cmd, &o)
	return writeDoc(cmd, apiwrite.UpdateMonitorEP, scopeOperationsRead+" and "+scopeAdmin, "GET /it_automation/{action_id}", "GET /monitors/{monitor_id}")
}

func planAutomationMap(ctx context.Context, a *app, s writeSpec) (*change, error) {
	if !automationsMapEnabled {
		return nil, errMapNotEnabled()
	}
	if err := checkID("action_id", s.ID); err != nil {
		return nil, err
	}
	if err := checkID("monitor_id", s.Monitor); err != nil {
		return nil, err
	}
	if len(s.On) == 0 {
		return nil, output.Usage("--on needs at least one of down, up, trouble, any")
	}
	var types []int
	for _, o := range s.On {
		t, ok := alertTypes[strings.ToLower(strings.TrimSpace(o))]
		if !ok {
			return nil, output.Usage("--on: unknown %q (use down, up, trouble, any)", o)
		}
		types = append(types, t)
	}
	act, err := getRecord(ctx, a, "/it_automation/"+s.ID, "2.0")
	if err != nil {
		return nil, err
	}
	mon, err := getRecord(ctx, a, "/monitors/"+s.Monitor, "2.1")
	if err != nil {
		return nil, err
	}
	if creds := secretsIn(mon); len(creds) > 0 {
		return nil, output.Errorf(output.ExitUsage, "unsafe_full_body", "map it in the Site24x7 console",
			"monitor %s holds credentials (%s); Update Monitor needs the full body and s247cli will not send them back", s.Monitor, strings.Join(creds, ", "))
	}
	payload := genericMap(mon)
	for _, k := range monitorReadOnly {
		delete(payload, k)
	}
	if _, ok := payload["type"]; !ok { // the docs sample calls it monitor_type
		if t, ok := payload["monitor_type"]; ok {
			payload["type"] = t
		}
	}
	delete(payload, "monitor_type")
	existing, _ := generic(mon["action_ids"]).([]any)
	actions := append([]any{}, existing...)
	seen := map[string]bool{}
	for _, e := range existing {
		if m, ok := e.(map[string]any); ok {
			seen[canon(m["action_id"])+"/"+canon(m["alert_type"])] = true
		}
	}
	for _, t := range types {
		key := s.ID + "/" + canon(float64(t))
		if !seen[key] {
			seen[key] = true
			actions = append(actions, map[string]any{"action_id": s.ID, "alert_type": float64(t)})
		}
	}
	payload["action_ids"] = actions
	before := map[string]any{"action_ids": existing}
	if existing == nil {
		before["action_ids"] = []any{}
	}
	ch := &change{Target: s.Monitor, Name: fmt.Sprint(mon["display_name"]), Before: before,
		After: map[string]any{"action_ids": actions}, Payload: payload, Diff: diffMaps(before, map[string]any{"action_ids": actions}),
		Notes: []string{fmt.Sprintf("maps automation %s (%v) on monitor %s; Update Monitor sends the monitor's full body with only action_ids changed", s.ID, act["action_name"], s.Monitor)}}
	if len(ch.Diff) == 0 {
		return nil, output.Errorf(output.ExitUsage, "no_change", "", "automation %s is already mapped on monitor %s for %s", s.ID, s.Monitor, strings.Join(s.On, ", "))
	}
	return ch, nil
}

func verifyMonitorActions(ctx context.Context, a *app, ch *change, id string) error {
	rec, err := getRecord(ctx, a, "/monitors/"+id, "2.1")
	if err != nil {
		return output.Errorf(output.ExitAPI, "verify_failed", "check the console", "%s was sent, but reading it back failed: %s", ch.Ref, err)
	}
	ch.After = map[string]any{"action_ids": rec["action_ids"]}
	return verifyKeys(ch, rec)
}

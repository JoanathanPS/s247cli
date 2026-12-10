package cli

// Shared plumbing for the write commands (maintenance create|update|delete,
// automations create|update|map, apply). Every write follows the same steps:
//
//  1. Build a plan with GETs only (read login): before, after, diff, payload.
//  2. Without --yes: print the plan and exit 6 (needs_confirmation).
//  3. With --yes: refuse if --expect (or the plan file) no longer matches the
//     live state, check the write login and its scope, then send each change
//     with the apiwrite client, log it, and read it back to verify.
//
// This is the only file set that imports internal/apiwrite (write_*.go).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/apiwrite"
	"github.com/JoanathanPS/s247cli/internal/auth"
	"github.com/JoanathanPS/s247cli/internal/output"
)

// maxChangesLimit is the most changes one run may apply.
const maxChangesLimit = 5

// annWrite marks a write command in "schema"; its value is the write scope.
const annWrite = "s247.write"

// writeSpec is the user's input for one change. Plan files store specs, so
// "apply" rebuilds every change from live state before sending it.
type writeSpec struct {
	Kind        string         `json:"kind"`
	ID          string         `json:"id,omitempty"`
	Fields      map[string]any `json:"fields,omitempty"`
	ConfirmName string         `json:"confirm_name,omitempty"`
	Monitor     string         `json:"monitor,omitempty"`
	On          []string       `json:"on,omitempty"`
}

type diffEntry struct {
	Key    string `json:"key"`
	Before any    `json:"before"`
	After  any    `json:"after"`
}

// change is one planned write.
type change struct {
	Ref      string         `json:"ref"` // chg-1, chg-2, ...
	Command  string         `json:"command"`
	Action   string         `json:"action"`
	Endpoint string         `json:"endpoint"`
	Scope    string         `json:"scope"`
	Target   string         `json:"target,omitempty"`
	Name     string         `json:"name,omitempty"`
	Before   map[string]any `json:"before,omitempty"`
	After    map[string]any `json:"after,omitempty"`
	Diff     []diffEntry    `json:"diff,omitempty"`
	Payload  map[string]any `json:"payload,omitempty"`
	Notes    []string       `json:"notes,omitempty"`
	Hash     string         `json:"hash"`
	// Set when applied.
	Applied  bool   `json:"applied,omitempty"`
	Verified bool   `json:"verified,omitempty"`
	ResultID string `json:"result_id,omitempty"`

	spec writeSpec
	ep   apiwrite.Endpoint
}

// writeKind knows how to plan, send and verify one kind of change.
type writeKind struct {
	command string
	action  string
	ep      apiwrite.Endpoint
	plan    func(ctx context.Context, a *app, s writeSpec) (*change, error)
	send    func(ctx context.Context, c *apiwrite.Client, ch *change) (json.RawMessage, error)
	// verify reads the object back; id is the target (or the new object's ID).
	verify func(ctx context.Context, a *app, ch *change, id string) error
	// newID extracts the created object's ID from the write response.
	newID func(resp json.RawMessage) string
}

// writeKinds is filled by write_maintenance.go and write_automations.go.
var writeKinds = map[string]*writeKind{}

type writeOpts struct {
	yes        bool
	expect     string
	planOut    string
	maxChanges int
	// full prints every change in full: before, after, payload and the
	// whole diff (default: create shows only after; update shows only diff).
	full bool
	// fromPlan holds the hashes stored in a plan file, keyed by ref.
	fromPlan map[string]string
	// refs, when set, names each spec (apply keeps the plan file's refs).
	refs []string
}

// addWriteFlags adds --yes, --expect and --plan-out.
func addWriteFlags(cmd *cobra.Command, o *writeOpts) {
	f := cmd.Flags()
	f.BoolVar(&o.yes, "yes", false, "apply the change (default: dry run, print the plan and exit 6)")
	f.StringVar(&o.expect, "expect", "", "plan_hash from the dry run; refuse if live state changed since (required for agents with --yes)")
	f.StringVar(&o.planOut, "plan-out", "", "also write the plan to this file, for \"s247cli apply\"")
	f.BoolVar(&o.full, "full", false, "print before, after, payload and the whole diff (default: create shows only after, update only the changed keys)")
}

// writeDoc records a write command for "schema": the write scope, the write
// endpoint and the GETs it reads with the read login.
func writeDoc(cmd *cobra.Command, ep apiwrite.Endpoint, readScope string, reads ...string) *cobra.Command {
	out := `{"data":{"dry_run","plan_hash","changes":[{"ref","command","action","endpoint","scope","target","name","after" (create),"diff":[{"key","before","after"}] (update: changed paths only; delete),"before" (delete),"notes","hash","applied","verified","result_id"}],"apply"}}; --full adds before, after, payload and the whole diff; dry run exits 6 with {"error":{"code":"needs_confirmation"}}`
	apiDoc(cmd, ep.Scope, ep.Version, out, append([]string{docEndpoint(ep)}, reads...)...)
	cmd.Annotations[annWrite] = ep.Scope
	return note(cmd, "WRITE: dry run by default (exit 6, nothing sent); --yes applies with the write login (s247cli auth login --write). Reads use the read login ("+readScope+"). At most "+strconv.Itoa(maxChangesLimit)+" changes per run; every applied change is logged to <config dir>/writes.log and read back.")
}

// docEndpoint names the {id} as the API reference does.
func docEndpoint(ep apiwrite.Endpoint) string {
	name := map[string]string{"/maintenance/": "maintenance_id", "/it_automation/": "action_id", "/monitors/": "monitor_id"}
	for prefix, n := range name {
		if strings.HasPrefix(ep.Path, prefix) {
			return ep.Method + " " + strings.Replace(ep.Path, "{id}", "{"+n+"}", 1)
		}
	}
	return ep.String()
}

// runWrite plans specs and, with --yes, applies them.
func runWrite(cmd *cobra.Command, a *app, specs []writeSpec, o writeOpts) error {
	if o.maxChanges <= 0 {
		o.maxChanges = maxChangesLimit
	}
	if o.maxChanges > maxChangesLimit {
		return output.Usage("--max-changes is at most %d", maxChangesLimit)
	}
	if len(specs) == 0 {
		return output.Usage("the plan has no changes")
	}
	if len(specs) > o.maxChanges {
		return output.Errorf(output.ExitUsage, "too_many_changes", "split the plan, or pick changes with --only",
			"%d changes, at most %d per run", len(specs), o.maxChanges)
	}
	for _, s := range specs {
		if s.Kind == "automation.map" && !automationsMapEnabled {
			return errMapNotEnabled()
		}
	}
	ctx := cmd.Context()
	var changes []*change
	for i, s := range specs {
		k := writeKinds[s.Kind]
		if k == nil {
			return output.Usage("unknown change kind %q", s.Kind)
		}
		ch, err := k.plan(ctx, a, s)
		if err != nil {
			return err
		}
		ch.Ref = "chg-" + strconv.Itoa(i+1)
		if i < len(o.refs) {
			ch.Ref = o.refs[i]
		}
		ch.Command, ch.Action, ch.Endpoint, ch.Scope = k.command, k.action, k.ep.String(), k.ep.Scope
		ch.spec, ch.ep = s, k.ep
		if ch.Diff == nil {
			ch.Diff = []diffEntry{}
		}
		ch.Hash = changeHash(ch)
		changes = append(changes, ch)
	}
	ph := planHash(changes)

	if o.planOut != "" {
		if err := savePlan(o.planOut, ph, changes, a.deps.Now()); err != nil {
			return output.Errorf(output.ExitUsage, "plan_out_failed", "check the --plan-out path", "writing the plan: %s", err)
		}
	}
	r := a.renderer(cmd)
	show := func(dry bool) error { return r.Write(planOut(changes, ph, dry, cmd, o.full), nil) }

	var stale []string
	for _, ch := range changes {
		if want, ok := o.fromPlan[ch.Ref]; ok && want != ch.Hash {
			stale = append(stale, ch.Ref)
		}
	}
	if len(stale) > 0 {
		_ = show(true)
		return output.Errorf(output.ExitConfirm, "plan_changed", "make a new plan; live state changed since it was written",
			"live state changed since the plan was made (%s); nothing was sent", strings.Join(stale, ", "))
	}
	if !o.yes {
		if err := show(true); err != nil {
			return err
		}
		return output.Errorf(output.ExitConfirm, "needs_confirmation", "review the plan, then re-run with --yes --expect "+ph,
			"dry run, nothing changed")
	}
	if o.expect == "" && o.fromPlan == nil && a.agent != "" {
		return output.Errorf(output.ExitUsage, "expect_required", "run without --yes first, then pass --expect <plan_hash>",
			"agents must pass --expect <plan_hash> with --yes")
	}
	if o.expect != "" && o.expect != ph {
		_ = show(true)
		return output.Errorf(output.ExitConfirm, "plan_changed", "review the new plan, then re-run with --expect "+ph,
			"live state changed since the dry run (plan_hash %s, expected %s); nothing was sent", ph, o.expect)
	}
	for _, ch := range changes {
		if ch.Action == "delete" && ch.spec.ConfirmName != ch.Name {
			return output.Errorf(output.ExitUsage, "name_mismatch", fmt.Sprintf("pass --confirm-name %q (the exact name)", ch.Name),
				"%s: delete needs --confirm-name with the exact name; nothing was sent", ch.Ref)
		}
	}
	wc, tok, err := a.writeClient()
	if err != nil {
		return err
	}
	for _, ch := range changes {
		if tok.Flow != "env" && !tok.HasScope(ch.Scope) {
			return output.Errorf(output.ExitAuth, "missing_write_scope", "run: s247cli auth login --write",
				"the write login lacks %s, needed by %s; nothing was sent", ch.Scope, ch.Command)
		}
	}
	for _, ch := range changes {
		if err := applyOne(ctx, a, wc, ch, ph); err != nil {
			_ = show(false)
			return err
		}
	}
	return show(false)
}

func applyOne(ctx context.Context, a *app, wc *apiwrite.Client, ch *change, ph string) error {
	k := writeKinds[ch.spec.Kind]
	resp, err := k.send(ctx, wc, ch)
	if err != nil {
		e := output.AsError(writeAPIError(err))
		a.logWrite(ch, ph, "error", e.Code)
		return e
	}
	ch.Applied = true
	id := ch.Target
	if k.newID != nil {
		id = k.newID(resp)
		ch.ResultID = id
	}
	if err := k.verify(ctx, a, ch, id); err != nil {
		a.logWrite(ch, ph, "verify_failed", "verify_failed")
		return err
	}
	ch.Verified = true
	a.logWrite(ch, ph, "ok", "")
	return nil
}

type planView struct {
	DryRun   bool      `json:"dry_run"`
	PlanHash string    `json:"plan_hash"`
	Changes  []*change `json:"changes"`
	Apply    string    `json:"apply,omitempty"`
}

// planOut builds what is printed. plan_hash is computed from the unredacted
// payload before this runs, so leaving the payload out here does not change it.
//
//   - create: only "after" (the new object); no diff, no payload.
//   - update: only "diff", with one entry per changed path (nested maps are
//     walked, so only changed leaves appear); no before, after or payload.
//   - delete: "before" (to recreate the object) and the diff entry.
//
// full prints everything.
func planOut(changes []*change, ph string, dry bool, cmd *cobra.Command, full bool) planView {
	v := planView{DryRun: dry, PlanHash: ph}
	for _, ch := range changes {
		c := *ch
		c.Before, c.After, c.Payload = redact(c.Before), redact(c.After), redact(c.Payload)
		if !full {
			switch c.Action {
			case "create":
				c.Diff, c.Payload = nil, nil
			case "update":
				c.Diff = diffLeaves(c.Before, c.After)
				c.Before, c.After, c.Payload = nil, nil, nil
			case "delete":
				c.Payload = nil
			}
		}
		for i := range c.Diff {
			if secretKey(c.Diff[i].Key) {
				c.Diff[i].Before, c.Diff[i].After = "REDACTED", "REDACTED"
			}
		}
		v.Changes = append(v.Changes, &c)
	}
	if dry {
		v.Apply = "re-run with --yes --expect " + ph
		if cmd != nil && cmd.Name() != "apply" {
			v.Apply = strings.TrimSpace(cmd.CommandPath()) + " ... --yes --expect " + ph
		}
	}
	return v
}

// --- hashing and diffs ---

func changeHash(ch *change) string {
	b, _ := json.Marshal(map[string]any{"endpoint": ch.Endpoint, "target": ch.Target, "payload": ch.Payload, "before": ch.Before})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:12])
}

func planHash(changes []*change) string {
	h := sha256.New()
	for _, ch := range changes {
		h.Write([]byte(ch.Hash + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// generic round-trips v through JSON, so Go ints and slices compare like
// decoded API values.
func generic(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func genericMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out, _ := generic(m).(map[string]any)
	return out
}

// canon renders a JSON value so that 30 and "30" are equal and arrays
// compare as sets.
func canon(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = canon(e)
		}
		sort.Strings(parts)
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = k + "=" + canon(x[k])
		}
		return "{" + strings.Join(parts, ",") + "}"
	default:
		return canon(generic(v))
	}
}

func sameValue(a, b any) bool { return canon(generic(a)) == canon(generic(b)) }

// diffMaps lists keys whose values differ, sorted.
func diffMaps(before, after map[string]any) []diffEntry {
	keys := map[string]bool{}
	for k := range before {
		keys[k] = true
	}
	for k := range after {
		keys[k] = true
	}
	var out []diffEntry
	for k := range keys {
		if !sameValue(before[k], after[k]) {
			out = append(out, diffEntry{Key: k, Before: before[k], After: after[k]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	if out == nil {
		out = []diffEntry{}
	}
	return out
}

// diffLeaves is diffMaps for display: it walks nested maps and returns one
// entry per changed leaf, keyed by its dotted path (a.b.c). Lists and other
// values are compared whole. Unchanged keys are left out.
func diffLeaves(before, after map[string]any) []diffEntry {
	out := []diffEntry{}
	var walk func(prefix string, b, a map[string]any)
	walk = func(prefix string, b, a map[string]any) {
		keys := map[string]bool{}
		for k := range b {
			keys[k] = true
		}
		for k := range a {
			keys[k] = true
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			bv, av := b[k], a[k]
			if sameValue(bv, av) {
				continue
			}
			bm, bok := generic(bv).(map[string]any)
			am, aok := generic(av).(map[string]any)
			if bok && aok {
				walk(prefix+k+".", bm, am)
				continue
			}
			out = append(out, diffEntry{Key: prefix + k, Before: bv, After: av})
		}
	}
	walk("", before, after)
	return out
}

// pick copies the listed keys that are present in m.
func pick(m map[string]any, keys []string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}

// verifyKeys checks that every diff key reads back with its planned value.
func verifyKeys(ch *change, rec map[string]any) error {
	var bad []string
	for _, d := range ch.Diff {
		if !sameValue(d.After, rec[d.Key]) {
			bad = append(bad, d.Key)
		}
	}
	if len(bad) > 0 {
		return output.Errorf(output.ExitAPI, "verify_failed", "check the object in the Site24x7 console; the write log has the details",
			"%s was sent, but reading it back shows different %s", ch.Ref, strings.Join(bad, ", "))
	}
	return nil
}

// --- secrets ---

var secretRe = regexp.MustCompile(`(?i)pass|secret|token|api_?key|credential|private`)

func secretKey(k string) bool { return secretRe.MatchString(k) }

func redact(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range m {
		if secretKey(k) && v != nil && v != "" {
			out[k] = "REDACTED"
			continue
		}
		out[k] = v
	}
	return out
}

// secretsIn lists keys of m that hold a non-empty secret-looking value.
func secretsIn(m map[string]any) []string {
	var out []string
	for k, v := range m {
		if secretKey(k) && v != nil && v != "" && v != false {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// --- reads (read login, GET only) ---

// liveClient is the read client with the response cache off: plans and
// read-backs must see live state, never a cached copy.
func liveClient(a *app) (*api.Client, error) {
	c, err := a.client()
	if err != nil {
		return nil, err
	}
	c.Cache = nil
	return c, nil
}

// getRecord GETs one object as a map.
func getRecord(ctx context.Context, a *app, path, version string) (map[string]any, error) {
	c, err := liveClient(a)
	if err != nil {
		return nil, err
	}
	raw, err := c.GetVersion(ctx, path, nil, version)
	if err != nil {
		return nil, apiError(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("unexpected response from %s: %w", path, err)
	}
	return m, nil
}

// getList GETs a list endpoint as maps.
func getList(ctx context.Context, a *app, path string) ([]map[string]any, error) {
	c, err := liveClient(a)
	if err != nil {
		return nil, err
	}
	raw, err := c.Get(ctx, path, nil)
	if err != nil {
		return nil, apiError(err)
	}
	var l []map[string]any
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, fmt.Errorf("unexpected response from %s: %w", path, err)
	}
	return l, nil
}

// --- input checks ---

var (
	digitsRe = regexp.MustCompile(`^[0-9]{1,30}$`)
	hhmmRe   = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	dateRe   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
)

func checkIDs(what string, ids []string) error {
	for _, id := range ids {
		if !digitsRe.MatchString(id) {
			return output.Usage("%s %q must be a numeric ID", what, id)
		}
	}
	return nil
}

// --- write client, login, log ---

// writeClient returns the apiwrite client on the write login. It never falls
// back to the read login.
func (a *app) writeClient() (*apiwrite.Client, *auth.Token, error) {
	p := a.writeProvider()
	t, _, err := p.Current()
	if err != nil {
		if errors.Is(err, auth.ErrNotLoggedIn) {
			return nil, nil, output.Errorf(output.ExitAuth, "write_login_required", "run: s247cli auth login --write",
				"no write login; nothing was sent")
		}
		return nil, nil, authError(err)
	}
	rc, err := a.apiClient(t) // only for the base URL and user agent
	if err != nil {
		return nil, nil, err
	}
	return &apiwrite.Client{
		BaseURL: rc.BaseURL, HTTP: a.deps.HTTP, UserAgent: rc.UserAgent,
		Token: func(ctx context.Context, force bool) (string, error) {
			tok, err := p.Token(ctx, force)
			if err != nil {
				if rl := rateLimitedError(err); rl != nil {
					return "", rl
				}
				return "", output.Errorf(output.ExitAuth, "write_login_required", "run: s247cli auth login --write", "write login: %s", err)
			}
			return tok.AccessToken, nil
		},
	}, t, nil
}

// writeAPIError maps a write failure; a 401/403 points at the write login.
func writeAPIError(err error) error {
	e := output.AsError(apiError(err))
	if e.Exit == output.ExitAuth && e.Code == codeAuthRejected {
		e.Hint = "run: s247cli auth login --write (check the write login has the needed scope)"
	}
	return e
}

// logWrite appends one JSON line to <config dir>/writes.log. It never logs
// tokens or payloads, only what was done to which object.
func (a *app) logWrite(ch *change, ph, result, code string) {
	rec := map[string]any{
		"time": a.deps.Now().UTC().Format(time.RFC3339), "profile": a.settings.Profile,
		"command": ch.Command, "endpoint": ch.Endpoint, "target": ch.Target, "name": ch.Name,
		"plan_hash": ph, "change_hash": ch.Hash, "result": result,
	}
	if ch.ResultID != "" {
		rec["result_id"] = ch.ResultID
	}
	if code != "" {
		rec["error"] = code
	}
	b, _ := json.Marshal(rec)
	path := filepath.Join(a.settings.ConfigDir, "writes.log")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // path is the user's own config dir
	if err != nil {
		return
	}
	_, _ = f.Write(append(b, '\n'))
	_ = f.Close()
}

// --- plan files ---

type planFile struct {
	Version  int             `json:"version"`
	Created  string          `json:"created"`
	PlanHash string          `json:"plan_hash"`
	Changes  []planFileEntry `json:"changes"`
}

type planFileEntry struct {
	Ref     string    `json:"ref"`
	Command string    `json:"command"`
	Hash    string    `json:"hash"`
	Spec    writeSpec `json:"spec"`
}

func savePlan(path, ph string, changes []*change, now time.Time) error {
	pf := planFile{Version: 1, Created: now.UTC().Format(time.RFC3339), PlanHash: ph}
	for _, ch := range changes {
		pf.Changes = append(pf.Changes, planFileEntry{Ref: ch.Ref, Command: ch.Command, Hash: ch.Hash, Spec: ch.spec})
	}
	b, err := json.MarshalIndent(pf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

func loadPlan(path string) (*planFile, error) {
	b, err := os.ReadFile(path) //nolint:gosec // the user names their own plan file
	if err != nil {
		return nil, err
	}
	var pf planFile
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&pf); err != nil {
		return nil, fmt.Errorf("not a plan file: %w", err)
	}
	if pf.Version != 1 {
		return nil, fmt.Errorf("plan file version %d is not supported", pf.Version)
	}
	return &pf, nil
}

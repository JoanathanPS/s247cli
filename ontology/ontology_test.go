package ontology

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/JoanathanPS/s247cli/internal/dc"
	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/scrub"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
	"github.com/JoanathanPS/s247cli/internal/timeutil"
)

var update = flag.Bool("update", false, "rewrite ossie/site24x7.ossie.yaml")

func load(t *testing.T) *Ontology {
	t.Helper()
	o, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return o
}

func TestLoadAndValidate(t *testing.T) {
	o := load(t)
	for _, err := range o.Validate() {
		t.Error(err)
	}
	if len(o.Concepts()) < 40 || len(o.Metrics()) < 13 || len(o.Enums()) < 10 {
		t.Errorf("ontology looks too small: %d concepts, %d metrics, %d enums", len(o.Concepts()), len(o.Metrics()), len(o.Enums()))
	}
}

// Everything stays draft until a person reviews it.
func TestEverythingIsDraft(t *testing.T) {
	o := load(t)
	o.Each(func(kind string, b *Base, _ any) {
		if b.Certification.Status != CertDraft {
			t.Errorf("%s %s is %q, not draft", kind, b.ID, b.Certification.Status)
		}
	})
}

// --- fixtures ---

func fixtureRoot() string { return filepath.Join("..", "testdata", "fixtures") }

func readFixture(t *testing.T, rel string) any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureRoot(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("fixture %s: %v", rel, err)
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("fixture %s: %v", rel, err)
	}
	return v
}

// pathExists reports whether a mapping path resolves in a JSON document.
// "name[]" is every element of the array at name (or the value itself if it
// is not an array); "*" is every key of an object.
func pathExists(v any, segs []string) bool {
	if len(segs) == 0 {
		return true
	}
	seg := segs[0]
	isArr := strings.HasSuffix(seg, "[]")
	key := strings.TrimSuffix(seg, "[]")
	var cands []any
	if m, ok := v.(map[string]any); ok {
		if key == "*" {
			for _, c := range m {
				cands = append(cands, c)
			}
		} else if c, ok := m[key]; ok {
			cands = append(cands, c)
		}
	}
	for _, c := range cands {
		items := []any{c}
		if isArr {
			if s, ok := c.([]any); ok {
				if len(segs) == 1 {
					return true // key exists as an array, even if empty
				}
				items = s
			}
		}
		for _, it := range items {
			if pathExists(it, segs[1:]) {
				return true
			}
		}
	}
	return false
}

func hasPath(doc any, path string) bool { return pathExists(doc, strings.Split(path, ".")) }

// Every mapped field must exist in the recorded fixture the mapping names,
// or, for a field marked not_recorded, in a docs fixture.
func TestMappedFieldsExistInFixtures(t *testing.T) {
	o := load(t)
	var notRecorded []string
	for _, m := range o.Mappings() {
		var mdoc any
		if m.Fixture != "none" {
			mdoc = readFixture(t, m.Fixture)
		}
		for _, f := range m.Fields {
			switch {
			case f.Fixture != "":
				if !hasPath(readFixture(t, f.Fixture), f.Path) {
					t.Errorf("%s: %s not in %s", m.ID, f.Path, f.Fixture)
				}
				notRecorded = append(notRecorded, m.ID+" "+f.Path)
			case m.Fixture == "none":
				// No fixture exists (real log text); the mapping is flagged
				// not_recorded and its shape comes from testdata/docs notes.
				notRecorded = append(notRecorded, m.ID+" "+f.Path)
			default:
				if !hasPath(mdoc, f.Path) {
					t.Errorf("%s: %s not in %s", m.ID, f.Path, m.Fixture)
				}
				if strings.HasPrefix(m.Fixture, "docs/") {
					notRecorded = append(notRecorded, m.ID+" "+f.Path)
				}
			}
		}
	}
	t.Logf("%d fields have no recorded sample (docs fixture only)", len(notRecorded))
}

// A not_recorded flag must stay honest: once a recorded fixture shows a
// field, the flag has to go.
func TestNotRecordedFlagsAreHonest(t *testing.T) {
	o := load(t)
	for _, m := range o.Mappings() {
		for _, f := range m.Fields {
			if !contains(f.Flags, FlagNotRecorded) {
				continue
			}
			for _, r := range recordedFixtures(t) {
				if hasPath(r.doc, f.Path) && r.sameEndpoint(m) {
					t.Errorf("%s: %s is flagged not_recorded but %s has it", m.ID, f.Path, r.name)
				}
			}
		}
	}
}

type recFixture struct {
	name string
	doc  any
}

func (r recFixture) sameEndpoint(m *Mapping) bool {
	return strings.HasSuffix(r.name, strings.TrimPrefix(m.Fixture, "docs/"))
}

func recordedFixtures(t *testing.T) []recFixture {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(fixtureRoot(), "recorded", "*.json"))
	var out []recFixture
	for _, f := range files {
		name := filepath.Base(f)
		out = append(out, recFixture{name: name, doc: readFixture(t, "recorded/"+name)})
	}
	return out
}

// --- enums match the Go tables ---

func TestEnumsMatchCode(t *testing.T) {
	o := load(t)
	enum := func(id string) *Enum {
		e, _ := o.Element(id).(*Enum)
		if e == nil {
			t.Fatalf("no enum %s", id)
		}
		return e
	}
	atoi := func(s string) int {
		n := 0
		for _, c := range s {
			n = n*10 + int(c-'0')
		}
		return n
	}

	status := enum("monitor_status_code")
	if len(status.Values) != len(site24x7.StatusNames()) {
		t.Errorf("status: %d values in ontology, %d in code", len(status.Values), len(site24x7.StatusNames()))
	}
	for _, v := range status.Values {
		if got := site24x7.StatusName(atoi(v.Code)); got != v.Name {
			t.Errorf("status %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("outage_type_code").Values {
		if got := site24x7.OutageTypeName(atoi(v.Code)); got != v.Name {
			t.Errorf("outage type %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("monitor_state_code").Values {
		if got := site24x7.StateName(atoi(v.Code)); got != v.Name {
			t.Errorf("state %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	periods := enum("report_period_id")
	for _, name := range timeutil.Names() {
		p, err := timeutil.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, v := range periods.Values {
			if v.Name == name && atoi(v.Code) == p.ID {
				found = true
			}
		}
		if !found {
			t.Errorf("period %s (%d) missing or different in ontology", name, p.ID)
		}
	}
	types := map[string]string{}
	for _, v := range enum("monitor_type_code").Values {
		types[v.Code] = v.Label
	}
	for code, label := range site24x7.MonitorTypes {
		if types[code] != label {
			t.Errorf("monitor type %s: ontology %q, code %q", code, types[code], label)
		}
	}
	dcs := map[string]string{}
	for _, v := range enum("data_center_code").Values {
		dcs[v.Code] = v.Label
	}
	for _, d := range dc.All() {
		if dcs[d.Code] != d.Name {
			t.Errorf("dc %s: ontology %q, code %q", d.Code, dcs[d.Code], d.Name)
		}
		if !strings.Contains(enumMeaning(enum("data_center_code"), d.Code), strings.TrimPrefix(d.AccountsURL, "https://")) {
			t.Errorf("dc %s: accounts host %s missing from ontology", d.Code, d.AccountsURL)
		}
	}
	for _, v := range enum("tag_type_code").Values {
		if got := site24x7.TagTypeName(atoi(v.Code)); got != v.Name {
			t.Errorf("tag type %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("threshold_severity_code").Values {
		if got := site24x7.ThresholdSeverityName(atoi(v.Code)); got != v.Name {
			t.Errorf("threshold severity %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("comparison_operator_code").Values {
		if got := site24x7.ThresholdOperatorSymbol(atoi(v.Code)); got != v.Label {
			t.Errorf("comparison operator %s: ontology %q, code %q", v.Code, v.Label, got)
		}
	}
	for _, v := range enum("threshold_profile_type_code").Values {
		if got := site24x7.ThresholdProfileTypeName(atoi(v.Code)); got != v.Name {
			t.Errorf("threshold profile type %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("alert_medium_code").Values {
		if got := site24x7.AlertMediumName(atoi(v.Code)); got != v.Name {
			t.Errorf("alert medium %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("user_role_code").Values {
		if got := site24x7.UserRoleName(atoi(v.Code)); got != v.Name {
			t.Errorf("user role %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	if len(enum("user_role_code").Values) != len(site24x7.UserRoleNames()) {
		t.Error("user roles: ontology and code differ in size")
	}
	for _, v := range enum("product_code").Values {
		if got := site24x7.ProductName(atoi(v.Code)); got != v.Name {
			t.Errorf("product %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("maintenance_type_code").Values {
		if got := site24x7.MaintenanceTypeName(atoi(v.Code)); got != v.Name {
			t.Errorf("maintenance type %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("maintenance_status_code").Values {
		if got := site24x7.MaintenanceStatusName(v.Code); got != v.Name {
			t.Errorf("maintenance status %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	if n := len(enum("automation_action_type_code").Values); n != len(site24x7.ActionTypeCodes()) {
		t.Errorf("action types: %d in ontology, %d in code", n, len(site24x7.ActionTypeCodes()))
	}
	for _, v := range enum("automation_action_type_code").Values {
		if got := site24x7.ActionTypeName(atoi(v.Code)); got != v.Name {
			t.Errorf("action type %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	for _, v := range enum("anomaly_severity_code").Values {
		if got := site24x7.AnomalySeverityName(atoi(v.Code)); got != v.Name {
			t.Errorf("anomaly severity %s: ontology %q, code %q", v.Code, v.Name, got)
		}
	}
	exits := map[string]bool{}
	for _, v := range enum("exit_code").Values {
		exits[v.Code] = true
	}
	for _, c := range []int{output.ExitOK, output.ExitAPI, output.ExitUsage, output.ExitAuth, output.ExitNotFound, output.ExitRetry} {
		if !exits[string(rune('0'+c))] {
			t.Errorf("exit code %d missing", c)
		}
	}
}

func enumMeaning(e *Enum, code string) string {
	for _, v := range e.Values {
		if v.Code == code {
			return v.Meaning
		}
	}
	return ""
}

// --- metrics: the formulas reproduce what the fixtures say ---

func dur(t *testing.T, s any) time.Duration {
	t.Helper()
	str, _ := s.(string)
	d, ok := site24x7.ParseDuration(str)
	if !ok {
		t.Fatalf("cannot parse duration %q", str)
	}
	return d
}

func TestAvailabilityFormulasOnFixtures(t *testing.T) {
	o := load(t)
	pct, _ := o.Element("availability_pct").(*Metric)
	if pct == nil || strings.Join(pct.Formula.Denominator, ",") != "availability_duration,downtime_duration,maintenance_duration" {
		t.Fatalf("availability_pct formula changed: %+v", pct)
	}
	for _, fx := range []string{"recorded/report_alarms.json", "recorded/report_availability.json", "recorded/report_alarm_monitor.json", "docs/report_availability.json", "docs/report_outage.json"} {
		d := readFixture(t, fx).(map[string]any)["data"].(map[string]any)["summary_details"].(map[string]any)
		up, down, maint := dur(t, d["availability_duration"]), dur(t, d["downtime_duration"]), dur(t, d["maintenance_duration"])
		total := up + down + maint
		if total == 0 {
			continue
		}
		want := 100 * float64(up) / float64(total)
		if got, _ := d["availability_percentage"].(float64); math.Abs(got-want) > 0.01 {
			t.Errorf("%s: availability_percentage %v, formula gives %.3f", fx, got, want)
		}
		want = 100 * float64(down) / float64(total)
		if got, _ := d["downtime_percentage"].(float64); math.Abs(got-want) > 0.01 {
			t.Errorf("%s: downtime_percentage %v, formula gives %.3f", fx, got, want)
		}
	}
}

func TestMTTRAndMTBFOnFixtures(t *testing.T) {
	for _, fx := range []string{"recorded/report_alarms.json", "docs/report_availability_summary.json"} {
		d := readFixture(t, fx).(map[string]any)["data"].(map[string]any)["summary_details"].(map[string]any)
		n := d["down_count"].(float64)
		if n == 0 {
			continue
		}
		up, down := dur(t, d["availability_duration"]), dur(t, d["downtime_duration"])
		for name, want := range map[string]time.Duration{"mttr": down / time.Duration(n), "mtbf": up / time.Duration(n)} {
			got := dur(t, d[name])
			if diff := got - want; diff > 2*time.Minute || diff < -2*time.Minute {
				t.Errorf("%s: %s is %s, formula gives %s", fx, name, got, want)
			}
		}
	}
}

// ParseAvailability's monitored time must equal the metric's denominator.
func TestMonitoredDurationMatchesCLI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(fixtureRoot(), "recorded", "report_availability.json"))
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	rep, err := site24x7.ParseAvailability(env.Data)
	if err != nil {
		t.Fatal(err)
	}
	d := readFixture(t, "recorded/report_availability.json").(map[string]any)["data"].(map[string]any)["summary_details"].(map[string]any)
	total := dur(t, d["availability_duration"]) + dur(t, d["downtime_duration"]) + dur(t, d["maintenance_duration"])
	if rep.Summary.Monitored != site24x7.FormatDuration(total) {
		t.Errorf("monitored %q, formula denominator %q", rep.Summary.Monitored, site24x7.FormatDuration(total))
	}
}

// --- hygiene ---

var (
	publicHosts = regexp.MustCompile(`(?i)(site24x7|zoho|zohocloud)\.[a-z.]+$`)
	realTLD     = regexp.MustCompile(`(?i)\.(com|net|org|io|in|eu|cn|jp|ca|uk|ae|sa|au|dev|cloud)$`)
)

func TestNoLeaks(t *testing.T) {
	files, _ := filepath.Glob("*.yaml")
	if len(files) < 8 {
		t.Fatalf("expected the ontology files, found %v", files)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, leak := range scrub.Leaks(b) {
			// Public Site24x7/Zoho hosts and the loopback callback are intended.
			if h, ok := strings.CutPrefix(leak, "host: "); ok && (publicHosts.MatchString(h) || !realTLD.MatchString(h)) {
				continue // lineage ids and JSON paths look like hosts to the scrubber
			}
			if leak == "ipv4: 127.0.0.1" {
				continue
			}
			t.Errorf("%s: %s", f, leak)
		}
	}
}

// --- lookup ---

func TestLookup(t *testing.T) {
	o := load(t)
	for term, want := range map[string]string{
		"availability_pct":         "availability_pct",
		"Availability %":           "availability_pct",
		"summary.availability_pct": "availability_pct",
		"availability_percentage":  "availability_pct",
		"mttr":                     "mttr",
		"uptime":                   "",
		"monitor status":           "monitor_status",
		"resource_id":              "monitor_id",
	} {
		ms := o.Lookup(term)
		if want == "" {
			continue
		}
		if len(ms) == 0 || ms[0].ID != want {
			t.Errorf("Lookup(%q) = %+v, want first %s", term, ms, want)
		}
	}
	if ms := o.Lookup("no such thing"); len(ms) != 0 {
		t.Errorf("unknown term matched: %+v", ms)
	}
	e, v, _ := o.EnumValue("status", "2")
	if e == nil || v.Name != "trouble" {
		t.Errorf("EnumValue(status, 2) = %v %v", e, v)
	}
	e, v, _ = o.EnumValue("period", "50")
	if e == nil || v.Name != "custom" {
		t.Errorf("EnumValue(period, 50) = %v %v", e, v)
	}
	if c, ok := o.Card("availability_pct"); !ok || len(c.Mappings) == 0 || c.Formula == nil || len(c.Lineage) == 0 {
		t.Errorf("availability_pct card incomplete: %+v", c)
	}
}

// --- Ossie export ---

func TestOssieGolden(t *testing.T) {
	o := load(t)
	got, err := o.ExportOssie()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"version: " + OssieVersion, "\nname: site24x7", "\ndatasets:", "\nmetrics:", "vendor_name: s247cli", "\nrelationships:"} {
		if !strings.Contains(string(got), key) {
			t.Errorf("export lacks %q", key)
		}
	}
	golden := filepath.Join("ossie", "site24x7.ossie.yaml")
	if *update {
		if err := os.MkdirAll("ossie", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run: go test ./ontology -run Ossie -update)", err)
	}
	if string(want) != string(got) {
		t.Errorf("ossie/site24x7.ossie.yaml is out of date (run: go test ./ontology -run Ossie -update)")
	}
}

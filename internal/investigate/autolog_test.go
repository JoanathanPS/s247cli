package investigate

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

func logCalls(f *fake) (dates []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if rest, ok := strings.CutPrefix(c, "2.0 /it_automation/log_report?"); ok {
			q, _ := url.ParseQuery(rest)
			dates = append(dates, q.Get("date"))
		}
	}
	return dates
}

func TestLogDays(t *testing.T) {
	loc := time.FixedZone("IST", 5*3600+1800)
	to := time.Date(2026, 12, 9, 0, 30, 0, 0, loc)
	days, capped := logDays(to.Add(-48*time.Hour), to)
	if strings.Join(days, ",") != "2026-12-07,2026-12-08,2026-12-09" || capped {
		t.Errorf("days %v capped %v", days, capped)
	}
	days, capped = logDays(to.Add(-30*24*time.Hour), to)
	if len(days) != maxLogDays || days[len(days)-1] != "2026-12-09" || days[0] != "2026-12-03" || !capped {
		t.Errorf("capped days %v %v", days, capped)
	}
}

// Each day of the window is one call with date=YYYY-MM-DD, and the same
// run returned by two days is kept once.
func TestAutomationRunsSendsDateAndMerges(t *testing.T) {
	f := &fake{routes: map[string]string{"/it_automation/log_report": docData(t, "it_automation_log_report.json")}}
	s := &state{f: newFetcher(f, 2)}
	to := time.Date(2026, 9, 22, 12, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))
	runs, err := s.automationRuns(context.Background(), to.Add(-48*time.Hour), to)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(runs); got != 2 {
		t.Errorf("merged runs %d, want 2 (fixture has 2, repeated on every day)", got)
	}
	got := logCalls(f)
	want := map[string]bool{"2026-09-20": true, "2026-09-21": true, "2026-09-22": true}
	if len(got) != 3 {
		t.Fatalf("dates %v", got)
	}
	for _, d := range got {
		if !want[d] {
			t.Errorf("unexpected date %q in %v", d, got)
		}
	}
}

type dayGetter struct {
	inner *fake
	bad   string
}

func (g dayGetter) Get(ctx context.Context, path string, q url.Values, v string) (json.RawMessage, error) {
	if path == "/it_automation/log_report" && q.Get("date") == g.bad {
		return nil, errors.New("temporary: 500")
	}
	return g.inner.Get(ctx, path, q, v)
}

// One failed day is a gap naming that day; the other days still count.
func TestAutomationRunsDayFailureIsGap(t *testing.T) {
	f := &fake{routes: map[string]string{"/it_automation/log_report": docData(t, "it_automation_log_report.json")}}
	s := &state{f: newFetcher(dayGetter{f, "2026-09-21"}, 2)}
	to := time.Date(2026, 9, 22, 12, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))
	runs, err := s.automationRuns(context.Background(), to.Add(-48*time.Hour), to)
	if err == nil || !strings.Contains(err.Error(), "2026-09-21") {
		t.Errorf("err %v", err)
	}
	if len(runs) != 2 {
		t.Errorf("runs %d", len(runs))
	}
}

// The full report sends date for the activity and automation sections and
// degrades, not fails, when the log cannot be read.
func TestRunSendsLogDate(t *testing.T) {
	f := scenario(t)
	run(t, f, Options{})
	dates := logCalls(f)
	if len(dates) == 0 {
		t.Fatal("no log_report call")
	}
	for _, d := range dates {
		if _, err := time.Parse("2006-01-02", d); err != nil {
			t.Errorf("bad date %q", d)
		}
	}
	f = scenario(t)
	delete(f.routes, "/it_automation/log_report")
	rep := run(t, f, Options{})
	if rep.Sections.Activity == nil || rep.Sections.Activity.Status != StatusPartial || len(rep.Sections.Activity.Errors) == 0 {
		t.Errorf("activity should be partial: %+v", rep.Sections.Activity)
	}
}

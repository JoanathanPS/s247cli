package investigate

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// maxLogDays caps how many calendar days of /it_automation/log_report one
// section reads. The endpoint takes a single mandatory date (yyyy-mm-dd), so
// each day is one call; the most recent days are kept.
const maxLogDays = 7

// logDays lists the calendar days from..to covers, oldest first, in the
// time zone of to. Zone choice: the API reference does not say which zone
// "date" is read in. The account zone is not known here without another
// call, and the run times in the report carry the account's offset, which is
// what the user's own clock (opt.Now) normally matches, so both ends of the
// window are taken in the zone of opt.Now. This is the same rule as
// "automations logs", whose default date is today in local time. If the two
// zones differ, a run near midnight can fall on the neighbouring day; the
// window check on executed_time still decides what is kept.
func logDays(from, to time.Time) (days []string, capped bool) {
	loc := to.Location()
	end := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	start := from.In(loc)
	d := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
	for ; !d.After(end); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format("2006-01-02"))
	}
	if len(days) > maxLogDays {
		days, capped = days[len(days)-maxLogDays:], true
	}
	return days, capped
}

// automationRuns reads the automation log for each day of from..to, merges
// the days and drops repeated runs. A failed day is returned in err (naming
// the days) next to the runs of the days that worked, so callers report a
// gap instead of failing.
func (s *state) automationRuns(ctx context.Context, from, to time.Time) (runs []rec, err error) {
	days, _ := logDays(from, to)
	seen := map[string]bool{}
	var bad []string
	var last error
	for _, day := range days {
		var part []rec
		if e := s.f.get(ctx, "/it_automation/log_report", url.Values{"date": {day}}, v20, &part); e != nil {
			bad = append(bad, day)
			last = e
			continue
		}
		for _, r := range part {
			k := strings.Join([]string{str(r["action_id"]), str(r["executed_time"]), str(r["monitor_name"]), str(r["incident_reason"])}, "|")
			if !seen[k] {
				seen[k] = true
				runs = append(runs, r)
			}
		}
	}
	var msgs []string
	if len(bad) > 0 {
		msgs = append(msgs, fmt.Sprintf("automation log unreadable for %s: %v", strings.Join(bad, ", "), last))
	}
	if len(msgs) > 0 {
		err = fmt.Errorf("%s", strings.Join(msgs, "; "))
	}
	return runs, err
}

package cli

import (
	"encoding/json"
	"regexp"
	"time"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// decodeRecords reads a list response. key "" means the data is an array; a
// key means the data is an object holding the array under that key. An empty
// or null payload is an empty list.
func decodeRecords(raw json.RawMessage, key string) ([]map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []map[string]any{}, nil
	}
	if key == "" {
		var recs []map[string]any
		if err := json.Unmarshal(raw, &recs); err != nil {
			return nil, badResponse(err)
		}
		if recs == nil {
			recs = []map[string]any{}
		}
		return recs, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, badResponse(err)
	}
	return decodeRecords(obj[key], "")
}

// windowPattern matches the APM Insight and RUM time windows: last hour (H),
// 3 hours (H3), 6 hours (H6), half a day (hD) and a day (D).
var windowPattern = regexp.MustCompile(`^(H|H3|H6|hD|D)$`)

// apmWindow returns the time_window path segment. date (YYYY-MM-DD) gives
// the whole day as "SD/dd.mm.yyyy"; otherwise window must be one of the
// named windows (default "H").
func apmWindow(window, date string) (string, error) {
	if date != "" {
		d, err := time.Parse("2006-01-02", date)
		if err != nil {
			return "", output.Usage("bad --date %q: want YYYY-MM-DD", date)
		}
		return "SD/" + d.Format("02.01.2006"), nil
	}
	if window == "" {
		return "H", nil
	}
	if !windowPattern.MatchString(window) {
		return "", output.Usage("bad --window %q: want H (1 hour), H3, H6, hD (12 hours) or D (1 day)", window)
	}
	return window, nil
}

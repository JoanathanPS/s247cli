// Package tzname checks the --tz value of write commands before any request.
//
// The Site24x7 API reference does not list the time zones it accepts (the
// maintenance and on-call sections only say "Time zone", and the examples
// use names like Asia/Calcutta, Asia/Kolkata, Etc/GMT+12 and US/Samoa). The
// list here is therefore the IANA zone database from the Go toolchain; it is
// not verified against the API. Abbreviations are mapped to a canonical name
// (see Abbreviations) and are ambiguous by nature: IST is also Irish and
// Israel time, CST also China and Cuba time.
package tzname

import (
	"sort"
	"strings"
)

// Abbreviations maps common abbreviations to one IANA name each. Every
// target is in Names (a test checks it).
var Abbreviations = map[string]string{
	"IST": "Asia/Kolkata", "UTC": "UTC", "GMT": "GMT", "Z": "UTC",
	"PST": "America/Los_Angeles", "PDT": "America/Los_Angeles",
	"MST": "America/Denver", "MDT": "America/Denver",
	"CST": "America/Chicago", "CDT": "America/Chicago",
	"EST": "America/New_York", "EDT": "America/New_York",
	"CET": "Europe/Berlin", "CEST": "Europe/Berlin",
	"EET": "Europe/Athens", "EEST": "Europe/Athens",
	"BST": "Europe/London", "MSK": "Europe/Moscow",
	"JST": "Asia/Tokyo", "KST": "Asia/Seoul", "SGT": "Asia/Singapore",
	"HKT": "Asia/Hong_Kong", "PKT": "Asia/Karachi", "GST": "Asia/Dubai", "WIB": "Asia/Jakarta",
	"AEST": "Australia/Sydney", "AEDT": "Australia/Sydney",
	"NZST": "Pacific/Auckland", "NZDT": "Pacific/Auckland", "SAST": "Africa/Johannesburg",
}

// Normalize returns the canonical name for s: an abbreviation is mapped,
// anything else must match an IANA name (case-insensitive). The second
// result is the original abbreviation when one was mapped.
func Normalize(s string) (name, abbr string, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", false
	}
	if t, found := Abbreviations[strings.ToUpper(s)]; found {
		return t, strings.ToUpper(s), true
	}
	i := sort.SearchStrings(Names, s)
	if i < len(Names) && Names[i] == s {
		return s, "", true
	}
	for _, n := range Names {
		if strings.EqualFold(n, s) {
			return n, "", true
		}
	}
	return "", "", false
}

// Suggest lists up to max names close to s: substring matches first, then
// the smallest edit distances.
func Suggest(s string, max int) []string {
	q := strings.ToLower(strings.TrimSpace(s))
	if q == "" {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	add := func(n string) {
		if !seen[n] && len(out) < max {
			seen[n] = true
			out = append(out, n)
		}
	}
	if t, ok := Abbreviations[strings.ToUpper(q)]; ok {
		add(t)
	}
	last := q
	if i := strings.LastIndex(q, "/"); i >= 0 {
		last = q[i+1:]
	}
	for _, n := range Names {
		l := strings.ToLower(n)
		if strings.Contains(l, q) || (last != "" && strings.Contains(l, last)) {
			add(n)
		}
	}
	type cand struct {
		n string
		d int
	}
	var cs []cand
	for _, n := range Names {
		if !seen[n] {
			cs = append(cs, cand{n, editDistance(q, strings.ToLower(n))})
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].d < cs[j].d })
	for _, c := range cs {
		if c.d > 3 {
			break
		}
		add(c.n)
	}
	return out
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

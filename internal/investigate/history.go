package investigate

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

// span is one outage with parsed times.
type span struct {
	o          site24x7.Outage
	start, end time.Time
}

func (s span) dur() time.Duration { return s.end.Sub(s.start) }

// spans parses outages; an outage without an end is ongoing until end.
func spans(os []site24x7.Outage, end time.Time, maintenance bool) []span {
	var out []span
	for _, o := range os {
		if (o.Type == "maintenance") != maintenance {
			continue
		}
		st, ok := parseTime(o.Start)
		if !ok {
			continue
		}
		en, ok := parseTime(o.End)
		if !ok || en.Before(st) {
			en = end
		}
		out = append(out, span{o: o, start: st, end: en})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].start.Before(out[j].start) })
	return out
}

// Flap gap and the window in which related outages count as simultaneous.
const (
	flapGap      = 10 * time.Minute
	sameMoment   = 5 * time.Minute
	upstreamLead = 30 * time.Minute
	// startNear: a related outage counts as overlapping one of the target's
	// only if it started this close to the target outage's start.
	startNear = 10 * time.Minute
)

// history builds section 2.
func (s *state) history(ctx context.Context, deps *Dependencies) *History {
	h := &History{Outages: []Outage{}, Related: []RelatedHistory{}, ProbableCauses: []Cause{}}
	raw, err := s.outagesOf(ctx, s.tgt.ID)
	if err != nil {
		h.fail(err)
		h.Status = StatusFailed
		return h
	}
	own := spans(raw, s.opt.Now, false)
	h.Patterns = patterns(own, len(spans(raw, s.opt.Now, true)))
	for i := len(own) - 1; i >= 0; i-- { // newest first
		if len(h.Outages) == s.opt.ListLimit {
			h.Truncated = true
			break
		}
		o := own[i].o
		// Our own duration text, so "1 day" reads the same everywhere (the
		// API writes "1 days").
		dur := fmtDur(own[i].dur())
		if dur == "" {
			dur = o.Duration
		}
		h.Outages = append(h.Outages, Outage{Type: o.Type, Start: o.Start, End: o.End, Duration: dur, Reason: o.Reason})
	}

	// The incident outage: the one containing (or last starting before) "at".
	var inc *span
	for i := range own {
		if !own[i].start.After(s.at) {
			inc = &own[i]
		}
	}
	if inc != nil {
		c := *inc
		s.inc = &c
	}

	// Related monitors' outages: relevant ones (upstream first), then peers.
	var rel []Related
	if deps != nil {
		seen := map[string]bool{}
		for _, r := range append(append([]Related{}, deps.Relevant...), deps.Peers...) {
			if !seen[r.ID] {
				seen[r.ID] = true
				rel = append(rel, r)
			}
		}
	}
	h.RelatedTotal = len(rel)
	if len(rel) > s.opt.MaxRelated {
		rel = rel[:s.opt.MaxRelated]
	}
	h.RelatedChecked = len(rel)
	results := make([]RelatedHistory, len(rel))
	relSpans := make([][]span, len(rel))
	var wg sync.WaitGroup
	for i, r := range rel {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rh := RelatedHistory{ID: r.ID, Name: r.Name, Edge: r.Edge}
			os, err := s.outagesOf(ctx, r.ID)
			if err != nil {
				rh.Error = errText(err)
				results[i] = rh
				return
			}
			sp := spans(os, s.opt.Now, false)
			var total time.Duration
			for _, x := range sp {
				total += x.dur()
			}
			rh.Outages, rh.Downtime = len(sp), fmtDur(total)
			for _, a := range own {
				for _, b := range sp {
					if absDur(b.start.Sub(a.start)) <= startNear {
						rh.Overlap++
						break
					}
				}
			}
			results[i], relSpans[i] = rh, sp
		}()
	}
	wg.Wait()
	for _, rh := range results {
		if rh.Error != "" {
			h.Errors = append(h.Errors, "outages of "+rh.ID+": "+rh.Error)
		}
		if rh.Outages > 0 || rh.Error != "" {
			h.Related = append(h.Related, rh)
		}
	}
	sort.SliceStable(h.Related, func(i, j int) bool { return h.Related[i].Overlap > h.Related[j].Overlap })

	if inc != nil {
		h.ProbableCauses = causes(*inc, rel, relSpans)
	}
	h.finish()
	return h
}

// patterns summarises the target's own (non-maintenance) outages.
func patterns(own []span, maint int) Patterns {
	p := Patterns{Outages: len(own), Maintenance: maint}
	if len(own) == 0 {
		return p
	}
	var total, longest time.Duration
	p.ByWeekday, p.ByHour = map[string]int{}, map[string]int{}
	slot := map[string]int{}
	reasons := map[string]int{}
	for i, x := range own {
		d := x.dur()
		total += d
		if d > longest {
			longest = d
		}
		p.ByWeekday[x.start.Weekday().String()[:3]]++
		p.ByHour[fmt.Sprintf("%02d", x.start.Hour())]++
		slot[fmt.Sprintf("%s %02d:00", x.start.Weekday().String()[:3], x.start.Hour())]++
		if i > 0 && x.start.Sub(own[i-1].end) < flapGap {
			p.Flaps++
		}
		if c := reasonClass(x.o.Reason); c != "" {
			reasons[c]++
		}
	}
	p.Downtime, p.Longest = fmtDur(total), fmtDur(longest)
	p.MTTR = fmtDur(total / time.Duration(len(own)))
	if len(own) >= 3 {
		best, n := "", 0
		for k, v := range slot {
			if v > n || (v == n && k < best) {
				best, n = k, v
			}
		}
		if n >= 3 && n*2 >= len(own) {
			p.Recurring = fmt.Sprintf("%s (%d of %d outages)", best, n, len(own))
		}
	}
	for k := range reasons {
		p.TopReasons = append(p.TopReasons, k)
	}
	sort.Slice(p.TopReasons, func(i, j int) bool {
		a, b := p.TopReasons[i], p.TopReasons[j]
		if reasons[a] != reasons[b] {
			return reasons[a] > reasons[b]
		}
		return a < b
	})
	p.TimezoneNote = "weekday and hour are in the time zone of the outage report"
	return p
}

// reasonRules map outage reason text to a cause class. Order matters.
var reasonRules = []struct {
	class, cause string
	words        []string
}{
	{"dns", "DNS resolution failed", []string{"dns", "unknown host", "nxdomain", "could not resolve"}},
	{"ssl", "SSL/TLS certificate or handshake problem", []string{"ssl", "certificate", "tls", "handshake"}},
	{"timeout", "the target did not respond in time", []string{"timed out", "timeout", "time out", "did not respond", "not responding", "no response"}},
	{"connection", "the target refused or dropped the connection", []string{"unable to connect", "connection refused", "connection reset", "no route", "unreachable"}},
	{"http_5xx", "the server returned an error (5xx)", []string{"500", "502", "503", "504", "internal server error", "bad gateway", "service unavailable", "gateway timeout"}},
	{"http_4xx", "the URL returned a client error (4xx)", []string{"404", "403", "401", "not found", "forbidden"}},
	{"content", "the page content check failed", []string{"keyword", "content"}},
	{"agent", "the monitoring agent stopped sending data", []string{"agent", "no data", "not received"}},
}

func reasonClass(reason string) string {
	r := strings.ToLower(reason)
	for _, rule := range reasonRules {
		for _, w := range rule.words {
			if strings.Contains(r, w) {
				return rule.class
			}
		}
	}
	return ""
}

// causes ranks probable root causes for the incident outage.
func causes(inc span, rel []Related, relSpans [][]span) []Cause {
	out := []Cause{}
	var simultaneous []string
	for i, r := range rel {
		for _, b := range relSpans[i] {
			overlaps := b.start.Before(inc.end) && inc.start.Before(b.end)
			lead := inc.start.Sub(b.start)
			switch {
			case (r.Edge == "depends_on" || r.Edge == "group_dependency") && overlaps && lead >= 0 && lead <= upstreamLead:
				out = append(out, Cause{
					Cause:      fmt.Sprintf("upstream monitor %s was down first", label(r)),
					Confidence: "likely",
					Evidence:   []string{fmt.Sprintf("%s went %s at %s, %s before this outage at %s", label(r), b.o.Type, b.o.Start, fmtDur(lead), inc.o.Start)},
				})
			case overlaps && absDur(lead) <= sameMoment:
				simultaneous = append(simultaneous, label(r))
			}
			if overlaps {
				break
			}
		}
	}
	if len(simultaneous) >= 2 {
		out = append(out, Cause{
			Cause:      fmt.Sprintf("a shared cause: %d related monitors went down within %s", len(simultaneous), fmtDur(sameMoment)),
			Confidence: "possible",
			Evidence:   simultaneous,
		})
	}
	if c := reasonClass(inc.o.Reason); c != "" {
		for _, rule := range reasonRules {
			if rule.class == c {
				out = append(out, Cause{Cause: rule.cause, Confidence: "possible", Evidence: []string{"outage reason: " + inc.o.Reason}})
			}
		}
	}
	return out
}

func label(r Related) string {
	if r.Name != "" {
		return r.Name
	}
	return r.ID
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

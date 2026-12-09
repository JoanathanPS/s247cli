package investigate

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Plural writes "1 outage", "2 outages".
func Plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func plural(n int, word string) string { return Plural(n, word) }

// ongoingSlack: an outage ending this close to now is treated as open.
// Inferred, not documented: the outage report has no "open" flag, and live
// (IN, 2026-12-09) an outage still in progress came back with end_time equal
// to the report's end_date. 15 minutes allows for clock skew and slow polls.
// Ontology term: open_outage.
const ongoingSlack = 15 * time.Minute

// reasonCauses are the conclusion texts for outage reason classes.
var reasonCauses = map[string]string{
	"dns":        "DNS resolution failing",
	"ssl":        "TLS certificate or handshake failing",
	"timeout":    "site not responding",
	"connection": "site refusing or dropping connections",
	"http_5xx":   "server returning errors (5xx)",
	"http_4xx":   "URL returning a client error (4xx)",
	"content":    "page content check failing",
	"agent":      "monitoring agent not sending data",
}

// hostChecks summarises same-host monitors of one type: "DNS for x is up".
type hostCheck struct {
	label    string // "DNS", "SSL certificate", "domain registration"
	up, down []string
}

func (h hostCheck) fact(host string) string {
	switch {
	case len(h.down) > 0:
		return fmt.Sprintf("%s for %s is down (%s)", h.label, host, strings.Join(h.down, ", "))
	default:
		return fmt.Sprintf("%s for %s is up", h.label, host)
	}
}

var hostLabels = map[string]string{"DNS": "DNS", "SSL_CERT": "SSL certificate", "DOMAINEXPIRY": "domain registration"}

// conclude turns the evidence of all sections into ranked probable causes
// and a one-line conclusion. Every cause is inferred by rules; none comes
// from Site24x7. Rules, in order:
//  1. an upstream dependency went down first (from history): likely;
//  2. a DNS, SSL certificate or domain check of the same host is down;
//  3. the target is down from only some locations: regional;
//  4. the outage reason text (timeout, 5xx, ...), backed by the facts
//     "down from all locations", "DNS is up" and "no change before it";
//  5. a Site24x7 change to the monitor or its profiles before the incident.
func (s *state) conclude(ctx context.Context, rep *Report, deps *Dependencies) {
	h := rep.Sections.History
	if h == nil {
		return
	}
	for i := range h.ProbableCauses {
		h.ProbableCauses[i].Inferred = true
	}
	var facts []string

	// Locations, only while the incident is still going on: the target is
	// not up now and its outage has no end, or (as the live API reports an
	// open outage) ends at the report end.
	ongoing := s.inc != nil && notUp[s.tgt.Status] && !s.inc.end.Before(s.opt.Now.Add(-ongoingSlack))
	var locs *Locations
	if ongoing {
		if sm, err := s.statusMap(ctx); err == nil {
			l := &Locations{}
			for _, x := range sm[s.tgt.ID].Locations {
				if x.Status == "" {
					continue
				}
				l.Total++
				if notUp[x.Status] {
					l.Down++
					l.Names = append(l.Names, x.Name)
				}
			}
			if l.Total > 0 {
				locs = l
				h.Locations = l
			}
		}
	}
	regional := false
	if locs != nil {
		switch {
		case locs.Down == locs.Total:
			facts = append(facts, fmt.Sprintf("down from all %s", plural(locs.Total, "location")))
		case locs.Down > 0:
			regional = true
			facts = append(facts, fmt.Sprintf("down from %d of %s (%s)", locs.Down, plural(locs.Total, "location"), strings.Join(locs.Names, ", ")))
		}
	}

	// Same-host checks.
	checks := map[string]*hostCheck{}
	if deps != nil {
		for _, r := range deps.Relevant {
			lbl, ok := hostLabels[r.Type]
			if !ok || r.Edge != "same_host" {
				continue
			}
			c := checks[r.Type]
			if c == nil {
				c = &hostCheck{label: lbl}
				checks[r.Type] = c
			}
			switch {
			case notUp[r.Status]:
				c.down = append(c.down, label(r))
			case r.Status == "up":
				c.up = append(c.up, label(r))
			}
		}
	}
	host := orDash(s.host)
	var hostDown []string // types with a failing check
	for _, typ := range []string{"DNS", "SSL_CERT", "DOMAINEXPIRY"} {
		c := checks[typ]
		if c == nil || len(c.up)+len(c.down) == 0 {
			continue
		}
		facts = append(facts, c.fact(host))
		if len(c.down) > 0 {
			hostDown = append(hostDown, typ)
		}
	}

	// Changes before the incident.
	if a := rep.Sections.Activity; a != nil {
		switch {
		case a.ChangesBefore < 0:
			facts = append(facts, "Site24x7 changes unknown (audit log unreadable)")
		case a.ChangesBefore == 0:
			facts = append(facts, "no Site24x7 changes before it")
		default:
			facts = append(facts, fmt.Sprintf("%s in Site24x7 before it (closest %s)", plural(a.ChangesBefore, "change"), a.Closest.When))
		}
	}

	var reason, class string
	if s.inc != nil {
		reason = strings.TrimSpace(s.inc.o.Reason)
		class = reasonClass(reason)
	}

	var top *Cause
	add := func(c Cause) {
		c.Inferred = true
		h.ProbableCauses = append(h.ProbableCauses, c)
	}
	// Rule 2: a failing check of the same host.
	for _, typ := range hostDown {
		c := checks[typ]
		text := map[string]string{"DNS": "DNS for " + host + " failing", "SSL_CERT": "SSL certificate of " + host + " failing",
			"DOMAINEXPIRY": "domain registration of " + host + " failing"}[typ]
		add(Cause{Cause: text, Confidence: "likely", Evidence: append([]string{c.fact(host)}, withReason(nil, reason)...)})
	}
	// Rule 3: regional.
	if regional {
		add(Cause{Cause: "regional network problem, not the site itself", Confidence: "possible", Evidence: withReason(facts, reason)})
	}
	// Rule 4: the reason text, backed by the other facts.
	if text, ok := reasonCauses[class]; ok && !regional {
		conf := "possible"
		allDown := locs != nil && locs.Down == locs.Total
		dnsUp := checks["DNS"] != nil && len(checks["DNS"].down) == 0 && len(checks["DNS"].up) > 0
		noChange := rep.Sections.Activity != nil && rep.Sections.Activity.ChangesBefore == 0
		if allDown && (dnsUp || class == "dns") && noChange {
			conf = "likely"
		}
		add(Cause{Cause: text, Confidence: conf, Evidence: withReason(facts, reason)})
	}
	// Drop the bare reason-class cause history added; rules 3 and 4 replace it.
	out := h.ProbableCauses[:0]
	for _, c := range h.ProbableCauses {
		if len(c.Evidence) == 1 && strings.HasPrefix(c.Evidence[0], "outage reason: ") && c.Confidence == "possible" {
			if _, ok := reasonCauses[class]; ok {
				continue // rule 3 or 4 carries the reason with more evidence
			}
		}
		out = append(out, c)
	}
	h.ProbableCauses = out
	sortCauses(h.ProbableCauses)

	if len(h.ProbableCauses) > 0 {
		top = &h.ProbableCauses[0]
		ev := top.Evidence
		// The one-liner uses the facts, not the raw reason (shown below it).
		var short []string
		for _, e := range ev {
			if !strings.HasPrefix(e, "outage reason: ") {
				short = append(short, e)
			}
		}
		text := top.Cause
		if len(short) > 0 {
			text += ": " + strings.Join(short, ", ")
		}
		rep.Conclusion = &Conclusion{Text: text, Confidence: top.Confidence, Inferred: true, Evidence: ev}
	}
}

func withReason(facts []string, reason string) []string {
	out := append([]string{}, facts...)
	if reason != "" {
		out = append(out, "outage reason: "+reason)
	}
	return out
}

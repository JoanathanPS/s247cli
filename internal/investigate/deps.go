package investigate

import (
	"context"
	"net/url"
	"sort"
	"strings"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

// notUp are current statuses that count a related monitor as affected.
var notUp = map[string]bool{"down": true, "critical": true, "trouble": true}

// Statuses set when /current_status has no entry for a monitor.
const (
	statusSuspended = "suspended"
	statusNotPolled = "not_polled"
)

// statusLegend explains statuses that are not poll results.
var statusLegend = map[string]string{
	statusSuspended: "the monitor is suspended: Site24x7 does not poll it, so it has no status",
	statusNotPolled: "no current status: the monitor has not been polled yet, or the status API left it out",
}

// hostTypes are monitor types that check a piece of the target's name or
// certificate rather than the site itself.
var hostTypes = map[string]string{
	"DNS":          "DNS records of %s: if they fail, the site cannot be reached by name",
	"SSL_CERT":     "TLS certificate of %s: an expired or invalid certificate breaks HTTPS",
	"DOMAINEXPIRY": "registration of %s: an expired domain stops resolving",
}

// dependencies builds section 1 from configured alert suppression
// (dependency_resource_ids, in both directions), monitors that check the
// same host or domain, and group membership.
func (s *state) dependencies(ctx context.Context) *Dependencies {
	d := &Dependencies{Upstream: []Related{}, Downstream: []Related{}, Relevant: []Related{}, Peers: []Related{}, Affected: []Related{}, PeersByType: map[string]int{}}
	id := s.tgt.ID
	byID := s.monitorByID(ctx)
	if _, err := s.monitorList(ctx); err != nil {
		d.fail(err)
	}
	statuses, err := s.statusMap(ctx)
	if err != nil {
		d.fail(err)
	}
	mk := func(mid, edge, via string) Related {
		r := Related{ID: mid, Edge: edge, Via: via}
		m, known := byID[mid]
		if known {
			mon := site24x7.MonitorFrom(m)
			r.Name, r.Type = mon.Name, mon.Type
		}
		if st, ok := statuses[mid]; ok && st.Status != "" {
			r.Status = st.Status
			if r.Name == "" {
				r.Name, r.Type = st.Name, st.Type
			}
		} else if known && site24x7.MonitorFrom(m).State == "suspended" {
			r.Status = statusSuspended
		} else {
			r.Status = statusNotPolled
		}
		return r
	}

	// Upstream: what the target depends on.
	seen := map[string]bool{id: true}
	for _, up := range strs(s.target["dependency_resource_ids"]) {
		if !seen[up] {
			seen[up] = true
			r := mk(up, "depends_on", "")
			r.Why = "configured dependency: this monitor's alerts are suppressed while it is down"
			d.Upstream = append(d.Upstream, r)
		}
	}
	// Downstream: monitors whose dependency list names the target.
	for mid, m := range byID {
		if seen[mid] {
			continue
		}
		for _, dep := range strs(m["dependency_resource_ids"]) {
			if dep == id {
				seen[mid] = true
				r := mk(mid, "dependent", "")
				r.Why = "depends on this monitor: its alerts are suppressed while this one is down"
				d.Downstream = append(d.Downstream, r)
				break
			}
		}
	}

	// Same host or domain, anywhere in the account.
	host := hostOf(s.target)
	s.host = host
	if host != "" {
		dom := domainOf(host)
		for mid, m := range byID {
			if seen[mid] {
				continue
			}
			h := hostOf(m)
			if h == "" {
				continue
			}
			typ := str(m["type"])
			var why string
			switch tmpl, ok := hostTypes[typ]; {
			case ok && (h == host || domainOf(h) == dom):
				why = strings.ReplaceAll(tmpl, "%s", h)
			case h == host:
				why = "checks the same host " + host + ": shows whether the host or only this check fails"
			}
			if why == "" {
				continue
			}
			r := mk(mid, "same_host", "")
			r.Why = why
			d.Relevant = append(d.Relevant, r)
		}
	}

	// Groups: every peer (JSON keeps them all) and group-level dependencies.
	myGroups := set(strs(s.target["monitor_groups"]))
	groups, err := s.groupList(ctx)
	if err != nil {
		d.fail(err)
	}
	peerSeen := map[string]bool{id: true}
	for _, g := range groups {
		gid := str(g["group_id"])
		members := strs(g["monitors"])
		in := myGroups[gid] || contains(members, id)
		if !in {
			continue
		}
		name := str(g["display_name"])
		d.Groups = append(d.Groups, name)
		for _, up := range strs(g["dependency_resource_ids"]) {
			if !seen[up] {
				seen[up] = true
				r := mk(up, "group_dependency", name)
				r.Why = "dependency of group " + name + ": alerts of the group's monitors are suppressed while it is down"
				d.Upstream = append(d.Upstream, r)
			}
		}
		for _, m := range members {
			if !peerSeen[m] {
				peerSeen[m] = true
				r := mk(m, "same_group", name)
				d.Peers = append(d.Peers, r)
				d.PeersByType[orDash(r.Type)]++
			}
		}
	}
	d.Relevant = append(append(append([]Related{}, d.Upstream...), d.Downstream...), d.Relevant...)
	for _, l := range [][]Related{d.Upstream, d.Downstream, d.Relevant, d.Peers} {
		sortRelated(l)
	}
	affected := map[string]bool{}
	for _, l := range [][]Related{d.Relevant, d.Peers} {
		for _, r := range l {
			if notUp[r.Status] && !affected[r.ID] {
				affected[r.ID] = true
				d.Affected = append(d.Affected, r)
			}
		}
	}
	for _, l := range [][]Related{d.Relevant, d.Peers} {
		for _, r := range l {
			if txt, ok := statusLegend[r.Status]; ok {
				if d.StatusLegend == nil {
					d.StatusLegend = map[string]string{}
				}
				d.StatusLegend[r.Status] = txt
			}
		}
	}
	sort.Strings(d.Groups)
	d.finish()
	return d
}

// hostOf returns the host a monitor checks, from its URL or domain fields.
func hostOf(m rec) string {
	for _, k := range []string{"website", "url", "domain_name", "host_name", "hostname"} {
		v := strings.TrimSpace(str(m[k]))
		if v == "" {
			continue
		}
		if strings.Contains(v, "://") {
			if u, err := url.Parse(v); err == nil && u.Hostname() != "" {
				return strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
			}
			continue
		}
		v, _, _ = strings.Cut(v, "/")
		v, _, _ = strings.Cut(v, ":")
		return strings.ToLower(strings.TrimSuffix(v, "."))
	}
	return ""
}

// twoLevel are public suffixes with two labels, common enough to matter.
var twoLevel = map[string]bool{"co.uk": true, "org.uk": true, "ac.uk": true, "co.in": true, "net.in": true, "org.in": true,
	"ac.in": true, "gov.in": true, "com.au": true, "net.au": true, "co.jp": true, "co.nz": true, "com.br": true, "com.cn": true, "co.za": true}

// domainOf returns the registrable domain of host (naively: last two
// labels, three for the suffixes above).
func domainOf(host string) string {
	parts := strings.Split(host, ".")
	n := 2
	if len(parts) >= 3 && twoLevel[strings.Join(parts[len(parts)-2:], ".")] {
		n = 3
	}
	if len(parts) <= n {
		return host
	}
	return strings.Join(parts[len(parts)-n:], ".")
}

func sortRelated(l []Related) {
	sort.Slice(l, func(i, j int) bool {
		if notUp[l[i].Status] != notUp[l[j].Status] {
			return notUp[l[i].Status]
		}
		if l[i].Name != l[j].Name {
			return l[i].Name < l[j].Name
		}
		return l[i].ID < l[j].ID
	})
}

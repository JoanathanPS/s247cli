package investigate

import (
	"context"
	"sort"
)

// notUp are current statuses that count a related monitor as affected.
var notUp = map[string]bool{"down": true, "critical": true, "trouble": true}

// dependencies builds section 1 from configured alert suppression
// (dependency_resource_ids, in both directions) and group membership.
func (s *state) dependencies(ctx context.Context) *Dependencies {
	d := &Dependencies{Upstream: []Related{}, Downstream: []Related{}, Peers: []Related{}, Affected: []Related{}}
	id := s.tgt.ID
	byID := s.monitorByID(ctx)
	if _, err := s.monitorList(ctx); err != nil {
		d.fail(err)
	}
	statuses, err := s.statusMap(ctx)
	if err != nil {
		d.fail(err)
	}
	seen := map[string]bool{id: true}
	mk := func(mid, edge, via string) Related {
		r := Related{ID: mid, Edge: edge, Via: via}
		if m, ok := byID[mid]; ok {
			r.Name, r.Type = str(m["display_name"]), str(m["type"])
		}
		if st, ok := statuses[mid]; ok {
			r.Status = st.Status
			if r.Name == "" {
				r.Name, r.Type = st.Name, st.Type
			}
		}
		return r
	}

	// Upstream: what the target depends on.
	for _, up := range strs(s.target["dependency_resource_ids"]) {
		if !seen[up] {
			seen[up] = true
			d.Upstream = append(d.Upstream, mk(up, "depends_on", ""))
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
				d.Downstream = append(d.Downstream, mk(mid, "dependent", ""))
				break
			}
		}
	}

	// Groups: peers, and group-level dependencies.
	myGroups := set(strs(s.target["monitor_groups"]))
	groups, err := s.groupList(ctx)
	if err != nil {
		d.fail(err)
	}
	for _, g := range groups {
		gid := str(g["group_id"])
		members := strs(g["monitors"])
		in := myGroups[gid]
		for _, m := range members {
			if m == id {
				in = true
			}
		}
		if !in {
			continue
		}
		name := str(g["display_name"])
		d.Groups = append(d.Groups, name)
		for _, up := range strs(g["dependency_resource_ids"]) {
			if !seen[up] {
				seen[up] = true
				d.Upstream = append(d.Upstream, mk(up, "group_dependency", name))
			}
		}
		for _, m := range members {
			if !seen[m] {
				seen[m] = true
				d.Peers = append(d.Peers, mk(m, "same_group", name))
			}
		}
	}
	for _, l := range [][]Related{d.Upstream, d.Downstream, d.Peers} {
		sortRelated(l)
		for _, r := range l {
			if notUp[r.Status] {
				d.Affected = append(d.Affected, r)
			}
		}
	}
	sort.Strings(d.Groups)
	d.PeersTotal, d.DownstreamTotal = len(d.Peers), len(d.Downstream)
	if n := s.opt.ListLimit; n > 0 {
		if len(d.Peers) > n {
			d.Peers = d.Peers[:n]
		}
		if len(d.Downstream) > n {
			d.Downstream = d.Downstream[:n]
		}
	}
	d.finish()
	return d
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

package investigate

// Slim returns a copy of the report for JSON and YAML output with the
// duplicates removed. Sections are copied, so the original keeps the full
// data for the table and Markdown renderers.
//
// Unless full is set, the group peer list is dropped (peers_by_type keeps the
// counts), and a monitor that is already listed in dependencies.relevant is
// referenced by ID only in dependencies.affected and history.related.
func Slim(rep *Report, full bool) *Report {
	if full || rep == nil {
		return rep
	}
	out := *rep
	relevant := map[string]bool{}
	if d := rep.Sections.Dependencies; d != nil {
		for _, r := range d.Relevant {
			relevant[r.ID] = true
		}
		c := *d
		c.Peers = nil
		c.Affected = make([]Related, 0, len(d.Affected))
		for _, r := range d.Affected {
			if relevant[r.ID] {
				r = Related{ID: r.ID, Status: r.Status, Edge: r.Edge}
			}
			c.Affected = append(c.Affected, r)
		}
		out.Sections.Dependencies = &c
	}
	if h := rep.Sections.History; h != nil {
		c := *h
		c.Related = make([]RelatedHistory, 0, len(h.Related))
		for _, r := range h.Related {
			if relevant[r.ID] {
				r.Name = ""
			}
			c.Related = append(c.Related, r)
		}
		out.Sections.History = &c
	}
	return &out
}

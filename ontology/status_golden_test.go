package ontology

import (
	"encoding/json"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

// TestStatusTableGolden pins the monitor status table: the Go table and what
// "explain status" and "explain status <code>" print for it. Update with
// go test ./ontology -run Golden -update.
func TestStatusTableGolden(t *testing.T) {
	o := load(t)
	type row struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	var goTable []row
	codes := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	var values []any
	for _, c := range codes {
		n := 0
		for _, ch := range c {
			n = n*10 + int(ch-'0')
		}
		if name := site24x7.StatusName(n); len(name) < 8 || name[:8] != "unknown(" {
			goTable = append(goTable, row{c, name})
		}
		e, v, also := o.EnumValue("status", c)
		if v == nil {
			values = append(values, map[string]any{"code": c, "explain": nil})
			continue
		}
		values = append(values, map[string]any{"code": c, "enum": e.ID, "name": v.Name, "label": v.Label, "also": also})
	}
	card, ok := o.Card("monitor_status")
	if !ok {
		t.Fatal("no monitor_status card")
	}
	got, err := json.MarshalIndent(map[string]any{"go_table": goTable, "explain_status_values": values, "explain_status": card}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "status_table.golden.json", append(got, '\n'))
}

package cli

import (
	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const groupViewShape = `{"id","name","description","status","monitors":[{"id","name","type","status"}],"subgroups":[...]}`

func newGroupViewCmd(a *app) *cobra.Command {
	var full bool
	cmd := &cobra.Command{
		Use:   "view <group_id>",
		Short: "Show a monitor group as a tree with live status",
		Long: `Show one monitor group as a tree: its status, its monitors with their status, and
its subgroups, down every level.

Output (JSON):
  {"data":` + groupViewShape + `}
"status" is the group's or monitor's status (up, down, trouble, ...). Unlike
"groups get", which lists monitor IDs, this view has names, types and status.
In -o table the tree is flattened to one row per group and per monitor, with a
"path" column of the group names.

--full returns the API's record unchanged. Exit code 4 if the group does not exist.`,
		Example: `  s247cli monitors groups view 165519000011756001
  s247cli monitors groups view 165519000011756001 -o table`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkID("group_id", args[0]); err != nil {
				return err
			}
			raw, err := a.getV(cmd.Context(), "/monitor_group_view/"+args[0], nil, "2.0")
			if err != nil {
				return err
			}
			rec, err := decodeRecord(raw)
			if err != nil {
				return err
			}
			r := a.renderer(cmd)
			if full {
				return r.Write(rec, nil)
			}
			v := site24x7.GroupViewFrom(rec)
			if r.Format == output.Table {
				return r.Write(v.Flatten(), nil, site24x7.GroupViewColumns...)
			}
			return r.Write(v, nil)
		},
	}
	cmd.Flags().BoolVar(&full, "full", false, "print the API's record unchanged")
	return apiDoc(cmd, scopeAdmin, "2.0", `{"data":`+groupViewShape+`}; --full: the API record`, "GET /monitor_group_view/{id}")
}

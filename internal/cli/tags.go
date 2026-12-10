package cli

import (
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

const tagShape = `{"id","name","value","type"}`

func newTagsCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tags",
		Aliases: []string{"tag"},
		Short:   "List tags and the monitors they are on",
		Long: `Tags label monitors. A tag has a name, an optional value and a type
(user defined, or system generated for AWS).

API: GET /tags, /tags/{id}, /tags/{id}/monitors (scope Site24x7.Admin.Read).`,
		Example: `  s247cli tags list
  s247cli tags get 113770000041271035
  s247cli tags monitors 113770000041271035`,
	}
	cmd.AddCommand(newTagsListCmd(a), newTagsGetCmd(a), newTagsMonitorsCmd(a))
	return cmd
}

func newTagsListCmd(a *app) *cobra.Command {
	var name, ttype string
	return listCmd[site24x7.Tag]{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List tags",
		Long: `List tags.

Output (JSON):
  {"data":[` + tagShape + `],"meta":{"count":N,"truncated":false}}
"type" is user (user defined) or aws (system generated). The colour is left
out; --full returns the API's records unchanged.

--name matches part of the tag name, any case. --type user|aws.`,
		Example: `  s247cli tags list
  s247cli tags list --name database -o table
  s247cli tags list --type aws`,
		Noun: "tags", Path: "/tags",
		Scope: scopeAdmin, Endpoints: []string{"GET /tags"},
		Shape:    `{"data":[` + tagShape + `],"meta":{"count","truncated"}}; --full: the API records`,
		Cols:     site24x7.TagColumns,
		FullCols: []string{"tag_id", "tag_name", "tag_value", "tag_type"},
		Conv:     site24x7.TagFrom,
		Query: func() (url.Values, error) {
			switch strings.ToLower(ttype) {
			case "", "user", "aws":
				return nil, nil
			}
			return nil, output.Usage("bad --type %q: want user or aws", ttype)
		},
		Keep: func(t site24x7.Tag) bool {
			return (name == "" || containsFold(t.Name, name)) && (ttype == "" || strings.EqualFold(t.Type, ttype))
		},
		Flags: func(cmd *cobra.Command) {
			cmd.Flags().StringVar(&name, "name", "", "only tags whose name contains this text (any case)")
			cmd.Flags().StringVar(&ttype, "type", "", "only tags of this type: user, aws")
		},
	}.build(a)
}

func newTagsGetCmd(a *app) *cobra.Command {
	return getCmd[site24x7.Tag]{
		Use:   "get <tag_id>",
		Short: "Show one tag",
		Long: `Show one tag by numeric ID (from "s247cli tags list").

Output: ` + tagShape + `. --full returns the API's record unchanged.
Exit code 4 if it does not exist.`,
		Example: "  s247cli tags get 113770000041271035",
		IDName:  "tag_id", Path: "/tags/%s",
		Scope: scopeAdmin, Endpoints: []string{"GET /tags/{id}"},
		Shape: `{"data":` + tagShape + `}; --full: the API record`,
		Cols:  site24x7.TagColumns,
		Conv:  site24x7.TagFrom,
	}.build(a)
}

func newTagsMonitorsCmd(a *app) *cobra.Command {
	return getCmd[site24x7.TagMonitors]{
		Use:   "monitors <tag_id>",
		Short: "List the monitors a tag is on",
		Long: `Show a tag and the IDs of the monitors it is attached to.

Output: {"data":{"id","name","value","monitor_ids"}}. Use the IDs with
"s247cli monitors get <id>" or "s247cli status <id>".
Exit code 4 if the tag does not exist. The API answers an unknown tag ID with
an empty list, so in that case one more call (GET /tags/{id}) checks the tag.`,
		Example: "  s247cli tags monitors 113770000041271035",
		IDName:  "tag_id", Path: "/tags/%s/monitors",
		Scope: scopeAdmin, Endpoints: []string{"GET /tags/{id}/monitors", "GET /tags/{id} (only when the answer is an empty list, to tell an unknown tag from one with no monitors)"},
		Exists: existsVia(a, "/tags/%s", "2.0"),
		Shape:  `{"data":{"id","name","value","monitor_ids"}}; --full: the API record`,
		Cols:   []string{"id", "name", "value", "monitor_ids"},
		Conv:   site24x7.TagMonitorsFrom,
	}.build(a)
}

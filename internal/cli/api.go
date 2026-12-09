package cli

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/output"
)

// client returns an API client for the current login.
func (a *app) client() (*api.Client, error) {
	t, _, err := a.manager().Current()
	if err != nil {
		return nil, authError(err)
	}
	return a.apiClient(t)
}

// get calls GET path and returns the envelope's data, with API errors mapped
// to CLI errors.
func (a *app) get(ctx context.Context, path string, q url.Values) (json.RawMessage, error) {
	c, err := a.client()
	if err != nil {
		return nil, err
	}
	raw, err := c.Get(ctx, path, q)
	if err != nil {
		return nil, apiError(err)
	}
	return raw, nil
}

// winPath matches a leading "/" that MSYS (Git Bash) turned into a drive path.
var winPath = regexp.MustCompile(`^[A-Za-z]:[/\\]`)

// sideEffectGETs are documented GET endpoints that change something in
// Site24x7. `api` refuses them. Keys are path prefixes relative to the API
// base, without a leading slash. Source: the API reference
// (https://www.site24x7.com/help/api/), checked section by section.
var sideEffectGETs = map[string]string{
	"monitor/poll_now": "starts a poll of the monitor (Poll Monitor)",
	"aws/external_id":  "generates a new AWS external ID (Generate AWS External ID)",
}

// sideEffect reports why path is a side-effect GET, or "" if it is not.
// It decodes the path and ignores case, slashes and an "api/" prefix, so
// spellings such as /API//monitor/poll_now/1 or monitor%2Fpoll_now are caught.
func sideEffect(path string) string {
	p := path
	for range 3 { // undo double encoding
		u, err := url.PathUnescape(p)
		if err != nil || u == p {
			break
		}
		p = u
	}
	p, _, _ = strings.Cut(p, "?")
	p = strings.ToLower(strings.ReplaceAll(p, `\`, "/"))
	var segs []string
	for _, s := range strings.Split(p, "/") {
		if s = strings.TrimSpace(s); s != "" && s != "." {
			segs = append(segs, s)
		}
	}
	if len(segs) > 0 && segs[0] == "api" {
		segs = segs[1:]
	}
	norm := strings.Join(segs, "/")
	for prefix, why := range sideEffectGETs {
		if norm == prefix || strings.HasPrefix(norm, prefix+"/") {
			return why
		}
	}
	return ""
}

func newAPICmd(a *app) *cobra.Command {
	var params []string
	cmd := &cobra.Command{
		Use:   "api <path>",
		Short: "Call any Site24x7 GET endpoint (read-only escape hatch)",
		Long: `Send a GET request to the Site24x7 API for the logged-in data center and
print the response's "data" unchanged, as {"data":...}.

Use this when no dedicated command covers an endpoint. Only GET is supported;
s247cli never changes anything in Site24x7. GET endpoints that act anyway
(monitor/poll_now, aws/external_id) are refused with exit 2. Paths are relative to the API base
(for example https://www.site24x7.in/api), with or without a leading slash.

Endpoint reference: https://www.site24x7.com/help/api/`,
		Example: `  s247cli api /monitors/status/count
  s247cli api current_status -q apm_required=false
  s247cli api /reports/summary/123456 -q period=1`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := url.Values{}
			for _, p := range params {
				k, v, ok := strings.Cut(p, "=")
				if !ok || k == "" {
					return output.Usage("bad --query %q: want key=value", p)
				}
				q.Add(k, v)
			}
			path := args[0]
			if winPath.MatchString(path) {
				return output.Usage("path %q looks like a Windows path: Git Bash rewrote the leading /. Drop the slash (s247cli api monitors) or set MSYS_NO_PATHCONV=1", path)
			}
			if strings.Contains(path, "://") || strings.Contains(path, "..") {
				return output.Usage("path must be relative to the API base, like /monitors")
			}
			if why := sideEffect(path); why != "" {
				return output.Errorf(output.ExitUsage, "side_effect_get", "s247cli is read-only; use the Site24x7 web console for this",
					"refused: GET %s %s", path, why)
			}
			raw, err := a.get(cmd.Context(), path, q)
			if err != nil {
				return err
			}
			var data any
			if err := json.Unmarshal(raw, &data); err != nil {
				data = string(raw)
			}
			return a.renderer(cmd).Write(data, nil)
		},
	}
	cmd.Flags().StringArrayVarP(&params, "query", "q", nil, "query parameter key=value (repeatable)")
	note(cmd, "scope depends on the endpoint; the four read scopes cover every GET")
	return apiDoc(cmd, "", "2.0", `{"data":<the API response data, unchanged>}`, "GET /{path}")
}

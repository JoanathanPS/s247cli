package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const defaultReleasesURL = "https://api.github.com/repos/JoanathanPS/s247cli/releases/latest"

func newVersionCmd(a *app) *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information; --check looks for a newer release",
		Long: `Print the version, commit and build date.

--check also asks GitHub for the latest release of JoanathanPS/s247cli and says
whether an update exists. It never fails the command: with no releases yet, or
when offline, rate limited or otherwise unreachable, you still get the version
plus a "note" or "check_error". Nothing is downloaded or installed.

Output adds: "latest", "update_available" (null when it cannot be told, e.g. a
"dev" build), "release_url", "note", "check_error".`,
		Example: `  s247cli version
  s247cli version --check
  s247cli version --check -o json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := map[string]any{"version": version, "commit": commit, "date": date}
			cols := []string{"version", "commit", "date"}
			if check {
				for k, v := range a.checkLatest(cmd.Context()) {
					out[k] = v
				}
				cols = append(cols, "latest", "update_available", "release_url", "note", "check_error")
			}
			return a.renderer(cmd).Write(out, nil, cols...)
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "ask GitHub whether a newer release exists")
	note(cmd, "calls api.github.com (not Site24x7) only with --check")
	return apiDoc(cmd, "", "", `{"data":{"version","commit","date"}}; --check adds "latest","update_available","release_url","note","check_error"`)
}

// checkLatest returns the fields --check adds. It never errors.
func (a *app) checkLatest(ctx context.Context) map[string]any {
	res := map[string]any{"update_available": nil}
	url := a.deps.ReleasesURL
	if url == "" {
		url = defaultReleasesURL
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		res["check_error"] = err.Error()
		return res
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "s247cli/"+version)
	hc := a.deps.HTTP
	if hc == nil {
		hc = &http.Client{}
	}
	resp, err := hc.Do(req)
	if err != nil {
		res["check_error"] = "could not reach GitHub: " + err.Error()
		return res
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	switch {
	case resp.StatusCode == http.StatusNotFound:
		res["note"] = "no releases published yet"
		return res
	case resp.StatusCode != http.StatusOK:
		res["check_error"] = fmt.Sprintf("GitHub answered HTTP %d (rate limited or unavailable); try again later", resp.StatusCode)
		return res
	}
	var rel struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if json.Unmarshal(body, &rel) != nil || rel.Tag == "" {
		res["check_error"] = "unexpected answer from GitHub"
		return res
	}
	res["latest"] = rel.Tag
	if rel.URL != "" {
		res["release_url"] = rel.URL
	}
	cmp, ok := compareVersions(version, rel.Tag)
	switch {
	case !ok:
		res["note"] = fmt.Sprintf("this build is %q, so it cannot be compared with %s", version, rel.Tag)
	case cmp < 0:
		res["update_available"] = true
		res["note"] = "a newer release exists: " + rel.Tag
	default:
		res["update_available"] = false
		res["note"] = "up to date"
	}
	return res
}

// compareVersions compares "v1.2.3"-style versions (a pre-release suffix is
// ignored). ok is false when either side is not numeric, such as "dev".
func compareVersions(a, b string) (int, bool) {
	pa, oka := parseVersion(a)
	pb, okb := parseVersion(b)
	if !oka || !okb {
		return 0, false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1, true
			}
			return 1, true
		}
	}
	return 0, true
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "-")
	v, _, _ = strings.Cut(v, "+")
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

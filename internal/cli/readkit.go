package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/api"
	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/internal/site24x7"
)

// decodeRecords reads a list response. key "" means the data is an array; a
// key means the data is an object holding the array under that key. An empty
// or null payload is an empty list.
func decodeRecords(raw json.RawMessage, key string) ([]map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []map[string]any{}, nil
	}
	if key == "" {
		var recs []map[string]any
		if err := json.Unmarshal(raw, &recs); err != nil {
			return nil, badResponse(err)
		}
		if recs == nil {
			recs = []map[string]any{}
		}
		return recs, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, badResponse(err)
	}
	return decodeRecords(obj[key], "")
}

// windowPattern matches the APM Insight and RUM time windows: last hour (H),
// 3 hours (H3), 6 hours (H6), half a day (hD) and a day (D).
var windowPattern = regexp.MustCompile(`^(H|H3|H6|hD|D)$`)

// apmWindow returns the time_window path segment. date (YYYY-MM-DD) gives
// the whole day as "SD/dd.mm.yyyy"; otherwise window must be one of the
// named windows (default "H").
func apmWindow(window, date string) (string, error) {
	if date != "" {
		d, err := time.Parse("2006-01-02", date)
		if err != nil {
			return "", output.Usage("bad --date %q: want YYYY-MM-DD", date)
		}
		return "SD/" + d.Format("02.01.2006"), nil
	}
	if window == "" {
		return "H", nil
	}
	if !windowPattern.MatchString(window) {
		return "", output.Usage("bad --window %q: want H (1 hour), H3, H6, hD (12 hours) or D (1 day)", window)
	}
	return window, nil
}

// windowFlags are the --window and --date flags of the APM Insight and RUM
// commands.
type windowFlags struct{ window, date string }

const windowHelp = `Time window: --window H (last hour, default), H3 (3 hours), H6 (6 hours), hD (12
hours) or D (1 day); or --date YYYY-MM-DD for that whole day (--date wins).`

func (w *windowFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&w.window, "window", "H", "time window: H, H3, H6, hD or D")
	cmd.Flags().StringVar(&w.date, "date", "", "a whole day, YYYY-MM-DD (overrides --window)")
}

// suffix returns the time_window path segment, with a leading slash if lead.
func (w *windowFlags) suffix(lead bool) func() (string, error) {
	return func() (string, error) {
		tw, err := apmWindow(w.window, w.date)
		if err != nil {
			return "", err
		}
		if lead {
			return "/" + tw, nil
		}
		return tw, nil
	}
}

// getV is a.get with an explicit API version header.
func (a *app) getV(ctx context.Context, path string, q url.Values, version string) (json.RawMessage, error) {
	c, err := a.client()
	if err != nil {
		return nil, err
	}
	raw, err := c.GetVersion(ctx, path, q, version)
	if err != nil {
		return nil, apiError(err)
	}
	return raw, nil
}

// idLookupError turns the answer Site24x7 gives for an unknown record ID into
// not_found (exit 4). Some "get one record" endpoints (IT automations, users)
// answer an ID that does not exist with HTTP 500 and error code 1000, "Invalid
// data provided for the resource", where most return 404. Only commands that
// take an ID call this, so the same answer from a list call stays an error.
func idLookupError(err error) error {
	var ae *api.Error
	if errors.As(err, &ae) && ae.HTTPStatus >= 500 && ae.Code == api.CodeInvalidData {
		return &output.Error{Code: "not_found", Message: ae.Message, Hint: "check the ID with the matching list command", Exit: output.ExitNotFound, Err: err}
	}
	return err
}

// missing is the error for an ID that no record has. what is the ID's name,
// such as "application_id".
func missing(what, id string) error {
	return output.Errorf(output.ExitNotFound, "not_found", "check the ID with the matching list command", "no record for %s %s", what, id)
}

// existsVia returns an Exists check that GETs path (with %s for the ID). Only a
// not_found answer is reported: any other failure (a missing scope, a timeout)
// leaves the empty result as it is, because the ID could not be checked.
func existsVia(a *app, path, version string) func(ctx context.Context, id string) error {
	return func(ctx context.Context, id string) error {
		_, err := a.getV(ctx, fmt.Sprintf(path, id), nil, version)
		if err != nil && output.AsError(err).Exit == output.ExitNotFound {
			return err
		}
		return nil
	}
}

// decodeRecord reads a single-object response.
func decodeRecord(raw json.RawMessage) (map[string]any, error) {
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, badResponse(err)
	}
	if rec == nil {
		rec = map[string]any{}
	}
	return rec, nil
}

// writeList prints a list: the compact items, or with full the API's records
// (cut to the same limit). Both are cut by limit and never null.
func writeList[T any](r *output.Renderer, compact []T, fulls []map[string]any, full bool, limit int, cols ...string) error {
	if full {
		if fulls == nil {
			fulls = []map[string]any{}
		}
		list, meta := limitList(fulls, limit)
		return r.Write(list, meta, cols...)
	}
	if compact == nil {
		compact = []T{}
	}
	list, meta := limitList(compact, limit)
	return r.Write(list, meta, cols...)
}

// listFlags adds the --limit and --full flags shared by list commands.
func listFlags(cmd *cobra.Command, limit *int, full *bool, noun string) {
	cmd.Flags().IntVar(limit, "limit", 100, "at most this many "+noun+" (0 = no limit)")
	cmd.Flags().BoolVar(full, "full", false, "print the API's records unchanged")
}

// containsFold reports whether sub is in s, ignoring case.
func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// listCmd describes a plain list command: one GET, a record converter, local
// filters. Most read commands are one of these.
type listCmd[T any] struct {
	Use, Short, Long, Example string
	Aliases                   []string
	Noun                      string // "tags", for the --limit help
	Path, Version, Key        string // Key: where the array sits in data ("" = data is the array)
	Query                     func() (url.Values, error)
	Scope                     string
	Endpoints                 []string
	Shape                     string
	Note                      string
	Cols                      []string
	FullCols                  []string // table columns for --full (default: Cols)
	Conv                      func(rec map[string]any) T
	Prepare                   func(ctx context.Context) // runs after the fetch, before Conv (extra lookups)
	Keep                      func(T) bool
	Flags                     func(cmd *cobra.Command)
	Redact                    bool                   // --full runs site24x7.Redact over every record
	IDName                    string                 // when set, the command takes one numeric ID and Path holds a %s for it
	IDParam                   string                 // with IDName: send the ID as this query parameter instead of in Path
	Suffix                    func() (string, error) // appended to the path at run time (a time window)
	// Exists, with IDName, runs when the list comes back empty: some endpoints
	// answer an unknown ID with an empty list. It returns the error to report
	// (not_found for an unknown ID), or nil when the record exists.
	Exists func(ctx context.Context, id string) error
}

func (l listCmd[T]) build(a *app) *cobra.Command {
	var (
		limit int
		full  bool
	)
	version := l.Version
	if version == "" {
		version = "2.0"
	}
	cmd := &cobra.Command{
		Use:     l.Use,
		Aliases: l.Aliases,
		Short:   l.Short,
		Long:    l.Long,
		Example: l.Example,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path := l.Path
			if l.IDName != "" {
				if err := checkID(l.IDName, args[0]); err != nil {
					return err
				}
				if l.IDParam == "" {
					path = fmt.Sprintf(l.Path, args[0])
				}
			}
			if l.Suffix != nil {
				sfx, err := l.Suffix()
				if err != nil {
					return err
				}
				path += sfx
			}
			var q url.Values
			if l.Query != nil {
				var err error
				if q, err = l.Query(); err != nil {
					return err
				}
			}
			if l.IDParam != "" {
				if q == nil {
					q = url.Values{}
				}
				q.Set(l.IDParam, args[0])
			}
			raw, err := a.getV(cmd.Context(), path, q, version)
			if err != nil {
				if l.IDName != "" {
					err = idLookupError(err)
				}
				return err
			}
			recs, err := decodeRecords(raw, l.Key)
			if err != nil {
				return err
			}
			if len(recs) == 0 && l.Exists != nil {
				if err := l.Exists(cmd.Context(), args[0]); err != nil {
					return err
				}
			}
			if l.Prepare != nil {
				l.Prepare(cmd.Context())
			}
			var compact []T
			fulls := []map[string]any{}
			for _, rec := range recs {
				v := l.Conv(rec)
				if l.Keep != nil && !l.Keep(v) {
					continue
				}
				compact = append(compact, v)
				if l.Redact {
					rec = site24x7.Redact(rec)
				}
				fulls = append(fulls, rec)
			}
			cols := l.Cols
			if full && l.FullCols != nil {
				cols = l.FullCols
			}
			return writeList(a.renderer(cmd), compact, fulls, full, limit, cols...)
		},
	}
	if l.IDName != "" {
		cmd.Args = cobra.ExactArgs(1)
	}
	listFlags(cmd, &limit, &full, l.Noun)
	registerResponse(cmd, reflect.TypeFor[[]T]())
	if l.Flags != nil {
		l.Flags(cmd)
	}
	if l.Note != "" {
		note(cmd, l.Note)
	}
	return apiDoc(cmd, l.Scope, version, l.Shape, l.Endpoints...)
}

// getCmd describes "get <id>": one GET /prefix/{id}.
type getCmd[T any] struct {
	Use, Short, Long, Example string
	IDName                    string // "tag_id", for the usage error
	Path                      string // "/tags/%s"
	Version                   string
	Scope                     string
	Endpoints                 []string
	Shape                     string
	Note                      string
	Cols                      []string
	Conv                      func(rec map[string]any) T
	Prepare                   func(ctx context.Context) // runs after the fetch, before Conv
	Redact                    bool
	Query                     func() (url.Values, error) // optional query parameters
	Flags                     func(cmd *cobra.Command)
	Table                     func(T) any            // what -o table shows, when not the record itself
	Suffix                    func() (string, error) // appended to the path at run time (a time window)
	// Exists runs when the API answers with an empty list instead of a record:
	// it returns not_found for an unknown ID, or nil when the record exists.
	Exists func(ctx context.Context, id string) error
}

func (g getCmd[T]) build(a *app) *cobra.Command {
	var full bool
	version := g.Version
	if version == "" {
		version = "2.0"
	}
	cmd := &cobra.Command{
		Use:     g.Use,
		Short:   g.Short,
		Long:    g.Long,
		Example: g.Example,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkID(g.IDName, args[0]); err != nil {
				return err
			}
			path := fmt.Sprintf(g.Path, args[0])
			if g.Suffix != nil {
				sfx, err := g.Suffix()
				if err != nil {
					return err
				}
				path += sfx
			}
			var q url.Values
			if g.Query != nil {
				var err error
				if q, err = g.Query(); err != nil {
					return err
				}
			}
			raw, err := a.getV(cmd.Context(), path, q, version)
			if err != nil {
				return idLookupError(err)
			}
			confirmed := false
			if g.Exists != nil && strings.TrimSpace(string(raw)) == "[]" {
				if err := g.Exists(cmd.Context(), args[0]); err != nil {
					return err
				}
				raw, confirmed = json.RawMessage(`{}`), true
			}
			rec, err := decodeRecord(raw)
			if err != nil {
				return err
			}
			// A record that exists always has fields. Some endpoints (RUM
			// application details) answer an unknown ID with an empty object.
			if len(rec) == 0 && !confirmed {
				return missing(g.IDName, args[0])
			}
			if g.Prepare != nil {
				g.Prepare(cmd.Context())
			}
			r := a.renderer(cmd)
			if full {
				if g.Redact {
					rec = site24x7.Redact(rec)
				}
				return r.Write(rec, nil)
			}
			v := g.Conv(rec)
			if g.Table != nil && r.Format == output.Table {
				return r.Write(g.Table(v), nil, g.Cols...)
			}
			return r.Write(v, nil, g.Cols...)
		},
	}
	cmd.Flags().BoolVar(&full, "full", false, "print the API's record unchanged")
	registerResponse(cmd, reflect.TypeFor[T]())
	if g.Flags != nil {
		g.Flags(cmd)
	}
	if g.Note != "" {
		note(cmd, g.Note)
	}
	return apiDoc(cmd, g.Scope, version, g.Shape, g.Endpoints...)
}

// containsString reports whether list has s.
func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

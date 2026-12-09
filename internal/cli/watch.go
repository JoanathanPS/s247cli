package cli

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// minWatchInterval keeps watch well inside Site24x7's API rate limits.
const minWatchInterval = 5 * time.Second

func newWatchCmd(a *app) *cobra.Command {
	var (
		interval time.Duration
		count    int
		status   string
	)
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Refresh the current status every N seconds (interactive terminal only)",
		Long: `Redraw "s247cli status" every --interval (default 30s, at least 5s) until you
press Ctrl+C. It takes the same selections as status: --all, --status, --type, --group.

For people at a terminal only. In agent mode, when stdout is not a terminal, or
with S247_AGENT=1, it refuses with exit 2 (code watch_needs_terminal); agents
should poll "s247cli status" themselves. A refresh that fails for a temporary
reason (network, rate limit) is reported on the screen and retried at the next tick.`,
		Example: `  s247cli watch
  s247cli watch --interval 10s --status down,critical
  s247cli watch --type URL`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if a.agent != "" || !a.deps.IsTTY() {
				return output.Errorf(output.ExitUsage, "watch_needs_terminal",
					`run it in an interactive terminal; scripts and agents should poll "s247cli status"`,
					"watch is for people at a terminal and refuses in agent mode or when stdout is not a terminal")
			}
			if interval < minWatchInterval {
				return output.Usage("--interval must be at least %s", minWatchInterval)
			}
			if _, _, err := a.provider().Current(); err != nil {
				return authError(err)
			}
			return a.watchLoop(cmd, interval, count, status)
		},
	}
	f := cmd.Flags()
	f.DurationVar(&interval, "interval", 30*time.Second, "time between refreshes (at least 5s)")
	f.IntVar(&count, "count", 0, "stop after this many refreshes (0 = until Ctrl+C)")
	f.StringVar(&status, "status", "", "only these statuses, comma-separated (e.g. down,critical)")
	f.Bool("all", false, "every monitor, whatever its status")
	f.String("type", "", "only this monitor type (e.g. URL)")
	f.String("group", "", "one monitor group (numeric ID)")
	return apiDoc(cmd, scopeReports, "2.0", "a refreshing table on a terminal; refuses in agent mode and when piped", "GET /monitors/status/count", "GET /current_status", "GET /current_status/group/{id}", "GET /current_status/type/{type}")
}

func (a *app) watchLoop(cmd *cobra.Command, interval time.Duration, count int, status string) error {
	var args []string
	fl := cmd.Flags()
	if status != "" {
		args = append(args, "--status", status)
	}
	if v, _ := fl.GetBool("all"); v {
		args = append(args, "--all")
	}
	for _, n := range []string{"type", "group"} {
		if v, _ := fl.GetString(n); v != "" {
			args = append(args, "--"+n, v)
		}
	}
	sleep := a.deps.Sleep
	if sleep == nil {
		sleep = func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		}
	}
	out := cmd.OutOrStdout()
	ctx := cmd.Context()
	for n := 1; ; n++ {
		frame, err := a.statusFrame(ctx, args)
		if err != nil && output.AsError(err).Exit != output.ExitRetry {
			return err
		}
		fmt.Fprint(out, "\x1b[H\x1b[2J") // home + clear
		if err != nil {
			fmt.Fprintf(out, "refresh failed: %s (retrying)\n", output.AsError(err).Message)
		} else {
			fmt.Fprint(out, frame)
		}
		fmt.Fprintf(out, "\nUpdated %s, every %s. Ctrl+C to quit.\n", a.deps.Now().Format("15:04:05"), interval)
		if count > 0 && n >= count {
			return nil
		}
		if err := sleep(ctx, interval); err != nil {
			return nil //nolint:nilerr // Ctrl+C is a normal way out
		}
	}
}

// statusFrame runs the status command as a table into a buffer.
func (a *app) statusFrame(ctx context.Context, args []string) (string, error) {
	sub := newCurrentStatusCmd(a)
	sub.SetContext(ctx)
	if err := sub.ParseFlags(args); err != nil {
		return "", output.Usage("%s", err.Error())
	}
	var buf bytes.Buffer
	saved := a.render
	r := *saved
	r.Format, r.Out = output.Table, &buf
	a.render = &r
	defer func() { a.render = saved }()
	if err := sub.RunE(sub, sub.Flags().Args()); err != nil {
		return "", err
	}
	return buf.String(), nil
}

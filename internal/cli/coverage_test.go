package cli

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// The recorded report is of a monitor created about 3 hours into a
// "Last 24 Hours" window: the output must say the percentages cover 3h8m.
func TestReportsAvailabilityRecordedCoverage(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(recordedDir, "report_availability.json"))
	if err != nil {
		t.Skipf("no recorded fixture: %v", err)
	}
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	h.routes["/reports/availability_summary/100000000000000014"] = string(b)

	if code := h.run("reports", "availability", "100000000000000014"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	sum := h.json()["data"].(map[string]any)["summary"].(map[string]any)
	if sum["monitored"] != "3 Hrs 8 Mins" || sum["availability_pct"] != 100.0 {
		t.Errorf("summary %v", sum)
	}
	if note, _ := sum["note"].(string); !strings.Contains(note, "3 Hrs 8 Mins monitored out of a 1 day 0 Hrs 0 Mins window") {
		t.Errorf("note %q", note)
	}

	if code := h.run("-o", "table", "reports", "availability", "100000000000000014"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	for _, want := range []string{"availability 100.000%", "monitored 3 Hrs 8 Mins", "note: percentages cover 3 Hrs 8 Mins"} {
		if !strings.Contains(h.stdout.String(), want) {
			t.Errorf("table missing %q:\n%s", want, h.stdout.String())
		}
	}
}

// The Windows dial timeout seen live must exit 5 with a retry hint, not 1.
func TestNetworkTimeoutExitsRetry(t *testing.T) {
	err := apiError(fmt.Errorf("calling Site24x7: %w", &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connectex", syscall.Errno(10060))}))
	var e *output.Error
	if !errors.As(err, &e) || e.Exit != output.ExitRetry || e.Code != "network_timeout" || e.Hint != "network timeout, retry" {
		t.Fatalf("got %#v", err)
	}
	// A refused connection is not a timeout: unchanged.
	err = apiError(&net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)})
	if output.AsError(err).Exit != output.ExitAPI {
		t.Errorf("refused: %#v", err)
	}
}

// "Last 7 days" ends at midnight. The monitor was up for 23 s, then went down
// and stayed down: the report must say about 0.08% and 7h41m down (the API
// says 0.086; 3 decimals are worked out from durations given to the minute). The basic
// /availability/monitor endpoint said 100% and no downtime for this window
// (report_availability_basic_7d.json), so it must not be called.
func TestReportsAvailability7dRecorded(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(recordedDir, "report_availability_7d.json"))
	if err != nil {
		t.Skipf("no recorded fixture: %v", err)
	}
	h := loggedIn(t)
	h.env["S247_AGENT"] = "1"
	h.routes["/reports/availability_summary/100000000000000001"] = string(b)

	if code := h.run("reports", "availability", "100000000000000001", "--period", "7d"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.stderr.String())
	}
	sum := h.json()["data"].(map[string]any)["summary"].(map[string]any)
	if sum["availability_pct"] != 0.083 || sum["downtime"] != "7 Hrs 41 Mins" || sum["down_count"] != 1.0 || sum["monitored"] != "7 Hrs 41 Mins" {
		t.Errorf("summary %v", sum)
	}
	if note, _ := sum["note"].(string); !strings.Contains(note, "7 Hrs 41 Mins monitored out of a 7 days 0 Hrs 0 Mins window") {
		t.Errorf("note %q", note)
	}
	for _, r := range h.requests() {
		if strings.Contains(r.URL, "/availability/monitor/") {
			t.Errorf("called the basic availability endpoint: %s", r.URL)
		}
	}
}

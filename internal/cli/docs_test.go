package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var (
	docWord    = regexp.MustCompile(`^[a-z][a-z-]*$`)
	docCmdLine = regexp.MustCompile(`(?:^|[^A-Za-z0-9_/.-])s247cli ([^\x60|;&#]+)`)
)

// Every "s247cli <command> ..." in skills/ and agents/ must name a real,
// visible command, and every --flag on that line must exist on it. This keeps
// the guides from going stale when a command or flag is renamed.
func TestDocsCommandsExist(t *testing.T) {
	root := NewRootCmd(&Deps{Env: func(string) string { return "" }})
	checked := 0
	for _, dir := range []string{"skills", "agents"} {
		base := filepath.Join("..", "..", dir)
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
				return err
			}
			b, rerr := os.ReadFile(path)
			if rerr != nil {
				return rerr
			}
			for i, line := range strings.Split(string(b), "\n") {
				for _, m := range docCmdLine.FindAllStringSubmatch(line, -1) {
					checked++
					if msg := checkDocCommand(root, m[1]); msg != "" {
						t.Errorf("%s:%d: %s (in %q)", path, i+1, msg, strings.TrimSpace(m[0]))
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if checked < 50 {
		t.Errorf("only %d commands found in skills/ and agents/; is the pattern broken?", checked)
	}
}

func checkDocCommand(root *cobra.Command, text string) string {
	cmd := root
	args := strings.Fields(text)
	i := 0
	for ; i < len(args); i++ {
		a := args[i]
		if !docWord.MatchString(a) {
			break
		}
		var next *cobra.Command
		for _, c := range cmd.Commands() {
			if c.Name() == a || c.HasAlias(a) {
				next = c
				break
			}
		}
		if next == nil {
			if len(cmd.Commands()) > 0 && cmd != root && cmd.Name() != "schema" && !cmd.Runnable() {
				return "unknown subcommand " + a + " of " + cmd.CommandPath()
			}
			if cmd == root {
				return "unknown command " + a
			}
			break
		}
		if next.Hidden {
			return "hidden command " + next.CommandPath()
		}
		cmd = next
	}
	if cmd == root && len(args) > 0 && docWord.MatchString(args[0]) {
		return "unknown command " + args[0]
	}
	for _, a := range args[i:] {
		if !strings.HasPrefix(a, "--") {
			continue
		}
		name := strings.TrimPrefix(strings.SplitN(a, "=", 2)[0], "--")
		if name == "" || name == "help" {
			continue
		}
		if cmd.Flags().Lookup(name) == nil && cmd.InheritedFlags().Lookup(name) == nil {
			return "no flag --" + name + " on " + cmd.CommandPath()
		}
	}
	return ""
}

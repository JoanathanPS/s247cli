package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
)

// outFlagHelp is the help text of every --out flag.
const outFlagHelp = "write the document to this file (UTF-8, no BOM, LF) instead of stdout; creates parent folders"

// outNote is added to the Long help of the commands that emit a document.
const outNote = `Use --out FILE rather than a redirect on Windows: PowerShell 5.1 ">" writes
UTF-16, which breaks the file for most tools. --out always writes UTF-8
without a BOM and LF line endings, creates missing folders, and replaces the
file atomically. It prints a short confirmation on stderr and nothing on stdout.`

// cleanDocument gives a document the same bytes on stdout and in a file:
// no BOM and LF line endings.
func cleanDocument(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if bytes.Contains(b, []byte("\r\n")) {
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	}
	return b
}

// emitDocument writes a document to stdout, or to the file out. After a file
// write it confirms on stderr (one JSON line for agents) and prints nothing
// on stdout. format names the document in the confirmation.
func emitDocument(cmd *cobra.Command, r *output.Renderer, b []byte, format, out string) error {
	b = cleanDocument(b)
	if !cmd.Flags().Changed("out") && out == "" {
		_, err := cmd.OutOrStdout().Write(b)
		return err
	}
	if strings.TrimSpace(out) == "" {
		return output.Usage("--out needs a file path")
	}
	if err := writeFileAtomic(out, b); err != nil {
		return output.Errorf(output.ExitUsage, "write_failed", "check the path and permissions", "cannot write %s: %v", out, err)
	}
	r.Notice(map[string]any{"data": map[string]any{"out": out, "format": format, "bytes": len(b)}},
		fmt.Sprintf("Wrote %s (%d bytes)", out, len(b)))
	return nil
}

// bufferedRenderer returns a copy of r that renders into a buffer, for
// commands whose document is built by the renderer.
func bufferedRenderer(r *output.Renderer) (*output.Renderer, *bytes.Buffer) {
	var buf bytes.Buffer
	c := *r
	c.Out = io.Writer(&buf)
	return &c, &buf
}

// writeFileAtomic writes b to path through a temp file in the same folder
// and a rename, creating the folder first.
func writeFileAtomic(path string, b []byte) (err error) {
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".s247cli-out-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if _, err = f.Write(b); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmp, 0o644); err != nil { //nolint:gosec // a document, not a secret
		return err
	}
	return os.Rename(tmp, path)
}

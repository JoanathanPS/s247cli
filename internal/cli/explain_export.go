package cli

import (
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/output"
	"github.com/JoanathanPS/s247cli/ontology"
)

// exportFormats lists the formats of "explain --export".
var exportFormats = map[string]func(*ontology.Ontology) ([]byte, error){
	"ossie":    (*ontology.Ontology).ExportOssie,
	"openapi":  (*ontology.Ontology).ExportOpenAPI,
	"kb":       (*ontology.Ontology).ExportKB,
	"catalog":  (*ontology.Ontology).ExportCatalog,
	"html":     (*ontology.Ontology).ExportHTML,
	"coverage": (*ontology.Ontology).ExportCoverage,
}

// exportNames is the list of formats for help and errors.
const exportNames = "ossie, openapi, kb, catalog, html or coverage"

// runExport prints one export to stdout, or writes it to out.
// includeWrites only applies to the openapi format.
func runExport(cmd *cobra.Command, r *output.Renderer, o *ontology.Ontology, format, out string, includeWrites bool) error {
	gen, ok := exportFormats[format]
	if !ok {
		return output.Usage("--export must be %s, got %q", exportNames, format)
	}
	if includeWrites {
		if format != "openapi" {
			return output.Usage("--include-writes only applies to --export openapi")
		}
		gen = (*ontology.Ontology).ExportOpenAPIWithWrites
	}
	b, err := gen(o)
	if err != nil {
		return err
	}
	if out == "" {
		_, err = cmd.OutOrStdout().Write(b)
		return err
	}
	if strings.TrimSpace(out) == "" {
		return output.Usage("--out needs a file path")
	}
	if err := os.WriteFile(out, b, 0o600); err != nil {
		return output.Errorf(output.ExitUsage, "write_failed", "check the path and permissions", "cannot write %s: %v", out, err)
	}
	return r.Write(map[string]any{"out": out, "format": format, "bytes": len(b)}, nil)
}

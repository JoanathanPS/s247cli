package ontology

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/JoanathanPS/s247cli/internal/dc"
)

// OpenAPIVersion is the OpenAPI specification version the export targets.
const OpenAPIVersion = "3.0.3"

// The OpenAPI export lists every read mapping of the ontology as one operation
// (write mappings only with ExportOpenAPIWithWrites):
// the endpoint, its scope as a security requirement, the API version header,
// and whether it reads or writes (x-s247cli-kind). It works from whatever
// mappings the ontology holds. Query parameters are not part of the ontology,
// so operations do not declare them (except a literal "?name=" in the
// endpoint); each description points at the CLI command that knows them.

type oaDoc struct {
	OpenAPI    string            `yaml:"openapi"`
	Info       oaInfo            `yaml:"info"`
	Servers    []oaServer        `yaml:"servers"`
	Tags       []oaTag           `yaml:"tags,omitempty"`
	Security   []map[string]any  `yaml:"security,omitempty"`
	Paths      map[string]oaPath `yaml:"paths"`
	Components oaComponents      `yaml:"components"`
	Extensions map[string]any    `yaml:",inline"`
}

type oaInfo struct {
	Title       string `yaml:"title"`
	Version     string `yaml:"version"`
	Description string `yaml:"description"`
}

type oaServer struct {
	URL         string `yaml:"url"`
	Description string `yaml:"description"`
}

type oaTag struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
}

// oaPath maps a lower-case HTTP method to its operation.
type oaPath map[string]*oaOp

type oaOp struct {
	OperationID string                `yaml:"operationId"`
	Summary     string                `yaml:"summary"`
	Description string                `yaml:"description"`
	Tags        []string              `yaml:"tags,omitempty"`
	Parameters  []oaParam             `yaml:"parameters"`
	Responses   map[string]oaResp     `yaml:"responses"`
	Security    []map[string][]string `yaml:"security"`
	Kind        string                `yaml:"x-s247cli-kind"`
	Command     string                `yaml:"x-s247cli-command,omitempty"`
	Access      string                `yaml:"x-s247cli-access"`
	Group       int                   `yaml:"x-s247cli-api-group,omitempty"`
	APIVersion  string                `yaml:"x-s247cli-api-version"`
	Mappings    []string              `yaml:"x-s247cli-mappings"`
	Flags       []string              `yaml:"x-s247cli-flags,omitempty"`
	Cert        string                `yaml:"x-s247cli-certification"`
	Write       *WriteSpec            `yaml:"x-s247cli-write,omitempty"`
}

type oaParam struct {
	Name        string         `yaml:"name"`
	In          string         `yaml:"in"`
	Required    bool           `yaml:"required"`
	Description string         `yaml:"description,omitempty"`
	Schema      map[string]any `yaml:"schema"`
}

type oaResp struct {
	Description string                    `yaml:"description"`
	Content     map[string]map[string]any `yaml:"content,omitempty"`
}

type oaComponents struct {
	SecuritySchemes map[string]any `yaml:"securitySchemes"`
}

var (
	oaBraces  = regexp.MustCompile(`\{([^}]+)\}`)
	oaNonWord = regexp.MustCompile(`[^A-Za-z0-9]+`)
)

// oaEndpoint splits "GET /a/{b|c}?q=" into the method, an OpenAPI path
// template, its path parameters (in order) and its query parameter names.
func oaEndpoint(endpoint string) (method, path string, params []oaParam, query []string) {
	m, rest, _ := strings.Cut(endpoint, " ")
	method = strings.ToLower(m)
	rest = strings.TrimSpace(rest)
	rest, q, _ := strings.Cut(rest, "?")
	for _, kv := range strings.Split(q, "&") {
		if name, _, _ := strings.Cut(kv, "="); name != "" {
			query = append(query, name)
		}
	}
	seen := map[string]bool{}
	path = oaBraces.ReplaceAllStringFunc(rest, func(s string) string {
		inner := s[1 : len(s)-1]
		name := inner
		schema := map[string]any{"type": "string"}
		desc := ""
		switch {
		case strings.Contains(inner, "|"):
			alts := strings.Split(inner, "|")
			name = "choice"
			if len(alts) == 2 && contains(alts, "asc") && contains(alts, "desc") {
				name = "order"
			}
			schema["enum"] = alts
			desc = "One of: " + strings.Join(alts, ", ") + "."
		case inner == "id" || strings.HasSuffix(inner, "_id"):
			schema["pattern"] = "^[0-9]+$"
			desc = "Numeric ID."
		case inner == "limit":
			schema = map[string]any{"type": "integer", "minimum": 1}
		}
		if !seen[name] {
			seen[name] = true
			params = append(params, oaParam{Name: name, In: "path", Required: true, Description: desc, Schema: schema})
		}
		return "{" + name + "}"
	})
	return method, path, params, query
}

func oaOperationID(id string) string {
	id = strings.TrimPrefix(strings.TrimPrefix(id, ReadIDPrefix), WriteIDPrefix)
	return strings.Trim(oaNonWord.ReplaceAllString(id, "_"), "_")
}

// opSummary names the operation: the concept and the command, or the docs
// section when no command calls it.
func opSummary(concept string, m *Mapping) string {
	if m.Command != "" {
		return concept + " (" + m.Command + ")"
	}
	if m.Name != "" {
		return m.Name + " (" + m.CLIAccess() + ")"
	}
	return concept + " (" + m.CLIAccess() + ")"
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// ExportOpenAPI renders the ontology's read mappings as an OpenAPI 3.0 YAML
// document. Write mappings are left out: an agent that loads the file could
// call them and skip the dry run. Use ExportOpenAPIWithWrites to keep them.
// The output is sorted and does not depend on file order.
func (o *Ontology) ExportOpenAPI() ([]byte, error) { return o.exportOpenAPI(false) }

// ExportOpenAPIWithWrites is ExportOpenAPI plus the write mappings, each
// marked x-s247cli-kind: write with its x-s247cli-write block.
func (o *Ontology) ExportOpenAPIWithWrites() ([]byte, error) { return o.exportOpenAPI(true) }

func (o *Ontology) exportOpenAPI(includeWrites bool) ([]byte, error) {
	concepts := map[string]*Concept{}
	for _, c := range o.Concepts() {
		concepts[c.ID] = c
	}
	maps := o.Mappings()
	sort.SliceStable(maps, func(i, j int) bool { return maps[i].ID < maps[j].ID })

	scopeNote := "Write operations are left out of this file (s247cli explain --export openapi --include-writes adds them)."
	if includeWrites {
		scopeNote = "Write operations are included: do not expose them to an agent without a human confirmation step."
	}
	doc := oaDoc{
		OpenAPI: OpenAPIVersion,
		Info: oaInfo{
			Title:   "Site24x7 REST API (s247cli ontology)",
			Version: Version,
			Description: "Endpoints that s247cli maps in its ontology, generated from it. " +
				"Every operation sends the header Accept: application/json; version=<x-s247cli-api-version> " +
				"(2.0 for most, 2.1 for monitor and monitor group retrieval). " +
				"Auth is a Zoho OAuth access token sent as Authorization: Zoho-oauthtoken <token>. " +
				"x-s247cli-kind is read for a GET that only reads, write for a call that changes Site24x7; " +
				"in s247cli a write is a dry run unless --yes is given, and a person must confirm it before use. " +
				"Query parameters (such as period) are not modelled: see each operation's CLI command. " + scopeNote,
		},
		Paths: map[string]oaPath{},
		Extensions: map[string]any{
			"x-s247cli-ontology-version": Version,
		},
	}
	for _, d := range dc.All() {
		doc.Servers = append(doc.Servers, oaServer{URL: d.APIURL, Description: d.Name + " data center"})
	}

	scopes := map[string]string{}
	tagSeen := map[string]bool{}
	for _, m := range maps {
		if m.Kind == MappingWrite && !includeWrites {
			continue
		}
		method, path, params, query := oaEndpoint(m.Endpoint)
		if method == "" || path == "" {
			return nil, fmt.Errorf("mapping %s: cannot parse endpoint %q", m.ID, m.Endpoint)
		}
		for _, q := range query {
			params = append(params, oaParam{Name: q, In: "query", Required: true, Schema: map[string]any{"type": "string"}})
		}
		params = append([]oaParam{{
			Name: "Accept", In: "header", Required: true,
			Description: "Site24x7 API version selector.",
			Schema:      map[string]any{"type": "string", "enum": []string{"application/json; version=" + m.APIVersion}},
		}}, params...)

		var scopeList []string
		for _, s := range strings.FieldsFunc(m.Scope, func(r rune) bool { return r == ',' || r == ' ' }) {
			scopeList = append(scopeList, s)
			if m.Kind == MappingWrite {
				scopes[s] = "Changes Site24x7 data (write)."
			} else if scopes[s] == "" {
				scopes[s] = "Read Site24x7 data."
			}
		}
		sort.Strings(scopeList)

		var desc []string
		name := m.ID
		if c := concepts[m.Concept]; c != nil {
			if c.Name != "" {
				name = c.Name
			}
			desc = append(desc, oneLine(c.Definition))
		}
		desc = append(desc, fmt.Sprintf("s247cli: %s. Mapping: %s. Kind: %s.", m.CLIText(), m.ID, m.Kind))
		if m.Kind == MappingWrite && m.Write != nil && m.Command == "" {
			desc = append(desc, "WRITE. "+oneLine(m.Write.Effect)+" s247cli does not implement it; reversible: "+m.Write.Reversible+".")
		} else if m.Kind == MappingWrite && m.Write != nil {
			desc = append(desc, "WRITE. "+oneLine(m.Write.Effect)+" Needs explicit confirmation ("+m.Write.Confirm+"); reversible: "+m.Write.Reversible+".")
		}
		for _, n := range m.Notes {
			desc = append(desc, oneLine(n))
		}
		if len(m.Flags) > 0 {
			f := append([]string(nil), m.Flags...)
			sort.Strings(f)
			desc = append(desc, "Flags: "+strings.Join(f, ", ")+".")
		}

		tags := []string{}
		if m.Concept != "" {
			tags = append(tags, m.Concept)
			if !tagSeen[m.Concept] {
				tagSeen[m.Concept] = true
				doc.Tags = append(doc.Tags, oaTag{Name: m.Concept, Description: name})
			}
		}
		flags := append([]string(nil), m.Flags...)
		sort.Strings(flags)
		op := &oaOp{
			OperationID: oaOperationID(m.ID),
			Summary:     opSummary(name, m),
			Description: strings.Join(desc, "\n\n"),
			Tags:        tags,
			Parameters:  params,
			Responses: map[string]oaResp{
				"200": {Description: "JSON response from Site24x7.", Content: map[string]map[string]any{
					"application/json": {"schema": map[string]any{"type": "object"}}}},
				"401": {Description: "Missing, expired or invalid access token."},
				"403": {Description: "Token lacks the required scope, or the plan has no API."},
			},
			Security:   []map[string][]string{{"zohoOAuth": scopeList}},
			Kind:       m.Kind,
			Command:    m.Command,
			Access:     m.CLIAccess(),
			Group:      m.Group,
			APIVersion: m.APIVersion,
			Mappings:   []string{m.ID},
			Flags:      flags,
			Cert:       m.Certification.Status,
			Write:      m.Write,
		}
		p := doc.Paths[path]
		if p == nil {
			p = oaPath{}
			doc.Paths[path] = p
		}
		if prev := p[method]; prev != nil {
			// Two mappings share one method and path: keep the first, record the second.
			prev.Mappings = append(prev.Mappings, m.ID)
			continue
		}
		p[method] = op
	}
	sort.Slice(doc.Tags, func(i, j int) bool { return doc.Tags[i].Name < doc.Tags[j].Name })

	// operationId must be unique: disambiguate on collision.
	ids := map[string]int{}
	var paths []string
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		methods := make([]string, 0, len(doc.Paths[p]))
		for mt := range doc.Paths[p] {
			methods = append(methods, mt)
		}
		sort.Strings(methods)
		for _, mt := range methods {
			op := doc.Paths[p][mt]
			ids[op.OperationID]++
			if n := ids[op.OperationID]; n > 1 {
				op.OperationID = fmt.Sprintf("%s_%d", op.OperationID, n)
			}
		}
	}

	acc := dc.All()[0].AccountsURL
	doc.Components.SecuritySchemes = map[string]any{
		"zohoOAuth": map[string]any{
			"type": "oauth2",
			"description": "Zoho OAuth 2.0. URLs shown are for the " + dc.All()[0].Name +
				" data center; other data centers use their own accounts host (see s247cli auth).",
			"flows": map[string]any{
				"authorizationCode": map[string]any{
					"authorizationUrl": acc + "/oauth/v2/auth",
					"tokenUrl":         acc + "/oauth/v2/token",
					"refreshUrl":       acc + "/oauth/v2/token",
					"scopes":           scopes,
				},
			},
		},
	}
	return yaml.Marshal(&doc)
}

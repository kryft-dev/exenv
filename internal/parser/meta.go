package parser

import (
	"regexp"
	"strings"

	"github.com/kryft-dev/exenv/internal/ast"
)

var (
	optionsRegex = regexp.MustCompile(`@options\s+([^\n\r]+)`)
	enumRegex    = regexp.MustCompile(`\(([a-zA-Z0-9_\-]+(?:\|[a-zA-Z0-9_\-]+)+)\)`)
)

// ParseMeta inspects an AST VariableNode to infer metadata, annotations, and UI types.
func ParseMeta(v *ast.VariableNode) *VariableMeta {
	meta := &VariableMeta{
		FieldType:     FieldText,
		HasDynamicRef: ContainsDynamicRef(v.Value),
	}

	explicitPublic := false
	explicitSecret := false

	var descLines []string
	for _, rawLine := range v.DocComments {
		cleaned := strings.TrimSpace(strings.TrimPrefix(rawLine, "#"))
		if cleaned == "" {
			continue
		}

		lineDesc := processAnnotations(cleaned, meta, &explicitPublic, &explicitSecret)
		if lineDesc != "" {
			descLines = append(descLines, lineDesc)
		}
	}

	meta.Description = strings.Join(descLines, " ")

	if explicitPublic {
		meta.IsSecret = false
	} else if explicitSecret || IsSecretKey(v.Key) {
		meta.IsSecret = true
	}

	if meta.FieldType == FieldText {
		if meta.IsSecret {
			meta.FieldType = FieldPassword
		} else if IsBoolValue(v.Value) {
			meta.FieldType = FieldBool
		}
	}

	return meta
}

func processAnnotations(line string, meta *VariableMeta, explicitPublic, explicitSecret *bool) string {
	lower := strings.ToLower(line)

	if strings.Contains(lower, "@public") {
		*explicitPublic = true
		line = strings.ReplaceAll(line, "@public", "")
	}
	if strings.Contains(lower, "@secret") {
		*explicitSecret = true
		line = strings.ReplaceAll(line, "@secret", "")
	}
	if strings.Contains(lower, "@required") {
		meta.IsRequired = true
		line = strings.ReplaceAll(line, "@required", "")
	}
	if strings.Contains(lower, "@optional") {
		meta.IsRequired = false
		line = strings.ReplaceAll(line, "@optional", "")
	}
	if strings.Contains(lower, "@bool") || strings.Contains(lower, "@type bool") {
		meta.FieldType = FieldBool
		line = strings.ReplaceAll(line, "@type bool", "")
		line = strings.ReplaceAll(line, "@bool", "")
	}

	if m := optionsRegex.FindStringSubmatch(line); len(m) > 1 {
		meta.FieldType = FieldSelect
		meta.Options = parseCommaOptions(m[1])
		line = optionsRegex.ReplaceAllString(line, "")
	} else if m := enumRegex.FindStringSubmatch(line); len(m) > 1 {
		meta.FieldType = FieldSelect
		meta.Options = strings.Split(m[1], "|")
	}

	return strings.TrimSpace(line)
}

func parseCommaOptions(s string) []string {
	parts := strings.Split(s, ",")
	var res []string
	for _, p := range parts {
		if tr := strings.TrimSpace(p); tr != "" {
			res = append(res, tr)
		}
	}
	return res
}

package ast

import (
	"fmt"
	"strings"
)

// Render converts an AST File back into an environment file string.
func Render(file *File) string {
	var sb strings.Builder
	for _, node := range file.Nodes {
		switch n := node.(type) {
		case *BlankLineNode:
			sb.WriteString("\n")
		case *CommentNode:
			sb.WriteString(n.Raw)
			sb.WriteString("\n")
		case *VariableNode:
			sb.WriteString(renderVariable(n))
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

func renderVariable(v *VariableNode) string {
	var sb strings.Builder
	if v.HasExport {
		sb.WriteString("export ")
	}
	sb.WriteString(v.Key)
	sb.WriteString("=")
	sb.WriteString(FormatValue(v.Value, v.QuoteStyle))
	if v.InlineComment != "" {
		sb.WriteString(" # ")
		sb.WriteString(v.InlineComment)
	}
	return sb.String()
}

// FormatValue formats a raw variable value according to quote rules.
func FormatValue(val string, style QuoteStyle) string {
	switch style {
	case QuoteSingle:
		return fmt.Sprintf("'%s'", val)
	case QuoteDouble:
		escaped := strings.ReplaceAll(val, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		escaped = strings.ReplaceAll(escaped, "\n", `\n`)
		escaped = strings.ReplaceAll(escaped, "\r", `\r`)
		escaped = strings.ReplaceAll(escaped, "\t", `\t`)
		return fmt.Sprintf(`"%s"`, escaped)
	default:
		if needsQuotes(val) {
			return FormatValue(val, QuoteDouble)
		}
		return val
	}
}

func needsQuotes(val string) bool {
	if val == "" {
		return false
	}
	return strings.ContainsAny(val, " \t\n\r#\"'`")
}

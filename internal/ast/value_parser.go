package ast

import (
	"strings"
	"unicode"
)

func isValidKey(k string) bool {
	if k == "" {
		return false
	}
	for i, r := range k {
		if i == 0 && (unicode.IsDigit(r) || r == '-') {
			return false
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.' && r != '-' {
			return false
		}
	}
	return true
}

func parseValueAndComment(valPart string) (string, QuoteStyle, string) {
	if valPart == "" {
		return "", QuoteNone, ""
	}

	if strings.HasPrefix(valPart, "'") {
		return parseSingleQuoted(valPart)
	}
	if strings.HasPrefix(valPart, "\"") {
		return parseDoubleQuoted(valPart)
	}
	return parseUnquoted(valPart)
}

func parseSingleQuoted(s string) (string, QuoteStyle, string) {
	end := strings.Index(s[1:], "'")
	if end == -1 {
		return s[1:], QuoteSingle, ""
	}
	val := s[1 : 1+end]
	rest := strings.TrimSpace(s[1+end+1:])
	return val, QuoteSingle, extractInlineComment(rest)
}

func parseDoubleQuoted(s string) (string, QuoteStyle, string) {
	var sb strings.Builder
	escaped := false
	endIdx := -1

	for i := 1; i < len(s); i++ {
		ch := s[i]
		if escaped {
			switch ch {
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			default:
				sb.WriteByte(ch)
			}
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '"' {
			endIdx = i
			break
		}
		sb.WriteByte(ch)
	}

	if endIdx == -1 {
		return sb.String(), QuoteDouble, ""
	}

	rest := strings.TrimSpace(s[endIdx+1:])
	return sb.String(), QuoteDouble, extractInlineComment(rest)
}

func parseUnquoted(s string) (string, QuoteStyle, string) {
	hashIdx := strings.Index(s, "#")
	if hashIdx == -1 {
		return strings.TrimSpace(s), QuoteNone, ""
	}
	val := strings.TrimSpace(s[:hashIdx])
	comment := strings.TrimSpace(strings.TrimPrefix(s[hashIdx:], "#"))
	return val, QuoteNone, comment
}

func extractInlineComment(s string) string {
	if strings.HasPrefix(s, "#") {
		return strings.TrimSpace(strings.TrimPrefix(s, "#"))
	}
	return ""
}

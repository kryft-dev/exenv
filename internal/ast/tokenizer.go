package ast

import (
	"bufio"
	"strings"
)

// Tokenize parses an environment template string into an AST File.
func Tokenize(input string) (*File, error) {
	file := &File{}
	scanner := bufio.NewScanner(strings.NewReader(input))
	var pendingComments []string

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			file.Nodes = append(file.Nodes, &BlankLineNode{})
			pendingComments = nil
			continue
		}

		if strings.HasPrefix(trimmed, "#") {
			isSec := isSectionHeader(trimmed)
			file.Nodes = append(file.Nodes, &CommentNode{
				Raw:       line,
				IsSection: isSec,
			})
			pendingComments = append(pendingComments, line)
			continue
		}

		if v, ok := parseVariableLine(line, pendingComments); ok {
			file.Nodes = append(file.Nodes, v)
			pendingComments = nil
			continue
		}

		// Fallback for non-standard lines: treat as comment
		file.Nodes = append(file.Nodes, &CommentNode{Raw: line})
		pendingComments = nil
	}

	return file, scanner.Err()
}

func isSectionHeader(c string) bool {
	c = strings.TrimSpace(c)
	if strings.Contains(c, "---") || strings.Contains(c, "===") || strings.Contains(c, "___") {
		return true
	}
	return strings.HasPrefix(c, "### ") || strings.HasPrefix(c, "## ") || strings.HasPrefix(c, "# [")
}

func parseVariableLine(line string, docs []string) (*VariableNode, bool) {
	trimmed := strings.TrimSpace(line)
	hasExport := false
	if strings.HasPrefix(trimmed, "export ") {
		hasExport = true
		trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "export "))
	}

	eqIdx := strings.Index(trimmed, "=")
	if eqIdx == -1 {
		return nil, false
	}

	key := strings.TrimSpace(trimmed[:eqIdx])
	if !isValidKey(key) {
		return nil, false
	}

	valPart := strings.TrimSpace(trimmed[eqIdx+1:])
	val, quoteStyle, inlineComment := parseValueAndComment(valPart)

	docCopies := make([]string, len(docs))
	copy(docCopies, docs)

	return &VariableNode{
		Key:           key,
		Value:         val,
		QuoteStyle:    quoteStyle,
		HasExport:     hasExport,
		InlineComment: inlineComment,
		DocComments:   docCopies,
	}, true
}

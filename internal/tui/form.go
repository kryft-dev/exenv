package tui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/kryft-dev/exenv/internal/parser"
)

// FormOptions configures interactive form rendering.
type FormOptions struct {
	ShowSecrets   bool
	PrefillValues map[string]string
	ShellValues   map[string]string
}

// BuildForm constructs a multi-group huh.Form from the parsed AST file.
func BuildForm(file *ast.File, answers map[string]*string, opts FormOptions) (*huh.Form, error) {
	var groups []*huh.Group
	var currentFields []huh.Field
	currentSectionTitle := "General Settings"

	flushGroup := func(nextTitle string) {
		if len(currentFields) > 0 {
			group := huh.NewGroup(currentFields...).
				Title(fmt.Sprintf("Section: %s", currentSectionTitle))
			groups = append(groups, group)
			currentFields = nil
		}
		currentSectionTitle = nextTitle
	}

	for _, node := range file.Nodes {
		switch n := node.(type) {
		case *ast.CommentNode:
			if n.IsSection {
				secTitle := cleanSectionTitle(n.Raw)
				flushGroup(secTitle)
			}
		case *ast.VariableNode:
			valPtr := getAnswerPtr(answers, n.Key, opts.PrefillValues[n.Key], n.Value)
			_, hasShell := opts.ShellValues[n.Key]
			field := createField(n, valPtr, opts.ShowSecrets, hasShell)
			currentFields = append(currentFields, field)
		}
	}

	flushGroup("")

	if len(groups) == 0 {
		return nil, errors.New("no variables found in template")
	}

	return huh.NewForm(groups...), nil
}

func getAnswerPtr(answers map[string]*string, key, prefill, defaultVal string) *string {
	if ptr, ok := answers[key]; ok {
		return ptr
	}
	val := defaultVal
	if prefill != "" {
		val = prefill
	}
	answers[key] = &val
	return answers[key]
}

func createField(v *ast.VariableNode, valPtr *string, showSecrets, hasShell bool) huh.Field {
	meta := parser.ParseMeta(v)
	desc := meta.Description
	if hasShell {
		if desc != "" {
			desc += " "
		}
		desc += "[⚡ shell env detected]"
	}
	if meta.HasDynamicRef {
		if desc != "" {
			desc += " "
		}
		desc += "(dynamic ${VAR} reference)"
	}

	switch meta.FieldType {
	case parser.FieldSelect:
		var opts []huh.Option[string]
		for _, o := range meta.Options {
			opts = append(opts, huh.NewOption(o, o))
		}
		return huh.NewSelect[string]().
			Title(v.Key).
			Description(desc).
			Options(opts...).
			Value(valPtr)

	case parser.FieldBool:
		return huh.NewSelect[string]().
			Title(v.Key).
			Description(desc).
			Options(
				huh.NewOption("true", "true"),
				huh.NewOption("false", "false"),
			).
			Value(valPtr)

	case parser.FieldPassword:
		input := huh.NewInput().
			Title(v.Key).
			Description(desc).
			Placeholder(v.Value).
			Value(valPtr)
		if !showSecrets {
			input.EchoMode(huh.EchoModePassword)
		}
		attachValidation(input, meta)
		return input

	default:
		input := huh.NewInput().
			Title(v.Key).
			Description(desc).
			Placeholder(v.Value).
			Value(valPtr)
		attachValidation(input, meta)
		return input
	}
}

func attachValidation(input *huh.Input, meta *parser.VariableMeta) {
	if meta.IsRequired {
		input.Validate(func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New("this field is required")
			}
			return nil
		})
	}
}

func cleanSectionTitle(raw string) string {
	raw = strings.TrimPrefix(raw, "#")
	raw = strings.Trim(raw, "-=_# \t[]")
	if raw == "" {
		return "Configuration"
	}
	return raw
}

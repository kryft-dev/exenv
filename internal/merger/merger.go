package merger

import (
	"os"

	"github.com/kryft-dev/exenv/internal/ast"
)

const orphanSectionHeader = "# --- Local / Custom Variables (preserved from previous .env) ---"

// Merge is a convenience wrapper calling MergeWithOptions with default shell lookup.
func Merge(tmpl *ast.File, existingSrc string, force bool) (*Result, error) {
	return MergeWithOptions(tmpl, existingSrc, Options{
		Force:     force,
		IgnoreEnv: false,
		LookupEnv: os.LookupEnv,
	})
}

// MergeWithOptions compares template AST against existing .env and shell environment.
func MergeWithOptions(tmpl *ast.File, existingSrc string, opts Options) (*Result, error) {
	res := &Result{
		PrefillValues: make(map[string]string),
		DiffStatuses:  make(map[string]DiffStatus),
		ShellValues:   make(map[string]string),
	}

	tmplVars := tmpl.Variables()
	tmplKeySet := make(map[string]bool)
	for _, v := range tmplVars {
		tmplKeySet[v.Key] = true
		if !opts.IgnoreEnv && opts.LookupEnv != nil {
			if shellVal, ok := opts.LookupEnv(v.Key); ok {
				res.ShellValues[v.Key] = shellVal
			}
		}
	}

	if existingSrc == "" || opts.Force {
		populateInitial(tmplVars, res)
		return res, nil
	}

	existingAst, err := ast.Tokenize(existingSrc)
	if err != nil {
		return nil, err
	}

	existingVars := existingAst.Variables()
	existingKeyMap := make(map[string]*ast.VariableNode)
	for _, v := range existingVars {
		existingKeyMap[v.Key] = v
	}

	for _, v := range tmplVars {
		if exVar, found := existingKeyMap[v.Key]; found {
			res.PrefillValues[v.Key] = exVar.Value
			res.DiffStatuses[v.Key] = StatusUnchanged
		} else if shellVal, hasShell := res.ShellValues[v.Key]; hasShell {
			res.PrefillValues[v.Key] = shellVal
			res.DiffStatuses[v.Key] = StatusShell
		} else {
			res.PrefillValues[v.Key] = v.Value
			res.DiffStatuses[v.Key] = StatusNew
		}
	}

	for _, exVar := range existingVars {
		if !tmplKeySet[exVar.Key] {
			res.Orphans = append(res.Orphans, exVar)
			res.DiffStatuses[exVar.Key] = StatusOrphan
		}
	}

	return res, nil
}

func populateInitial(tmplVars []*ast.VariableNode, res *Result) {
	for _, v := range tmplVars {
		if shellVal, hasShell := res.ShellValues[v.Key]; hasShell {
			res.PrefillValues[v.Key] = shellVal
			res.DiffStatuses[v.Key] = StatusShell
		} else {
			res.PrefillValues[v.Key] = v.Value
			res.DiffStatuses[v.Key] = StatusNew
		}
	}
}

// AppendOrphans appends unmatched custom variables under a preserved section header.
func AppendOrphans(tmpl *ast.File, orphans []*ast.VariableNode) {
	if len(orphans) == 0 {
		return
	}

	tmpl.Nodes = append(tmpl.Nodes, &ast.BlankLineNode{})
	tmpl.Nodes = append(tmpl.Nodes, &ast.CommentNode{
		Raw:       orphanSectionHeader,
		IsSection: true,
	})

	for _, orphan := range orphans {
		tmpl.Nodes = append(tmpl.Nodes, orphan)
	}
}

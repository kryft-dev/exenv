package merger

import (
	"github.com/kryft-dev/exenv/internal/ast"
)

const orphanSectionHeader = "# --- Local / Custom Variables (preserved from previous .env) ---"

// Merge compares template AST against existing .env content to pre-fill answers and find orphans.
func Merge(tmpl *ast.File, existingSrc string, force bool) (*Result, error) {
	res := &Result{
		PrefillValues: make(map[string]string),
		DiffStatuses:  make(map[string]DiffStatus),
	}

	tmplVars := tmpl.Variables()
	tmplKeySet := make(map[string]bool)
	for _, v := range tmplVars {
		tmplKeySet[v.Key] = true
	}

	if existingSrc == "" || force {
		for _, v := range tmplVars {
			res.PrefillValues[v.Key] = v.Value
			res.DiffStatuses[v.Key] = StatusNew
		}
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

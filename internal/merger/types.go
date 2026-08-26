package merger

import "github.com/kryft-dev/exenv/internal/ast"

// DiffStatus indicates whether a variable is new, modified, unchanged, or an orphan.
type DiffStatus int

const (
	StatusNew DiffStatus = iota
	StatusModified
	StatusUnchanged
	StatusOrphan
)

// Result holds the combined state of merging template variables with an existing .env.
type Result struct {
	PrefillValues map[string]string
	DiffStatuses  map[string]DiffStatus
	Orphans       []*ast.VariableNode
}

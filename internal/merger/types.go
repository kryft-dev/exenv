package merger

import "github.com/kryft-dev/exenv/internal/ast"

// DiffStatus indicates whether a variable is new, modified, unchanged, orphan, or from shell.
type DiffStatus int

const (
	StatusNew DiffStatus = iota
	StatusModified
	StatusUnchanged
	StatusOrphan
	StatusShell
)

// Options configures merge behavior with optional shell environment lookup.
type Options struct {
	Force     bool
	IgnoreEnv bool
	LookupEnv func(key string) (string, bool)
}

// Result holds the combined state of merging template variables with an existing .env.
type Result struct {
	PrefillValues map[string]string
	DiffStatuses  map[string]DiffStatus
	ShellValues   map[string]string
	Orphans       []*ast.VariableNode
}

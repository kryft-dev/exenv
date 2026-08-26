package ast

// QuoteStyle represents how a variable value was quoted in the template.
type QuoteStyle int

const (
	QuoteNone QuoteStyle = iota
	QuoteSingle
	QuoteDouble
)

// Node represents a single structural element in an environment file.
type Node interface {
	isNode()
}

// BlankLineNode represents an empty or whitespace-only line.
type BlankLineNode struct{}

func (BlankLineNode) isNode() {}

// CommentNode represents a comment line starting with '#'.
type CommentNode struct {
	Raw       string
	IsSection bool
}

func (CommentNode) isNode() {}

// VariableNode represents a key-value environment variable definition.
type VariableNode struct {
	Key           string
	Value         string
	QuoteStyle    QuoteStyle
	HasExport     bool
	InlineComment string
	DocComments   []string
}

func (VariableNode) isNode() {}

// File represents the entire parsed AST of an environment file.
type File struct {
	Nodes []Node
}

// Variables returns all VariableNodes in order of appearance.
func (f *File) Variables() []*VariableNode {
	var vars []*VariableNode
	for _, n := range f.Nodes {
		if v, ok := n.(*VariableNode); ok {
			vars = append(vars, v)
		}
	}
	return vars
}

// FindVariable returns the VariableNode matching the key, or nil if not found.
func (f *File) FindVariable(key string) *VariableNode {
	for _, n := range f.Nodes {
		if v, ok := n.(*VariableNode); ok && v.Key == key {
			return v
		}
	}
	return nil
}

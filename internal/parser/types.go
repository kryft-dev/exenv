package parser

// FieldType represents the interactive UI field type to render for a variable.
type FieldType int

const (
	FieldText FieldType = iota
	FieldPassword
	FieldBool
	FieldSelect
)

// VariableMeta contains inferred and annotated metadata for an environment variable.
type VariableMeta struct {
	Description   string
	IsSecret      bool
	IsRequired    bool
	FieldType     FieldType
	Options       []string
	HasDynamicRef bool
}

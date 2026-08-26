package parser_test

import (
	"testing"

	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/kryft-dev/exenv/internal/parser"
	"github.com/stretchr/testify/assert"
)

func TestParseMeta_Annotations(t *testing.T) {
	v := &ast.VariableNode{
		Key:   "APP_ENV",
		Value: "dev",
		DocComments: []string{
			"# Application environment",
			"# @options dev,staging,prod",
			"# @required",
		},
	}

	meta := parser.ParseMeta(v)
	assert.Equal(t, "Application environment", meta.Description)
	assert.True(t, meta.IsRequired)
	assert.Equal(t, parser.FieldSelect, meta.FieldType)
	assert.Equal(t, []string{"dev", "staging", "prod"}, meta.Options)
	assert.False(t, meta.IsSecret)
}

func TestParseMeta_SecretHeuristicsAndOverrides(t *testing.T) {
	tests := []struct {
		key      string
		docs     []string
		expected bool
	}{
		{"DB_PASSWORD", nil, true},
		{"STRIPE_SECRET_KEY", nil, true},
		{"JWT_TOKEN", nil, true},
		{"AUTH_CLIENT_SECRET", nil, true},
		{"PRIVATE_KEY", nil, true},
		{"PUBLIC_KEY", []string{"# @public"}, false},
		{"API_KEY", []string{"# @secret"}, true},
		{"PORT", nil, false},
		{"APP_NAME", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			v := &ast.VariableNode{Key: tt.key, DocComments: tt.docs}
			meta := parser.ParseMeta(v)
			assert.Equal(t, tt.expected, meta.IsSecret)
			if meta.IsSecret {
				assert.Equal(t, parser.FieldPassword, meta.FieldType)
			}
		})
	}
}

func TestParseMeta_BoolInference(t *testing.T) {
	v1 := &ast.VariableNode{Key: "DEBUG", Value: "true"}
	meta1 := parser.ParseMeta(v1)
	assert.Equal(t, parser.FieldBool, meta1.FieldType)

	v2 := &ast.VariableNode{Key: "ENABLE_FEATURE", Value: "false"}
	meta2 := parser.ParseMeta(v2)
	assert.Equal(t, parser.FieldBool, meta2.FieldType)

	v3 := &ast.VariableNode{
		Key:         "FLAG",
		Value:       "1",
		DocComments: []string{"# @bool Enable flag"},
	}
	meta3 := parser.ParseMeta(v3)
	assert.Equal(t, parser.FieldBool, meta3.FieldType)
	assert.Equal(t, "Enable flag", meta3.Description)
}

func TestParseMeta_DynamicRefs(t *testing.T) {
	v := &ast.VariableNode{
		Key:   "DATABASE_URL",
		Value: "postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}",
	}
	meta := parser.ParseMeta(v)
	assert.True(t, meta.HasDynamicRef)
}

package ast_test

import (
	"testing"

	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRender_ExactPreservation(t *testing.T) {
	input := `# Top Level Comment

# --- Database Section ---
DB_HOST=localhost
DB_PORT=5432 # PostgreSQL port
export DB_NAME="my_db"
DB_PASS='secret#123'
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	output := ast.Render(file)
	assert.Equal(t, input, output)
}

func TestRender_UpdatedValuesAndAutoQuoting(t *testing.T) {
	input := `# Configuration
PORT=8080
APP_NAME=MyApp
SECRET_KEY=""
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	portVar := file.FindVariable("PORT")
	require.NotNil(t, portVar)
	portVar.Value = "3000"

	// Value with space: should auto-quote
	appVar := file.FindVariable("APP_NAME")
	require.NotNil(t, appVar)
	appVar.Value = "My Super App"

	// Secret key
	secVar := file.FindVariable("SECRET_KEY")
	require.NotNil(t, secVar)
	secVar.Value = "super_secret_token"

	output := ast.Render(file)
	expected := `# Configuration
PORT=3000
APP_NAME="My Super App"
SECRET_KEY="super_secret_token"
`
	assert.Equal(t, expected, output)
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		name     string
		val      string
		style    ast.QuoteStyle
		expected string
	}{
		{"unquoted simple", "hello", ast.QuoteNone, "hello"},
		{"unquoted with space", "hello world", ast.QuoteNone, `"hello world"`},
		{"unquoted with hash", "hello#world", ast.QuoteNone, `"hello#world"`},
		{"single quoted", "hello world", ast.QuoteSingle, `'hello world'`},
		{"double quoted", "hello world", ast.QuoteDouble, `"hello world"`},
		{"double quoted with escape", `hello "world"`, ast.QuoteDouble, `"hello \"world\""`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := ast.FormatValue(tt.val, tt.style)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

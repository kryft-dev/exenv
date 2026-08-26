package ast_test

import (
	"testing"

	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenize_BlankLinesAndComments(t *testing.T) {
	input := `# Top level comment

# --- Section 1: Database ---
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)
	require.Len(t, file.Nodes, 3)

	c1, ok := file.Nodes[0].(*ast.CommentNode)
	require.True(t, ok)
	assert.Equal(t, "# Top level comment", c1.Raw)
	assert.False(t, c1.IsSection)

	_, ok = file.Nodes[1].(*ast.BlankLineNode)
	require.True(t, ok)

	c2, ok := file.Nodes[2].(*ast.CommentNode)
	require.True(t, ok)
	assert.Equal(t, "# --- Section 1: Database ---", c2.Raw)
	assert.True(t, c2.IsSection)
}

func TestTokenize_VariablesWithQuotesAndExports(t *testing.T) {
	input := `
# Server port
PORT=8080 # default port
export HOST="localhost"
APP_NAME='My Application'
EMPTY_UNQUOTED=
EMPTY_QUOTED=""
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	vars := file.Variables()
	require.Len(t, vars, 5)

	// PORT
	assert.Equal(t, "PORT", vars[0].Key)
	assert.Equal(t, "8080", vars[0].Value)
	assert.Equal(t, ast.QuoteNone, vars[0].QuoteStyle)
	assert.False(t, vars[0].HasExport)
	assert.Equal(t, "default port", vars[0].InlineComment)
	assert.Equal(t, []string{"# Server port"}, vars[0].DocComments)

	// HOST
	assert.Equal(t, "HOST", vars[1].Key)
	assert.Equal(t, "localhost", vars[1].Value)
	assert.Equal(t, ast.QuoteDouble, vars[1].QuoteStyle)
	assert.True(t, vars[1].HasExport)

	// APP_NAME
	assert.Equal(t, "APP_NAME", vars[2].Key)
	assert.Equal(t, "My Application", vars[2].Value)
	assert.Equal(t, ast.QuoteSingle, vars[2].QuoteStyle)

	// EMPTY_UNQUOTED
	assert.Equal(t, "EMPTY_UNQUOTED", vars[3].Key)
	assert.Equal(t, "", vars[3].Value)
	assert.Equal(t, ast.QuoteNone, vars[3].QuoteStyle)

	// EMPTY_QUOTED
	assert.Equal(t, "EMPTY_QUOTED", vars[4].Key)
	assert.Equal(t, "", vars[4].Value)
	assert.Equal(t, ast.QuoteDouble, vars[4].QuoteStyle)
}

func TestTokenize_ComplexValuesAndInterpolation(t *testing.T) {
	input := `# Database connection string
DATABASE_URL="postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"
JSON_CONFIG='{"key": "value", "enabled": true}'
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	vars := file.Variables()
	require.Len(t, vars, 2)

	assert.Equal(t, "DATABASE_URL", vars[0].Key)
	assert.Equal(t, "postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable", vars[0].Value)
	assert.Equal(t, ast.QuoteDouble, vars[0].QuoteStyle)
	assert.Equal(t, []string{"# Database connection string"}, vars[0].DocComments)

	assert.Equal(t, "JSON_CONFIG", vars[1].Key)
	assert.Equal(t, `{"key": "value", "enabled": true}`, vars[1].Value)
	assert.Equal(t, ast.QuoteSingle, vars[1].QuoteStyle)
}

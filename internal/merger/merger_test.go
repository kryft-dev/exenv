package merger_test

import (
	"testing"

	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/kryft-dev/exenv/internal/merger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMerge_NoExistingFile(t *testing.T) {
	templateSrc := `# App Settings
PORT=8080
APP_NAME=MyApp
`
	tmpl, err := ast.Tokenize(templateSrc)
	require.NoError(t, err)

	res, err := merger.Merge(tmpl, "", false)
	require.NoError(t, err)

	assert.Equal(t, "8080", res.PrefillValues["PORT"])
	assert.Equal(t, "MyApp", res.PrefillValues["APP_NAME"])
	assert.Equal(t, merger.StatusNew, res.DiffStatuses["PORT"])
	assert.Equal(t, merger.StatusNew, res.DiffStatuses["APP_NAME"])
	assert.Empty(t, res.Orphans)
}

func TestMerge_WithExistingFileAndOrphans(t *testing.T) {
	templateSrc := `
PORT=8080
NEW_VAR=hello
`
	existingSrc := `
PORT=3000
MY_CUSTOM_SECRET=super_secret
`
	tmpl, err := ast.Tokenize(templateSrc)
	require.NoError(t, err)

	res, err := merger.Merge(tmpl, existingSrc, false)
	require.NoError(t, err)

	// PORT should have existing value 3000
	assert.Equal(t, "3000", res.PrefillValues["PORT"])
	assert.Equal(t, merger.StatusUnchanged, res.DiffStatuses["PORT"])

	// NEW_VAR should have template default
	assert.Equal(t, "hello", res.PrefillValues["NEW_VAR"])
	assert.Equal(t, merger.StatusNew, res.DiffStatuses["NEW_VAR"])

	// MY_CUSTOM_SECRET is an orphan
	require.Len(t, res.Orphans, 1)
	assert.Equal(t, "MY_CUSTOM_SECRET", res.Orphans[0].Key)
	assert.Equal(t, "super_secret", res.Orphans[0].Value)
	assert.Equal(t, merger.StatusOrphan, res.DiffStatuses["MY_CUSTOM_SECRET"])
}

func TestMerge_ForceFlag(t *testing.T) {
	templateSrc := `PORT=8080`
	existingSrc := `PORT=3000`

	tmpl, err := ast.Tokenize(templateSrc)
	require.NoError(t, err)

	// force=true should ignore existing value 3000
	res, err := merger.Merge(tmpl, existingSrc, true)
	require.NoError(t, err)

	assert.Equal(t, "8080", res.PrefillValues["PORT"])
	assert.Equal(t, merger.StatusNew, res.DiffStatuses["PORT"])
}

func TestAppendOrphans(t *testing.T) {
	templateSrc := `PORT=8080`
	tmpl, err := ast.Tokenize(templateSrc)
	require.NoError(t, err)

	orphans := []*ast.VariableNode{
		{Key: "CUSTOM_FLAG", Value: "true", QuoteStyle: ast.QuoteNone},
	}

	merger.AppendOrphans(tmpl, orphans)

	rendered := ast.Render(tmpl)
	expected := `PORT=8080

# --- Local / Custom Variables (preserved from previous .env) ---
CUSTOM_FLAG=true
`
	assert.Equal(t, expected, rendered)
}

func TestMerge_ShellEnvInheritance(t *testing.T) {
	templateSrc := `
STRIPE_KEY=
PORT=8080
DATABASE_URL=postgres://localhost/db
`
	existingSrc := `PORT=3000`

	tmpl, err := ast.Tokenize(templateSrc)
	require.NoError(t, err)

	mockEnv := map[string]string{
		"STRIPE_KEY":   "sk_test_mock_123",
		"DATABASE_URL": "postgres://prod-db:5432/app",
	}
	lookup := func(k string) (string, bool) {
		v, ok := mockEnv[k]
		return v, ok
	}

	// Merge with shell lookup enabled
	res, err := merger.MergeWithOptions(tmpl, existingSrc, merger.Options{
		Force:     false,
		IgnoreEnv: false,
		LookupEnv: lookup,
	})
	require.NoError(t, err)

	// STRIPE_KEY should take shell value
	assert.Equal(t, "sk_test_mock_123", res.PrefillValues["STRIPE_KEY"])
	assert.Equal(t, merger.StatusShell, res.DiffStatuses["STRIPE_KEY"])
	assert.Equal(t, "sk_test_mock_123", res.ShellValues["STRIPE_KEY"])

	// PORT should retain existing .env value
	assert.Equal(t, "3000", res.PrefillValues["PORT"])
	assert.Equal(t, merger.StatusUnchanged, res.DiffStatuses["PORT"])

	// DATABASE_URL in template should be overridden by shell env
	assert.Equal(t, "postgres://prod-db:5432/app", res.PrefillValues["DATABASE_URL"])
	assert.Equal(t, merger.StatusShell, res.DiffStatuses["DATABASE_URL"])

	// Test with IgnoreEnv: true
	resNoEnv, err := merger.MergeWithOptions(tmpl, existingSrc, merger.Options{
		Force:     false,
		IgnoreEnv: true,
		LookupEnv: lookup,
	})
	require.NoError(t, err)
	assert.Equal(t, "", resNoEnv.PrefillValues["STRIPE_KEY"])
	assert.Equal(t, merger.StatusNew, resNoEnv.DiffStatuses["STRIPE_KEY"])
	assert.Equal(t, "postgres://localhost/db", resNoEnv.PrefillValues["DATABASE_URL"])
}

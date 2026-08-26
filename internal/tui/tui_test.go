package tui_test

import (
	"testing"

	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/kryft-dev/exenv/internal/merger"
	"github.com/kryft-dev/exenv/internal/tui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildForm_GroupsAndFields(t *testing.T) {
	input := `# --- Section 1: Server ---
PORT=8080
HOST=localhost

# --- Section 2: Database ---
DB_PASS=secret123
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	answers := make(map[string]*string)
	opts := tui.FormOptions{
		ShowSecrets:   false,
		PrefillValues: map[string]string{"PORT": "3000"},
	}

	form, err := tui.BuildForm(file, answers, opts)
	require.NoError(t, err)
	require.NotNil(t, form)

	// Verify answers were pre-populated
	assert.Equal(t, "3000", *answers["PORT"])
	assert.Equal(t, "localhost", *answers["HOST"])
	assert.Equal(t, "secret123", *answers["DB_PASS"])
}

func TestRenderSummaryCard(t *testing.T) {
	input := `
PORT=8080
API_KEY=secret_key
`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	answers := map[string]string{
		"PORT":    "8080",
		"API_KEY": "my_secret_token",
	}

	diffs := map[string]merger.DiffStatus{
		"PORT":    merger.StatusUnchanged,
		"API_KEY": merger.StatusModified,
	}

	// Masked secrets
	card := tui.RenderSummaryCard(file, answers, diffs, false)
	assert.Contains(t, card, "Configuration Summary")
	assert.Contains(t, card, "PORT")
	assert.Contains(t, card, "API_KEY")
	assert.Contains(t, card, "********")
	assert.NotContains(t, card, "my_secret_token")

	// Unmasked secrets
	cardUnmasked := tui.RenderSummaryCard(file, answers, diffs, true)
	assert.Contains(t, cardUnmasked, "my_secret_token")
}

func TestRenderSummaryCard_WithShellStatus(t *testing.T) {
	input := `GITHUB_TOKEN=token123`
	file, err := ast.Tokenize(input)
	require.NoError(t, err)

	answers := map[string]string{"GITHUB_TOKEN": "ghp_mock_token"}
	diffs := map[string]merger.DiffStatus{"GITHUB_TOKEN": merger.StatusShell}

	card := tui.RenderSummaryCard(file, answers, diffs, false)
	assert.Contains(t, card, "SHELL")
	assert.Contains(t, card, "GITHUB_TOKEN")
}

package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/kryft-dev/exenv/internal/merger"
	"github.com/kryft-dev/exenv/internal/parser"
)

// RenderSummaryCard generates a formatted terminal summary card of changes.
func RenderSummaryCard(tmpl *ast.File, answers map[string]string, diffs map[string]merger.DiffStatus, showSecrets bool) string {
	var rows []string

	newCount, modCount, unchCount, shellCount := 0, 0, 0, 0

	for _, v := range tmpl.Variables() {
		status := diffs[v.Key]
		finalVal := answers[v.Key]
		isSec := parser.IsSecretKey(v.Key)

		displayVal := finalVal
		if isSec && !showSecrets && displayVal != "" {
			displayVal = "********"
		}

		var badge string
		switch status {
		case merger.StatusShell:
			badge = BadgeShell.Render("⚡ SHELL")
			shellCount++
		case merger.StatusNew:
			badge = BadgeNew.Render("+ NEW")
			newCount++
		case merger.StatusModified:
			badge = BadgeModified.Render("~ MOD")
			modCount++
		default:
			badge = BadgeUnchanged.Render("= UNCHANGED")
			unchCount++
		}

		row := fmt.Sprintf(" %s  %-24s = %s", badge, v.Key, displayVal)
		rows = append(rows, row)
	}

	header := TitleStyle.Render("Configuration Summary")
	stats := fmt.Sprintf(
		"Total Variables: %d  |  %s  |  %s  |  %s  |  %s",
		len(tmpl.Variables()),
		BadgeShell.Render(fmt.Sprintf("%d Shell", shellCount)),
		SuccessStyle.Render(fmt.Sprintf("%d New", newCount)),
		WarningStyle.Render(fmt.Sprintf("%d Modified", modCount)),
		MutedStyle.Render(fmt.Sprintf("%d Unchanged", unchCount)),
	)

	body := strings.Join(rows, "\n")
	cardContent := fmt.Sprintf("%s\n%s\n\n%s", header, stats, body)
	return CardStyle.Render(cardContent)
}

// ConfirmWrite asks the user whether to proceed with writing the target file.
func ConfirmWrite(targetPath string) (bool, error) {
	var confirmed bool
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Write configuration to %s?", targetPath)).
				Description("This will save the environment variables to disk").
				Affirmative("Yes, write .env").
				Negative("Cancel").
				Value(&confirmed),
		),
	)

	if err := form.Run(); err != nil {
		return false, err
	}
	return confirmed, nil
}

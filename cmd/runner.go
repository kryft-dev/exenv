package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kryft-dev/exenv/internal/ast"
	"github.com/kryft-dev/exenv/internal/backup"
	"github.com/kryft-dev/exenv/internal/merger"
	"github.com/kryft-dev/exenv/internal/parser"
	"github.com/kryft-dev/exenv/internal/tui"
)

// Run executes the complete exenv processing pipeline.
func Run(cfg *Config, stdout, stderr io.Writer) error {
	tmplPath, targetPath, err := resolveSourceAndTarget(cfg)
	if err != nil {
		return err
	}

	tmplData, err := os.ReadFile(tmplPath)
	if err != nil {
		return fmt.Errorf("failed to read template file: %w", err)
	}

	tmpl, err := ast.Tokenize(string(tmplData))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	var existingSrc string
	if exData, err := os.ReadFile(targetPath); err == nil {
		existingSrc = string(exData)
	}

	mergeRes, err := merger.MergeWithOptions(tmpl, existingSrc, merger.Options{
		Force:     cfg.Force,
		IgnoreEnv: cfg.NoEnv,
		LookupEnv: os.LookupEnv,
	})
	if err != nil {
		return fmt.Errorf("failed to merge with existing .env: %w", err)
	}

	answers, err := collectAnswers(tmpl, mergeRes, cfg)
	if err != nil {
		return err
	}

	for _, v := range tmpl.Variables() {
		if ans, ok := answers[v.Key]; ok {
			if v.Value != ans && mergeRes.DiffStatuses[v.Key] == merger.StatusUnchanged {
				mergeRes.DiffStatuses[v.Key] = merger.StatusModified
			}
			v.Value = ans
		}
	}

	merger.AppendOrphans(tmpl, mergeRes.Orphans)
	rendered := ast.Render(tmpl)

	if cfg.DryRun {
		fmt.Fprint(stdout, rendered)
		return nil
	}

	if !cfg.Yes && !cfg.Defaults {
		card := tui.RenderSummaryCard(tmpl, answers, mergeRes.DiffStatuses, cfg.ShowSecrets)
		fmt.Fprintln(stdout, card)

		confirmed, err := tui.ConfirmWrite(targetPath)
		if err != nil || !confirmed {
			fmt.Fprintln(stdout, "Operation cancelled. No files were written.")
			return nil
		}
	}

	if err := backup.WriteFile(targetPath, rendered, !cfg.NoBackup); err != nil {
		return fmt.Errorf("failed to write %s: %w", targetPath, err)
	}

	fmt.Fprintf(stdout, "%s Successfully wrote %d variables to %s\n",
		tui.SuccessStyle.Render("✓"), len(tmpl.Variables()), targetPath)
	if len(mergeRes.Orphans) > 0 {
		fmt.Fprintf(stdout, "  %s Preserved %d custom/local variables\n",
			tui.InfoStyle.Render("ℹ"), len(mergeRes.Orphans))
	}

	return nil
}

func collectAnswers(tmpl *ast.File, mergeRes *merger.Result, cfg *Config) (map[string]string, error) {
	answers := make(map[string]string)

	if cfg.Defaults {
		for _, v := range tmpl.Variables() {
			meta := parser.ParseMeta(v)
			val := mergeRes.PrefillValues[v.Key]
			if meta.IsRequired && strings.TrimSpace(val) == "" {
				return nil, fmt.Errorf("required variable %s has no default value and cannot be set in non-interactive mode", v.Key)
			}
			answers[v.Key] = val
		}
		return answers, nil
	}

	formAnswers := make(map[string]*string)
	form, err := tui.BuildForm(tmpl, formAnswers, tui.FormOptions{
		ShowSecrets:   cfg.ShowSecrets,
		PrefillValues: mergeRes.PrefillValues,
		ShellValues:   mergeRes.ShellValues,
	})
	if err != nil {
		return nil, err
	}

	if err := form.Run(); err != nil {
		return nil, err
	}

	for k, ptr := range formAnswers {
		if ptr != nil {
			answers[k] = *ptr
		}
	}

	return answers, nil
}

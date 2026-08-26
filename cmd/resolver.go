package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kryft-dev/exenv/internal/discovery"
	"github.com/kryft-dev/exenv/internal/tui"
)

func resolveSourceAndTarget(cfg *Config) (string, string, error) {
	var templatePath string
	var defaultTarget string

	if cfg.Source != "" {
		info, err := os.Stat(cfg.Source)
		if err != nil {
			return "", "", fmt.Errorf("source template not found: %s", cfg.Source)
		}
		if info.IsDir() {
			return "", "", fmt.Errorf("source path is a directory, not a file: %s", cfg.Source)
		}
		templatePath = cfg.Source
		defaultTarget = filepath.Join(filepath.Dir(templatePath), ".env")
	} else {
		candidates, err := discovery.Discover(discovery.Options{
			RootDir:          ".",
			RespectGitignore: !cfg.NoIgnore,
			MaxDepth:         cfg.MaxDepth,
		})
		if err != nil {
			return "", "", err
		}
		if len(candidates) == 0 {
			return "", "", errors.New("no environment template file (.env.example or similar) found in current directory or subdirectories")
		}

		var chosen *discovery.Candidate
		if len(candidates) == 1 || cfg.Defaults {
			chosen = &candidates[0]
		} else {
			sel, err := tui.SelectCandidate(candidates)
			if err != nil {
				return "", "", err
			}
			chosen = sel
		}

		templatePath = chosen.Path
		defaultTarget = chosen.TargetEnvPath
	}

	targetPath := defaultTarget
	if cfg.Out != "" {
		targetPath = cfg.Out
	}

	return templatePath, targetPath, nil
}

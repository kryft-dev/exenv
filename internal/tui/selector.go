package tui

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/kryft-dev/exenv/internal/discovery"
)

var ErrNoCandidates = errors.New("no environment template files found")

// SelectCandidate prompts the user to select from multiple discovered templates.
func SelectCandidate(candidates []discovery.Candidate) (*discovery.Candidate, error) {
	if len(candidates) == 0 {
		return nil, ErrNoCandidates
	}
	if len(candidates) == 1 {
		return &candidates[0], nil
	}

	var options []huh.Option[string]
	candMap := make(map[string]*discovery.Candidate)

	for i := range candidates {
		c := &candidates[i]
		label := fmt.Sprintf("%s  (dir: %s)", c.RelPath, c.Dir)
		options = append(options, huh.NewOption(label, c.Path))
		candMap[c.Path] = c
	}

	var selectedPath string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Multiple environment templates found. Which one would you like to use?").
				Description("Select a template file to configure").
				Options(options...).
				Value(&selectedPath),
		),
	)

	if err := form.Run(); err != nil {
		return nil, err
	}

	selected, ok := candMap[selectedPath]
	if !ok {
		return nil, errors.New("invalid selection")
	}

	return selected, nil
}

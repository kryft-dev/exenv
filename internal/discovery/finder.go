package discovery

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type dirItem struct {
	path  string
	depth int
}

// Discover searches the directory tree breadth-first for environment template files.
func Discover(opts Options) ([]Candidate, error) {
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 5
	}
	if opts.RootDir == "" {
		opts.RootDir = "."
	}

	var matcher *IgnoreMatcher
	if opts.RespectGitignore {
		m, err := NewIgnoreMatcher(opts.RootDir)
		if err != nil {
			return nil, err
		}
		matcher = m
	}

	var candidates []Candidate
	queue := []dirItem{{path: opts.RootDir, depth: 0}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		entries, err := os.ReadDir(curr.path)
		if err != nil {
			continue // Skip unreadable directories
		}

		for _, entry := range entries {
			fullPath := filepath.Join(curr.path, entry.Name())
			relPath, err := filepath.Rel(opts.RootDir, fullPath)
			if err != nil {
				relPath = fullPath
			}

			if entry.IsDir() {
				if shouldSkipDir(entry.Name(), relPath, curr.depth, opts, matcher) {
					continue
				}
				queue = append(queue, dirItem{path: fullPath, depth: curr.depth + 1})
				continue
			}

			if IsTemplateFile(entry.Name()) {
				if opts.RespectGitignore && matcher != nil && matcher.Matches(relPath) {
					continue
				}

				targetEnv := filepath.Join(curr.path, ".env")
				candidates = append(candidates, Candidate{
					Path:          fullPath,
					RelPath:       relPath,
					Dir:           curr.path,
					TargetEnvPath: targetEnv,
					Depth:         curr.depth,
				})
			}
		}
	}

	sortCandidates(candidates)
	return candidates, nil
}

func shouldSkipDir(name, relPath string, depth int, opts Options, matcher *IgnoreMatcher) bool {
	if depth >= opts.MaxDepth {
		return true
	}
	if IsBuiltinExcludedDir(name) {
		return true
	}
	for _, excl := range opts.CustomExclusions {
		if strings.EqualFold(name, excl) {
			return true
		}
	}
	if opts.RespectGitignore && matcher != nil && matcher.Matches(relPath) {
		return true
	}
	return false
}

func sortCandidates(c []Candidate) {
	sort.Slice(c, func(i, j int) bool {
		if c[i].Depth != c[j].Depth {
			return c[i].Depth < c[j].Depth
		}
		return c[i].RelPath < c[j].RelPath
	})
}

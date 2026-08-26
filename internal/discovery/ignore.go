package discovery

import (
	"os"
	"path/filepath"

	ignore "github.com/sabhiram/go-gitignore"
)

// IgnoreMatcher evaluates whether relative paths should be ignored.
type IgnoreMatcher struct {
	ignorer *ignore.GitIgnore
}

// NewIgnoreMatcher creates a matcher by reading the .gitignore in rootDir.
func NewIgnoreMatcher(rootDir string) (*IgnoreMatcher, error) {
	gitIgnorePath := filepath.Join(rootDir, ".gitignore")
	if _, err := os.Stat(gitIgnorePath); os.IsNotExist(err) {
		return &IgnoreMatcher{}, nil
	}

	ignorer, err := ignore.CompileIgnoreFile(gitIgnorePath)
	if err != nil {
		return nil, err
	}

	return &IgnoreMatcher{ignorer: ignorer}, nil
}

// Matches returns true if the relative path is ignored by gitignore.
func (m *IgnoreMatcher) Matches(relPath string) bool {
	if m == nil || m.ignorer == nil {
		return false
	}
	return m.ignorer.MatchesPath(relPath)
}

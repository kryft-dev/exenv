package discovery_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kryft-dev/exenv/internal/discovery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscover_BasicAndDepthOrdering(t *testing.T) {
	tmpDir := t.TempDir()

	// Root template
	rootFile := filepath.Join(tmpDir, ".env.example")
	require.NoError(t, os.WriteFile(rootFile, []byte("FOO=bar"), 0644))

	// Sub-service template (depth 1)
	subDir := filepath.Join(tmpDir, "services", "api")
	require.NoError(t, os.MkdirAll(subDir, 0755))
	subFile := filepath.Join(subDir, ".env.sample")
	require.NoError(t, os.WriteFile(subFile, []byte("API_KEY=xyz"), 0644))

	// Deep template (depth 3)
	deepDir := filepath.Join(tmpDir, "a", "b", "c")
	require.NoError(t, os.MkdirAll(deepDir, 0755))
	deepFile := filepath.Join(deepDir, ".env.template")
	require.NoError(t, os.WriteFile(deepFile, []byte("DEEP=true"), 0644))

	opts := discovery.Options{
		RootDir:          tmpDir,
		RespectGitignore: true,
		MaxDepth:         5,
	}

	candidates, err := discovery.Discover(opts)
	require.NoError(t, err)
	require.Len(t, candidates, 3)

	assert.Equal(t, ".env.example", candidates[0].RelPath)
	assert.Equal(t, filepath.Join("services", "api", ".env.sample"), candidates[1].RelPath)
	assert.Equal(t, filepath.Join("a", "b", "c", ".env.template"), candidates[2].RelPath)
}

func TestDiscover_RespectsGitignoreAndExclusions(t *testing.T) {
	tmpDir := t.TempDir()

	// Root .gitignore
	gitignore := filepath.Join(tmpDir, ".gitignore")
	require.NoError(t, os.WriteFile(gitignore, []byte("secret_dir/\n*.ignored.example\n"), 0644))

	// Valid template
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, ".env.example"), []byte("OK=1"), 0644))

	// Ignored by gitignore dir
	secretDir := filepath.Join(tmpDir, "secret_dir")
	require.NoError(t, os.MkdirAll(secretDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(secretDir, ".env.example"), []byte("NO=1"), 0644))

	// Ignored by pattern
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, ".env.ignored.example"), []byte("NO=2"), 0644))

	// Built-in exclusion (node_modules)
	nodeModules := filepath.Join(tmpDir, "node_modules", "pkg")
	require.NoError(t, os.MkdirAll(nodeModules, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(nodeModules, ".env.example"), []byte("NO=3"), 0644))

	// With gitignore enabled
	opts := discovery.Options{
		RootDir:          tmpDir,
		RespectGitignore: true,
		MaxDepth:         5,
	}
	candidates, err := discovery.Discover(opts)
	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, ".env.example", candidates[0].RelPath)

	// With gitignore disabled (still excludes node_modules)
	optsNoIgnore := discovery.Options{
		RootDir:          tmpDir,
		RespectGitignore: false,
		MaxDepth:         5,
	}
	candidatesNoIgnore, err := discovery.Discover(optsNoIgnore)
	require.NoError(t, err)
	require.Len(t, candidatesNoIgnore, 3)
}

func TestDiscover_MaxDepthEnforcement(t *testing.T) {
	tmpDir := t.TempDir()

	d1 := filepath.Join(tmpDir, "level1")
	d2 := filepath.Join(d1, "level2")
	d3 := filepath.Join(d2, "level3")
	require.NoError(t, os.MkdirAll(d3, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(d1, ".env.example"), []byte("L1=1"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(d3, ".env.example"), []byte("L3=1"), 0644))

	opts := discovery.Options{
		RootDir:          tmpDir,
		RespectGitignore: true,
		MaxDepth:         1,
	}

	candidates, err := discovery.Discover(opts)
	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, filepath.Join("level1", ".env.example"), candidates[0].RelPath)
}

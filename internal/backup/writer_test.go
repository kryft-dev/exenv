package backup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kryft-dev/exenv/internal/backup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteFile_NewFilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "nested", ".env")

	err := backup.WriteFile(target, "PORT=8080\n", false)
	require.NoError(t, err)

	info, err := os.Stat(target)
	require.NoError(t, err)

	// Mode should be 0600
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())

	content, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "PORT=8080\n", string(content))
}

func TestWriteFile_BackupRotation(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, ".env")
	bakPath := filepath.Join(tmpDir, ".env.bak")

	// Create initial file
	require.NoError(t, os.WriteFile(target, []byte("OLD_VAL=1\n"), 0644))

	// Overwrite with backup enabled
	err := backup.WriteFile(target, "NEW_VAL=2\n", true)
	require.NoError(t, err)

	// Check .env
	content, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "NEW_VAL=2\n", string(content))

	// Check .env.bak
	bakContent, err := os.ReadFile(bakPath)
	require.NoError(t, err)
	assert.Equal(t, "OLD_VAL=1\n", string(bakContent))
}

func TestWriteFile_BackupDisabled(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, ".env")
	bakPath := filepath.Join(tmpDir, ".env.bak")

	require.NoError(t, os.WriteFile(target, []byte("OLD=1\n"), 0644))

	err := backup.WriteFile(target, "NEW=2\n", false)
	require.NoError(t, err)

	_, err = os.Stat(bakPath)
	assert.True(t, os.IsNotExist(err))
}

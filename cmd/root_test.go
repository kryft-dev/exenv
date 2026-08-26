package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/kryft-dev/exenv/cmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCmd_NonInteractiveDefaultsAndDryRun(t *testing.T) {
	tmpDir := t.TempDir()
	tmplPath := filepath.Join(tmpDir, ".env.example")
	tmplContent := `# Configuration
PORT=8080
APP_NAME="My App"
`
	require.NoError(t, os.WriteFile(tmplPath, []byte(tmplContent), 0644))

	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)

	root := cmd.NewRootCmd()
	root.SetOut(outBuf)
	root.SetErr(errBuf)
	root.SetArgs([]string{
		"-s", tmplPath,
		"-d",        // defaults / non-interactive
		"--dry-run", // print to stdout
	})

	err := root.Execute()
	require.NoError(t, err)

	outStr := outBuf.String()
	assert.Contains(t, outStr, "PORT=8080")
	assert.Contains(t, outStr, `APP_NAME="My App"`)
}

func TestRootCmd_NonInteractiveWriteToFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmplPath := filepath.Join(tmpDir, ".env.example")
	outPath := filepath.Join(tmpDir, ".env")

	tmplContent := `PORT=9000`
	require.NoError(t, os.WriteFile(tmplPath, []byte(tmplContent), 0644))

	root := cmd.NewRootCmd()
	root.SetArgs([]string{
		"-s", tmplPath,
		"-o", outPath,
		"-d",
		"-y",
	})

	err := root.Execute()
	require.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Equal(t, "PORT=9000\n", string(data))
}

func TestRootCmd_PositionalArgs(t *testing.T) {
	tmpDir := t.TempDir()
	tmplPath := filepath.Join(tmpDir, "custom.env.sample")
	outPath := filepath.Join(tmpDir, "custom.env")

	require.NoError(t, os.WriteFile(tmplPath, []byte("VAR=123\n"), 0644))

	root := cmd.NewRootCmd()
	root.SetArgs([]string{
		tmplPath,
		outPath,
		"-d",
	})

	err := root.Execute()
	require.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Equal(t, "VAR=123\n", string(data))
}

func TestRootCmd_RequiredWithoutDefaultFailsInDefaultsMode(t *testing.T) {
	tmpDir := t.TempDir()
	tmplPath := filepath.Join(tmpDir, ".env.example")

	tmplContent := `# @required
SECRET_TOKEN=
`
	require.NoError(t, os.WriteFile(tmplPath, []byte(tmplContent), 0644))

	root := cmd.NewRootCmd()
	root.SetArgs([]string{
		"-s", tmplPath,
		"-d",
	})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required variable SECRET_TOKEN has no default value")
}

func TestRootCmd_ShellEnvInheritanceAndNoEnvFlag(t *testing.T) {
	t.Setenv("APP_SECRET_KEY", "shell_injected_secret_456")

	tmpDir := t.TempDir()
	tmplPath := filepath.Join(tmpDir, ".env.example")
	tmplContent := `APP_SECRET_KEY=`
	require.NoError(t, os.WriteFile(tmplPath, []byte(tmplContent), 0644))

	// 1. With default shell inheritance
	outBuf1 := new(bytes.Buffer)
	root1 := cmd.NewRootCmd()
	root1.SetOut(outBuf1)
	root1.SetArgs([]string{
		"-s", tmplPath,
		"-d",
		"--dry-run",
	})
	err := root1.Execute()
	require.NoError(t, err)
	assert.Contains(t, outBuf1.String(), "APP_SECRET_KEY=shell_injected_secret_456")

	// 2. With --no-env flag
	outBuf2 := new(bytes.Buffer)
	root2 := cmd.NewRootCmd()
	root2.SetOut(outBuf2)
	root2.SetArgs([]string{
		"-s", tmplPath,
		"-d",
		"--no-env",
		"--dry-run",
	})
	err = root2.Execute()
	require.NoError(t, err)
	assert.Contains(t, outBuf2.String(), "APP_SECRET_KEY=\n")
	assert.NotContains(t, outBuf2.String(), "shell_injected_secret_456")
}

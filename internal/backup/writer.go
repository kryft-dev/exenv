package backup

import (
	"os"
	"path/filepath"
)

// DefaultFilePerms is 0600 (owner read/write only) to protect secrets in .env files.
const DefaultFilePerms os.FileMode = 0600

// WriteFile writes content to targetPath, optionally creating a .bak copy if target exists.
func WriteFile(targetPath string, content string, createBackup bool) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	perms := DefaultFilePerms
	info, err := os.Stat(targetPath)
	exists := err == nil && !info.IsDir()

	if exists {
		perms = info.Mode().Perm()
		if createBackup {
			bakPath := targetPath + ".bak"
			existingData, readErr := os.ReadFile(targetPath)
			if readErr != nil {
				return readErr
			}
			if writeErr := os.WriteFile(bakPath, existingData, perms); writeErr != nil {
				return writeErr
			}
		}
	}

	return writeAtomic(targetPath, []byte(content), perms)
}

func writeAtomic(targetPath string, data []byte, perms os.FileMode) error {
	dir := filepath.Dir(targetPath)
	tmpFile, err := os.CreateTemp(dir, "exenv-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmpFile.Chmod(perms); err != nil {
		tmpFile.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	return os.Rename(tmpName, targetPath)
}

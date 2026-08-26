package discovery

import (
	"path/filepath"
	"strings"
)

var exactTemplateNames = map[string]bool{
	".env.example":  true,
	".env.sample":   true,
	".env.template": true,
	".env.dist":     true,
	".env.default":  true,
	"example.env":   true,
	"sample.env":    true,
	"template.env":  true,
}

var builtinExcludedDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	".next":        true,
	".nuxt":        true,
	"dist":         true,
	"build":        true,
	"out":          true,
	"target":       true,
	".terraform":   true,
	".turbo":       true,
}

// IsTemplateFile checks if a filename matches standard environment template patterns.
func IsTemplateFile(name string) bool {
	lower := strings.ToLower(name)
	if exactTemplateNames[lower] {
		return true
	}

	if strings.HasPrefix(lower, ".env.") {
		ext := filepath.Ext(lower)
		if ext == ".example" || ext == ".sample" || ext == ".template" || ext == ".dist" {
			return true
		}
	}

	return false
}

// IsBuiltinExcludedDir checks if a directory is a standard dependency/build directory.
func IsBuiltinExcludedDir(name string) bool {
	return builtinExcludedDirs[name]
}

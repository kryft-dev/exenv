package discovery

// Options configures the template discovery engine.
type Options struct {
	RootDir          string
	RespectGitignore bool
	MaxDepth         int
	CustomExclusions []string
}

// Candidate represents a discovered environment template file.
type Candidate struct {
	Path          string // Absolute or working path to template
	RelPath       string // Path relative to RootDir
	Dir           string // Directory containing the template
	TargetEnvPath string // Default target .env file in the same directory
	Depth         int    // Directory depth relative to RootDir
}

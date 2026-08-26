package cmd

// Config contains all runtime settings provided via CLI flags and arguments.
type Config struct {
	Source      string
	Out         string
	Force       bool
	Defaults    bool
	Yes         bool
	DryRun      bool
	NoIgnore    bool
	NoBackup    bool
	NoEnv       bool
	MaxDepth    int
	ShowSecrets bool
}

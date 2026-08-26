package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var Version = "0.1.0"

// NewRootCmd constructs the primary exenv cobra CLI command.
func NewRootCmd() *cobra.Command {
	cfg := Config{MaxDepth: 5}

	rootCmd := &cobra.Command{
		Use:   "exenv [template-path] [output-path]",
		Short: "Interactive .env generator from example templates",
		Long: `exenv searches for .env.example (or similar) files and interactively
converts them into .env files with comment guidance, validation, and merge safety.`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 && cfg.Source == "" {
				cfg.Source = args[0]
			}
			if len(args) > 1 && cfg.Out == "" {
				cfg.Out = args[1]
			}

			return Run(&cfg, cmd.OutOrStdout(), cmd.ErrOrStderr())
		},
	}

	f := rootCmd.Flags()
	f.StringVarP(&cfg.Source, "source", "s", "", "Path to source template file (e.g. .env.example)")
	f.StringVarP(&cfg.Out, "out", "o", "", "Path to output file (default: .env in template directory)")
	f.BoolVarP(&cfg.Force, "force", "f", false, "Overwrite existing .env without pre-filling current values")
	f.BoolVarP(&cfg.Defaults, "defaults", "d", false, "Non-interactive mode (accept all default values)")
	f.BoolVarP(&cfg.Yes, "yes", "y", false, "Skip final review confirmation prompt")
	f.BoolVar(&cfg.DryRun, "dry-run", false, "Print generated output to stdout instead of writing to disk")
	f.BoolVar(&cfg.NoIgnore, "no-ignore", false, "Do not respect .gitignore when searching directories")
	f.BoolVar(&cfg.NoBackup, "no-backup", false, "Do not create .env.bak when overwriting an existing .env")
	f.IntVar(&cfg.MaxDepth, "max-depth", 5, "Maximum directory search depth")
	f.BoolVar(&cfg.ShowSecrets, "show-secrets", false, "Display secret values in plain text")
	f.BoolVar(&cfg.NoEnv, "no-env", false, "Do not inherit environment variables from current shell session")

	rootCmd.Version = Version
	return rootCmd
}

// Execute is the main CLI entrypoint.
func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

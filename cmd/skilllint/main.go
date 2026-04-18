// Command skilllint is the CLI for github.com/bueti/skilllint.
//
//	skilllint lint ./skills
//	skilllint rules
//	skilllint config init
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/bueti/skilllint"
	_ "github.com/bueti/skilllint/rules"
	"github.com/spf13/cobra"
)

// errLintFailed is returned by the lint subcommand to distinguish a
// real "issues were found" exit (1) from a usage or IO error (2).
var errLintFailed = errors.New("lint failed")

// version is set via -ldflags at release time; left as "dev" for local builds.
var version = "dev"

func main() {
	root := newRoot()
	if err := root.Execute(); err != nil {
		if errors.Is(err, errLintFailed) {
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "skilllint:", err)
		os.Exit(2)
	}
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "skilllint",
		Short:         "Lint agent skill files (SKILL.md)",
		Long:          "skilllint validates SKILL.md files against the agentskills.io specification and a set of quality rules. Run `skilllint rules` to list all checks.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
	}
	root.AddCommand(newLintCmd())
	root.AddCommand(newRulesCmd())
	root.AddCommand(newConfigCmd())
	return root
}

func newLintCmd() *cobra.Command {
	var (
		format     string
		strict     bool
		configPath string
	)
	cmd := &cobra.Command{
		Use:   "lint [PATH...]",
		Short: "Lint SKILL.md files under the given paths (default: current directory)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				args = []string{"."}
			}
			startDir, err := os.Getwd()
			if err != nil {
				return err
			}
			resolved := configPath
			if resolved == "" {
				resolved = skilllint.FindConfig(startDir)
			}
			cfg, err := skilllint.LoadConfig(resolved)
			if err != nil {
				return err
			}
			linter := skilllint.New(skilllint.WithConfig(cfg))

			var all []skilllint.Issue
			for _, arg := range args {
				info, err := os.Stat(arg)
				if err != nil {
					return fmt.Errorf("lint: %w", err)
				}
				if info.IsDir() {
					issues, err := linter.LintDir(arg)
					if err != nil {
						return err
					}
					all = append(all, issues...)
				} else {
					issues, err := linter.LintFile(arg)
					if err != nil {
						return err
					}
					all = append(all, issues...)
				}
			}

			f := skilllint.Format(format)
			if err := skilllint.Write(cmd.OutOrStdout(), all, f); err != nil {
				return err
			}

			if skilllint.HasErrors(all) {
				return errLintFailed
			}
			if strict && skilllint.HasWarnings(all) {
				return errLintFailed
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "text", "output format: text, json, github-actions")
	cmd.Flags().BoolVar(&strict, "strict", false, "treat warnings as errors (exit non-zero on any finding)")
	cmd.Flags().StringVar(&configPath, "config", "", "path to .skilllint.yaml (default: search upward from CWD)")
	return cmd
}

func newRulesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rules",
		Short: "List all registered rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Printf("%-28s %-8s %s\n", "ID", "DEFAULT", "TITLE")
			for _, r := range skilllint.Rules() {
				cmd.Printf("%-28s %-8s %s\n", r.ID, r.Default, r.Title)
			}
			return nil
		},
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "show RULE",
		Short: "Show the detailed description of a rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, ok := skilllint.Lookup(args[0])
			if !ok {
				return fmt.Errorf("unknown rule: %s", args[0])
			}
			cmd.Printf("rule:        %s\n", r.ID)
			cmd.Printf("title:       %s\n", r.Title)
			cmd.Printf("default:     %s\n", r.Default)
			cmd.Println()
			cmd.Println(r.Description)
			return nil
		},
	})
	return cmd
}

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage .skilllint.yaml",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Write a starter .skilllint.yaml to the current directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			const path = ".skilllint.yaml"
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", path)
			}
			if err := os.WriteFile(path, []byte(starterConfig), 0o644); err != nil {
				return err
			}
			cmd.Printf("wrote %s\n", path)
			return nil
		},
	})
	return cmd
}

const starterConfig = `# skilllint configuration
# See 'skilllint rules' for every rule and its default severity.
# 'skilllint rules show RULE' shows the rationale for any one rule.
#
# Each rule accepts either a bare severity:
#   rules:
#     name-length: error
# Or an object with severity + rule-specific options:
#   rules:
#     description-too-short:
#       severity: warning
#       min: 80
#
# Use 'suppress' to disable rules for specific files:
#   suppress:
#     - path: skills/experimental/**
#       rules: [trigger-missing]

rules: {}
suppress: []
`

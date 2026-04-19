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
		fix        bool
		fixCheck   bool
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

			if fix {
				return runFix(cmd, linter, args, fixCheck, skilllint.Format(format), strict)
			}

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
	cmd.Flags().BoolVar(&fix, "fix", false, "apply available fixes to files in place")
	cmd.Flags().BoolVar(&fixCheck, "check", false, "with --fix, preview changes without writing them")
	cmd.Flags().StringVar(&configPath, "config", "", "path to .skilllint.yaml (default: search upward from CWD)")
	return cmd
}

// runFix handles the --fix branch of the lint command. It collects every
// FixResult, prints a one-line-per-touched-file summary, then emits the
// remaining issues through the normal formatter so CI pipelines still see
// what couldn't be auto-repaired.
func runFix(cmd *cobra.Command, linter *skilllint.Linter, args []string, dryRun bool, format skilllint.Format, strict bool) error {
	opts := skilllint.FixOptions{DryRun: dryRun}
	var results []skilllint.FixResult
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return fmt.Errorf("lint --fix: %w", err)
		}
		if info.IsDir() {
			r, err := linter.FixDir(arg, opts)
			if err != nil {
				return err
			}
			results = append(results, r...)
		} else {
			r, err := linter.FixFile(arg, opts)
			if err != nil {
				return err
			}
			if r.Fixes > 0 || len(r.Remaining) > 0 {
				results = append(results, r)
			}
		}
	}

	totalFixes := 0
	var remaining []skilllint.Issue
	for _, r := range results {
		if r.Fixes > 0 {
			verb := "fixed"
			if dryRun {
				verb = "would fix"
			}
			cmd.Printf("%s %s (%d fix%s)\n", verb, r.Source, r.Fixes, plural(r.Fixes))
			totalFixes += r.Fixes
		}
		remaining = append(remaining, r.Remaining...)
	}
	if totalFixes == 0 && len(remaining) == 0 {
		cmd.Println("no issues")
	} else if len(remaining) > 0 {
		cmd.Println()
		if err := skilllint.Write(cmd.OutOrStdout(), remaining, format); err != nil {
			return err
		}
	}

	if skilllint.HasErrors(remaining) {
		return errLintFailed
	}
	if strict && skilllint.HasWarnings(remaining) {
		return errLintFailed
	}
	return nil
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "es"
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

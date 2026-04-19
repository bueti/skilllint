# Changelog

All notable changes to this project are documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [SemVer](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] — 2026-04-19

### Added

- **Fix API.** `Issue.Fix []Edit` carries optional mechanical repairs attached to the issue that prompted them. Rules opt in per-finding — a rule can emit one fixable issue alongside other report-only issues. `Edit` is a byte-range replacement against the original file bytes (`ctx.Skill.Raw`), the same shape ruff and LSP use.
- **`ApplyFixes(data, edits)`** validates offsets, rejects overlaps, sorts by `StartByte` descending, and returns the rewritten bytes. Public so third-party tools can apply edits produced by programmatic lint runs.
- **`Linter.FixFile` and `Linter.FixDir`** iterate lint → apply → re-parse until no progress is made or a 5-iteration cap is hit. Returns a `FixResult` per touched file with counts and remaining issues.
- **`skilllint lint --fix`** applies available fixes to files in place. Pair with `--check` to preview edits without writing.
- **Three rule fixers**:
  - `name-format` slugifies the offending `name`: lowercase, collapse disallowed chars to `-`, trim edges and consecutive hyphens.
  - `trigger-double-prefix` strips the redundant `Use when the user asks to ` that a generator appended twice, plus collapses the related `..` double-period artefact.
  - `heading-level-jumps` renumbers only the first jumped heading per iteration (`H3` after `H1` → `H2`). Cascading jumps resolve across the fix loop.

### Notes

Rules without mechanical fixes (`name-matches-dir`, `description-too-short`, `description-vague`, all body-size rules, `script-exists`, `orphaned-file`) stay report-only — the choice of what to change is an author decision.

## [0.2.0] — 2026-04-19

### Changed (breaking, library only)

- **`SeverityUnset` is now the zero value of `Severity`** (was `SeverityOff`). The constant block is `SeverityUnset, SeverityOff, SeverityWarning, SeverityError` — everyone shifts up by one. A rule that forgets to set `Rule.Default` was previously silent; now `skilllint.Register` panics on `SeverityUnset` at boot. External rule authors whose rules already declared a default explicitly aren't affected. Config files are unaffected (YAML values are parsed by string).

### Fixed

- **`ParseSeverity` fails closed on typos.** Previously an unknown severity returned `SeverityOff` alongside an error — a caller that ignored the error would silently disable the rule. It now returns `SeverityUnset`, so ignoring the error still produces a loud, non-rule-disabling value downstream.

### Added

- **Inline disable directives.** Embed `<!-- skilllint:disable rule-id[,rule-id] -->` anywhere in a SKILL.md body to suppress the named rules for that file. Comma and whitespace both separate IDs; the directive keyword is case-insensitive; malformed directives fail silently rather than disabling anything. File-wide scoping only for now — per-line suppressions can come later if demand materializes.

## [0.1.0] — 2026-04-18

### Added

- Initial release.
- Parser for SKILL.md files: YAML frontmatter (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`) plus Markdown body, with line-number preservation for body-scoped findings.
- Rule registry with `skilllint.Register` / `Rules` / `Lookup` — matches the `database/sql` driver pattern. Built-in rules self-register from `github.com/bueti/skilllint/rules`.
- 16 built-in rules split into four categories:
  - **Spec hard limits** (errors): `name-empty`, `name-length`, `name-format`, `name-matches-dir`, `description-empty`, `description-length`, `compatibility-length`, `trigger-double-prefix`.
  - **Spec soft limits** (warnings): `body-tokens`, `body-lines`.
  - **Quality** (warnings): `description-too-short` (with `min` option), `description-vague`, `trigger-missing`, `heading-level-jumps`.
  - **Structural** (warnings): `script-exists`, `orphaned-file`.
- Config loader for `.skilllint.yaml` with per-rule severity overrides (bare string or object form), rule-specific options, and per-path suppression. Walks upward from CWD to find the file.
- Three output formats: `text` (default), `json` (for CI pipelines), `github-actions` (inline annotations on pull requests).
- CLI: `skilllint lint [PATH...]`, `skilllint rules [show RULE]`, `skilllint config init`, `--strict` / `--format` / `--config` flags. Distinct exit codes for lint findings (1) and usage errors (2).
- MIT license.

[Unreleased]: https://github.com/bueti/skilllint/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/bueti/skilllint/releases/tag/v0.3.0
[0.2.0]: https://github.com/bueti/skilllint/releases/tag/v0.2.0
[0.1.0]: https://github.com/bueti/skilllint/releases/tag/v0.1.0

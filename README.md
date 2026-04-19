# skilllint

A Go linter for agent skill files (`SKILL.md`) following the [agentskills.io specification](https://agentskills.io/specification). Named rules, per-rule severity, config-driven enable/disable — the conventions of `golangci-lint`, `ruff`, and `eslint` applied to agent skills.

## Install

```sh
go install github.com/bueti/skilllint/cmd/skilllint@latest
```

## Quick start

```sh
skilllint lint .claude/skills/              # lint every SKILL.md under a tree
skilllint lint --format=json ./skills       # machine-readable output
skilllint lint --format=github-actions .    # inline annotations on GitHub PRs
skilllint lint --strict                     # warnings also fail the run
skilllint rules                             # list every registered rule
skilllint rules show name-length            # detailed rationale for one rule
skilllint config init                       # write a starter .skilllint.yaml
```

Exit codes:

- `0` — clean, or warnings only without `--strict`.
- `1` — lint findings failed the check.
- `2` — usage or IO error.

## Rules

skilllint ships 16 rules. Run `skilllint rules` for the current list or `skilllint rules show RULE` for rationale.

**Spec hard limits** (errors by default)

| Rule | What it checks |
| --- | --- |
| `name-empty` | frontmatter `name` is non-empty |
| `name-length` | `name` ≤ 64 chars |
| `name-format` | `name` matches `^[a-z0-9]+(?:-[a-z0-9]+)*$` |
| `name-matches-dir` | `name` equals the parent directory basename |
| `description-empty` | `description` is non-empty |
| `description-length` | `description` ≤ 1024 chars |
| `compatibility-length` | `compatibility` ≤ 500 chars (when present) |
| `trigger-double-prefix` | description doesn't contain a doubled "Use when the user asks to Use when…" |

**Spec soft limits** (warnings by default)

| Rule | What it checks |
| --- | --- |
| `body-tokens` | body ≤ ~5000 tokens |
| `body-lines` | body ≤ 500 lines |

**Quality** (warnings by default)

| Rule | What it checks |
| --- | --- |
| `description-too-short` | description ≥ 60 chars (agents need keyword overlap) |
| `description-vague` | description doesn't start with boilerplate ("Helps with X", "A CLI for Y") |
| `trigger-missing` | description or body has "when to use" language |
| `heading-level-jumps` | heading levels don't skip (no H1 → H3) |

**Structural** (warnings by default)

| Rule | What it checks |
| --- | --- |
| `script-exists` | body references to `scripts/` / `references/` / `assets/` point at existing files |
| `orphaned-file` | files in `scripts/` / `references/` / `assets/` are referenced by the body |

## Configuration

Put `.skilllint.yaml` at the project root. skilllint walks upward from CWD looking for it; override with `--config PATH`.

```yaml
# .skilllint.yaml

rules:
  # Bare severity form:
  name-length: error
  trigger-missing: warning
  orphaned-file: off

  # Object form with rule-specific options:
  description-too-short:
    severity: warning
    min: 80

suppress:
  - path: skills/experimental/**
    rules: [trigger-missing, description-vague]
```

Supported severities: `error`, `warning`, `off`.

Generate a starter with `skilllint config init`.

## Autofix

Run with `--fix` to apply mechanical repairs in place:

```sh
skilllint lint --fix .claude/skills/         # rewrite files
skilllint lint --fix --check .claude/skills/ # preview only; no writes
```

Three rules ship with fixers at v0.3:

| Rule | What `--fix` does |
| --- | --- |
| `name-format` | Slugifies the name: lowercase, disallowed chars → `-`, edge and consecutive hyphens trimmed. |
| `trigger-double-prefix` | Strips the redundant `Use when the user asks to ` prefix left behind by some generators; collapses the related `..` double period. |
| `heading-level-jumps` | Renumbers the first jumped heading per iteration (H3 after H1 → H2). The fix loop handles cascading jumps across iterations. |

Rules that need author judgment (`description-too-short`, `name-matches-dir`, etc.) stay report-only — autofix never invents text.

## Inline disables

When a single skill legitimately breaks a rule, embed a directive in the body:

```markdown
<!-- skilllint:disable trigger-missing,description-vague -->
```

Commas and whitespace both separate rule IDs, and the directive is case-insensitive. Scope is the whole file — one comment anywhere in the body disables those rules for that SKILL.md. For wider scoping (directories, globs) use the config file's `suppress` block instead.

## Use as a library

```go
import (
    "github.com/bueti/skilllint"
    _ "github.com/bueti/skilllint/rules" // registers built-in rules
)

linter := skilllint.New()
issues, err := linter.LintDir(".claude/skills")
```

Rule authors can register custom rules with `skilllint.Register(skilllint.Rule{...})` from their own package's `init()`, same pattern as database drivers.

## CI integration

GitHub Actions:

```yaml
- name: Install skilllint
  run: go install github.com/bueti/skilllint/cmd/skilllint@latest
- name: Lint skills
  run: skilllint lint --format=github-actions .claude/skills
```

Findings render as inline annotations on the PR. `--strict` makes warnings fail the workflow too.

## Relationship to skillgen

[skillgen](https://github.com/bueti/skillgen) *generates* SKILL.md files from a cobra command tree. skilllint *validates* SKILL.md files regardless of origin. skillgen will eventually delegate its spec-compliance checks to skilllint, but the two remain independent.

## License

[MIT](./LICENSE)

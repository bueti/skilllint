// Package rules provides the built-in rule set for skilllint. Importing
// this package — even as a blank import — registers every rule so the
// Linter picks them up:
//
//	import _ "github.com/bueti/skilllint/rules"
//
// The CLI and any library user should import this package; rule authors
// extending skilllint with custom rules register them the same way from
// their own packages.
package rules

import "github.com/bueti/skilllint"

func init() {
	for _, r := range all {
		skilllint.Register(r)
	}
}

// all is the ordered list of built-in rules. Keeping it in one place makes
// `skilllint rules` output stable and documents the full rule set at a
// glance. Each rule's body lives alongside related rules in a topic file.
var all = []skilllint.Rule{
	// Name
	nameEmpty,
	nameLength,
	nameFormat,
	nameMatchesDir,
	// Description
	descriptionEmpty,
	descriptionLength,
	descriptionTooShort,
	descriptionVague,
	// Compatibility
	compatibilityLength,
	// Body
	bodyTokens,
	bodyLines,
	headingLevelJumps,
	// Trigger
	triggerMissing,
	triggerDoublePrefix,
	// Structural
	scriptExists,
	orphanedFile,
}

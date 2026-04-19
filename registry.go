package skilllint

import (
	"fmt"
	"sort"
	"sync"
)

var (
	registryMu sync.RWMutex
	registry   = map[string]Rule{}
)

// Register adds a rule to the global registry. Intended for use in
// package-level init() functions — for example, the built-in rules are
// registered by importing github.com/bueti/skilllint/rules. Panics on a
// duplicate ID, an empty ID, a nil Check, or a Default of SeverityUnset;
// all four indicate programming errors that should be caught at boot.
func Register(r Rule) {
	if r.ID == "" {
		panic("skilllint: rule has empty ID")
	}
	if r.Check == nil {
		panic(fmt.Sprintf("skilllint: rule %q has nil Check", r.ID))
	}
	if r.Default == SeverityUnset {
		panic(fmt.Sprintf("skilllint: rule %q has SeverityUnset Default — rules must explicitly declare a default severity", r.ID))
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := registry[r.ID]; exists {
		panic(fmt.Sprintf("skilllint: rule %q already registered", r.ID))
	}
	registry[r.ID] = r
}

// Rules returns all registered rules in deterministic ID order.
func Rules() []Rule {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]Rule, 0, len(registry))
	for _, r := range registry {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Lookup returns the rule with the given ID, or (Rule{}, false) if missing.
func Lookup(id string) (Rule, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	r, ok := registry[id]
	return r, ok
}

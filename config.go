package skilllint

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config captures the user's lint customization: per-rule severity overrides,
// rule-specific options, and per-path rule suppressions.
type Config struct {
	// Rules maps rule ID → override. The override may be a bare severity
	// ("error") or an object with severity + arbitrary rule options.
	Rules map[string]RuleConfig `yaml:"rules,omitempty"`
	// Suppress disables specific rules for files matching path globs.
	Suppress []SuppressEntry `yaml:"suppress,omitempty"`
}

// RuleConfig is a per-rule configuration. A string form in YAML
// ("name-length: error") and an object form ("name-length: {severity: error,
// min-length: 60}") are both accepted.
type RuleConfig struct {
	Severity *Severity
	Options  map[string]any
}

// SuppressEntry disables rules for files matching a path pattern. Patterns
// use Go's path.Match semantics, applied against the lint target's
// filepath.ToSlash form.
type SuppressEntry struct {
	Path  string   `yaml:"path"`
	Rules []string `yaml:"rules"`
}

// LoadConfig reads a config file (YAML). Returns an empty Config with no
// error if path is empty or the file is missing.
func LoadConfig(path string) (Config, error) {
	var cfg Config
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("skilllint: read config %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("skilllint: parse config %s: %w", path, err)
	}
	return cfg, nil
}

// FindConfig walks from startDir toward the filesystem root looking for a
// config file (.skilllint.yaml or .skilllint.yml). Returns "" if none found.
func FindConfig(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	for {
		for _, name := range []string{".skilllint.yaml", ".skilllint.yml"} {
			candidate := filepath.Join(dir, name)
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// resolveRule returns the effective severity and options for a rule given
// the target file path. A suppression entry that names the rule forces
// SeverityOff; otherwise the per-rule override wins; otherwise the rule's
// Default applies.
func (c Config) resolveRule(rule Rule, path string) (Severity, map[string]any) {
	if c.isSuppressed(rule.ID, path) {
		return SeverityOff, nil
	}
	override, ok := c.Rules[rule.ID]
	if !ok {
		return rule.Default, nil
	}
	sev := rule.Default
	if override.Severity != nil {
		sev = *override.Severity
	}
	return sev, override.Options
}

func (c Config) isSuppressed(ruleID, path string) bool {
	if path == "" {
		return false
	}
	rel := filepath.ToSlash(path)
	for _, entry := range c.Suppress {
		if !contains(entry.Rules, ruleID) {
			continue
		}
		if ok, _ := filepath.Match(entry.Path, rel); ok {
			return true
		}
	}
	return false
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

// UnmarshalYAML accepts either a bare severity string or an object with
// severity + rule-specific options.
func (r *RuleConfig) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		sev, err := ParseSeverity(value.Value)
		if err != nil {
			return err
		}
		r.Severity = &sev
		return nil
	case yaml.MappingNode:
		raw := map[string]any{}
		if err := value.Decode(&raw); err != nil {
			return err
		}
		if s, ok := raw["severity"].(string); ok {
			sev, err := ParseSeverity(s)
			if err != nil {
				return fmt.Errorf("rule %q: %w", value.Value, err)
			}
			r.Severity = &sev
			delete(raw, "severity")
		}
		r.Options = raw
		return nil
	default:
		return fmt.Errorf("rule config must be a string or mapping, got %v", value.Kind)
	}
}

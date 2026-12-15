package lint

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tidwall/gjson"
	"github.com/tidwall/jsonc"
	"github.com/tidwall/pretty"
	"github.com/tidwall/sjson"
)

var ruleKey = "rules." + RuleName

// ConfigPath returns the .oxlintrc.json path under dir.
func ConfigPath(dir string) string {
	return filepath.Join(dir, ConfigFile)
}

// readConfig returns the config as plain JSON (comments stripped); ok=false when the file does not exist.
func readConfig(dir string) (raw string, ok bool, err error) {
	data, err := os.ReadFile(ConfigPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return "{}", false, nil
	}
	if err != nil {
		return "", false, err
	}
	raw = string(jsonc.ToJSON(data))
	if !gjson.Valid(raw) {
		return "", true, fmt.Errorf("%s is not valid JSON", ConfigPath(dir))
	}
	return raw, true, nil
}

func writeConfig(dir, raw string) error {
	out := pretty.PrettyOptions([]byte(raw), &pretty.Options{Indent: "  ", SortKeys: false})
	return os.WriteFile(ConfigPath(dir), out, 0o644)
}

func severityOf(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case float64:
		switch s {
		case 0:
			return "off"
		case 1:
			return "warn"
		case 2:
			return "error"
		}
	}
	return "error"
}

// parseRule normalizes an existing rule value into severity and an options map.
func parseRule(existing any) (string, map[string]any) {
	switch v := existing.(type) {
	case nil:
		return "error", map[string]any{}
	case []any:
		if len(v) == 0 {
			return "error", map[string]any{}
		}
		sev := severityOf(v[0])
		if len(v) == 1 {
			return sev, map[string]any{}
		}
		if opts, ok := v[1].(map[string]any); ok {
			return sev, opts
		}
		return sev, map[string]any{"paths": append([]any{}, v[1:]...)}
	default:
		return severityOf(v), map[string]any{}
	}
}

func presentSet(opts map[string]any) map[string]bool {
	set := map[string]bool{}
	if paths, ok := opts["paths"].([]any); ok {
		for _, p := range paths {
			switch e := p.(type) {
			case string:
				set[e] = true
			case map[string]any:
				if n, ok := e["name"].(string); ok {
					set[n] = true
				}
			}
		}
	}
	if patterns, ok := opts["patterns"].([]any); ok {
		for _, p := range patterns {
			switch e := p.(type) {
			case string:
				set[e] = true
			case map[string]any:
				if g, ok := e["group"].([]any); ok {
					for _, item := range g {
						if s, ok := item.(string); ok {
							set[s] = true
						}
					}
				}
			}
		}
	}
	return set
}

func missingFrom(opts map[string]any, blocked []string) []string {
	set := presentSet(opts)
	var missing []string
	for _, b := range blocked {
		if !set[b] {
			missing = append(missing, b)
		}
	}
	return missing
}

func addMissing(opts map[string]any, missing []string) {
	patterns, _ := opts["patterns"].([]any)
	for _, p := range patterns {
		obj, ok := p.(map[string]any)
		if !ok || obj["message"] != Message {
			continue
		}
		group, _ := obj["group"].([]any)
		for _, m := range missing {
			group = append(group, m)
		}
		obj["group"] = group
		return
	}
	group := make([]any, 0, len(missing))
	for _, m := range missing {
		group = append(group, m)
	}
	opts["patterns"] = append(patterns, map[string]any{"group": group, "message": Message})
}

// MergeResult reports what Merge changed.
type MergeResult struct {
	Added          []string
	SeverityRaised bool
	Created        bool
	Changed        bool
}

// Merge ensures every entry of blocked is restricted in the config under dir, keeping unrelated config intact.
func Merge(dir string, blocked []string) (MergeResult, error) {
	var res MergeResult
	raw, exists, err := readConfig(dir)
	if err != nil {
		return res, err
	}
	res.Created = !exists

	var existing any
	if r := gjson.Get(raw, ruleKey); r.Exists() {
		if err := json.Unmarshal([]byte(r.Raw), &existing); err != nil {
			return res, err
		}
	}

	sev, opts := parseRule(existing)
	if sev == "off" || sev == "allow" || sev == "warn" {
		sev = "error"
		res.SeverityRaised = true
	}
	res.Added = missingFrom(opts, blocked)
	if len(res.Added) > 0 {
		addMissing(opts, res.Added)
	}
	res.Changed = res.Created || res.SeverityRaised || len(res.Added) > 0
	if !res.Changed {
		return res, nil
	}

	raw, err = sjson.Set(raw, ruleKey, []any{sev, opts})
	if err != nil {
		return res, err
	}
	return res, writeConfig(dir, raw)
}

// CheckResult describes how well the config enforces the convention.
type CheckResult struct {
	ConfigFound bool
	RulePresent bool
	Severity    string
	Missing     []string
}

// OK reports whether the config fully enforces the convention.
func (c CheckResult) OK() bool {
	return c.ConfigFound && c.RulePresent && c.Severity == "error" && len(c.Missing) == 0
}

// Check inspects the config under dir without modifying it.
func Check(dir string, blocked []string) (CheckResult, error) {
	var res CheckResult
	raw, exists, err := readConfig(dir)
	if err != nil {
		return res, err
	}
	res.ConfigFound = exists
	r := gjson.Get(raw, ruleKey)
	if !r.Exists() {
		res.Missing = append(res.Missing, blocked...)
		return res, nil
	}
	res.RulePresent = true
	var existing any
	if err := json.Unmarshal([]byte(r.Raw), &existing); err != nil {
		return res, err
	}
	sev, opts := parseRule(existing)
	res.Severity = sev
	res.Missing = missingFrom(opts, blocked)
	return res, nil
}

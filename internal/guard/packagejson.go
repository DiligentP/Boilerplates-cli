package guard

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const PackageJSONFile = "package.json"

type DepHit struct {
	Name    string
	Version string
	Field   string
}

func matchesBlocked(name string, blocked []string) bool {
	for _, b := range blocked {
		if strings.HasSuffix(b, "/*") {
			if strings.HasPrefix(name, strings.TrimSuffix(b, "*")) {
				return true
			}
			continue
		}
		if name == b {
			return true
		}
	}
	return false
}

// CheckPackageJSON reports dependencies/devDependencies that match the blocked list.
func CheckPackageJSON(dir string, blocked []string) (hits []DepHit, exists bool, err error) {
	data, err := os.ReadFile(filepath.Join(dir, PackageJSONFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, true, fmt.Errorf("%s is not valid JSON: %w", PackageJSONFile, err)
	}

	check := func(field string, deps map[string]string) {
		names := make([]string, 0, len(deps))
		for n := range deps {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if matchesBlocked(n, blocked) {
				hits = append(hits, DepHit{Name: n, Version: deps[n], Field: field})
			}
		}
	}
	check("dependencies", pkg.Dependencies)
	check("devDependencies", pkg.DevDependencies)
	return hits, true, nil
}

package lint

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PackageJSONFile is the manifest file name inspected for blocked packages.
const PackageJSONFile = "package.json"

// DepHit is a blocked package found in package.json.
type DepHit struct {
	Name    string
	Version string
	Field   string
}

type packageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// loadPackageJSON reads and parses package.json; exists=false when the file is absent.
func loadPackageJSON(dir string) (pkg packageJSON, exists bool, err error) {
	data, err := os.ReadFile(filepath.Join(dir, PackageJSONFile))
	if errors.Is(err, os.ErrNotExist) {
		return pkg, false, nil
	}
	if err != nil {
		return pkg, false, err
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return pkg, true, fmt.Errorf("%s is not valid JSON: %w", PackageJSONFile, err)
	}
	return pkg, true, nil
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
	pkg, exists, err := loadPackageJSON(dir)
	if err != nil || !exists {
		return nil, exists, err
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

// HasAnyDependency reports whether package.json lists any of names in
// dependencies or devDependencies. A missing package.json reports false.
func HasAnyDependency(dir string, names []string) (bool, error) {
	pkg, exists, err := loadPackageJSON(dir)
	if err != nil || !exists {
		return false, err
	}
	for _, n := range names {
		if _, ok := pkg.Dependencies[n]; ok {
			return true, nil
		}
		if _, ok := pkg.DevDependencies[n]; ok {
			return true, nil
		}
	}
	return false, nil
}

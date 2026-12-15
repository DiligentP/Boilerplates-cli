package version

import (
	"os"
	"path/filepath"
	"strings"
)

// TokenEnv supplies the registry token directly, taking precedence over .npmrc files.
const TokenEnv = "BOIL_REGISTRY_TOKEN"

// TokenFor returns the npm auth token for registry: $BOIL_REGISTRY_TOKEN, else the
// `//host/path/:_authToken=` entry of the first .npmrc in files that has one.
func TokenFor(registry string, files ...string) string {
	if t := strings.TrimSpace(os.Getenv(TokenEnv)); t != "" {
		return t
	}
	_, key, ok := strings.Cut(strings.TrimRight(registry, "/"), "://")
	if !ok {
		return ""
	}
	prefix := "//" + key + "/:_authToken="
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, prefix) {
				continue
			}
			t := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, prefix)), `"'`)
			if t = os.ExpandEnv(t); t != "" {
				return t
			}
		}
	}
	return ""
}

// NpmrcFiles lists the .npmrc files to search, project first, then the user's home.
func NpmrcFiles() []string {
	files := []string{".npmrc"}
	if home, err := os.UserHomeDir(); err == nil {
		files = append(files, filepath.Join(home, ".npmrc"))
	}
	return files
}

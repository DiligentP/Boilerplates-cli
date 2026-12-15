package golang

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	versionRe = regexp.MustCompile(`^version:\s*["']?([^"'\s#]+)["']?\s*(#.*)?$`)
	itemRe    = regexp.MustCompile(`^\s*-\s*["']?([\w.-]+)["']?\s*(#.*)?$`)
)

// ConfigPath returns the .golangci.yml path under dir.
func ConfigPath(dir string) string {
	return filepath.Join(dir, ConfigFile)
}

func requireGoMod(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, GoModFile)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s 에 %s이 없습니다: Go 프로젝트가 아닙니다", dir, GoModFile)
		}
		return err
	}
	return nil
}

func uniq(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, i := range items {
		i = strings.TrimSpace(i)
		if i != "" && !seen[i] {
			seen[i] = true
			out = append(out, i)
		}
	}
	return out
}

func splitLines(text string) []string {
	return strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
}

func versionOf(lines []string) string {
	for _, l := range lines {
		if m := versionRe.FindStringSubmatch(l); m != nil {
			return m[1]
		}
	}
	return ""
}

// ReadVersion returns the top-level `version` of the config; exists=false when the file is absent.
func ReadVersion(dir string) (version string, exists bool, err error) {
	data, err := os.ReadFile(ConfigPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return versionOf(splitLines(string(data))), true, nil
}

func newConfig(linters []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "version: %q\n\nlinters:\n  enable:\n", ConfigVersion)
	for _, l := range linters {
		fmt.Fprintf(&b, "    - %s\n", l)
	}
	return b.String()
}

func indentOf(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}

func isContent(line string) bool {
	t := strings.TrimSpace(line)
	return t != "" && !strings.HasPrefix(t, "#")
}

// MergeResult reports what Merge changed.
type MergeResult struct {
	Added   []string
	Created bool
	Changed bool
}

// Merge ensures every entry of linters is enabled in the config under dir, keeping unrelated
// config and comments intact. Only the golangci-lint v2 format is supported.
func Merge(dir string, linters []string) (MergeResult, error) {
	var res MergeResult
	data, err := os.ReadFile(ConfigPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		res.Created, res.Changed, res.Added = true, true, linters
		return res, os.WriteFile(ConfigPath(dir), []byte(newConfig(linters)), 0o644)
	}
	if err != nil {
		return res, err
	}
	if strings.TrimSpace(string(data)) == "" {
		res.Changed, res.Added = true, linters
		return res, os.WriteFile(ConfigPath(dir), []byte(newConfig(linters)), 0o644)
	}

	nl := "\n"
	if strings.Contains(string(data), "\r\n") {
		nl = "\r\n"
	}
	lines := splitLines(string(data))

	if v := versionOf(lines); v != ConfigVersion {
		if v == "" {
			return res, fmt.Errorf("%s: version 필드가 없습니다 (v1 형식). golangci-lint v2 형식(version: %q)만 지원합니다 — golangci-lint migrate로 변환하세요", ConfigPath(dir), ConfigVersion)
		}
		return res, fmt.Errorf("%s: version이 %q 입니다. golangci-lint v2 형식(version: %q)만 지원합니다", ConfigPath(dir), v, ConfigVersion)
	}

	li := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "linters:") })
	if li == -1 {
		res.Added = linters
		lines = append(lines, "", "linters:", "  enable:")
		for _, l := range linters {
			lines = append(lines, "    - "+l)
		}
		res.Changed = true
		return res, write(dir, lines, nl)
	}
	if rest := strings.TrimSpace(strings.TrimPrefix(lines[li], "linters:")); rest != "" && !strings.HasPrefix(rest, "#") {
		return res, fmt.Errorf("%s: linters를 한 줄(flow) 형식으로 쓴 설정은 지원하지 않습니다. 블록 형식으로 바꿔주세요", ConfigPath(dir))
	}

	end := len(lines)
	for i := li + 1; i < len(lines); i++ {
		if isContent(lines[i]) && indentOf(lines[i]) == "" {
			end = i
			break
		}
	}
	blockIndent := "  "
	for i := li + 1; i < end; i++ {
		if isContent(lines[i]) {
			blockIndent = indentOf(lines[i])
			break
		}
	}

	ei := -1
	for i := li + 1; i < end; i++ {
		if strings.HasPrefix(lines[i], blockIndent+"enable:") {
			ei = i
			break
		}
	}

	if ei == -1 {
		res.Added = linters
		block := []string{blockIndent + "enable:"}
		for _, l := range linters {
			block = append(block, blockIndent+"  - "+l)
		}
		lines = slices.Insert(lines, li+1, block...)
		res.Changed = true
		return res, write(dir, lines, nl)
	}
	if rest := strings.TrimSpace(strings.TrimPrefix(lines[ei], blockIndent+"enable:")); rest != "" && !strings.HasPrefix(rest, "#") {
		return res, fmt.Errorf("%s: linters.enable을 한 줄(flow) 형식으로 쓴 설정은 지원하지 않습니다. 블록 형식으로 바꿔주세요", ConfigPath(dir))
	}

	present := map[string]bool{}
	last := ei
	itemIndent := blockIndent + "  "
	firstItem := true
	for j := ei + 1; j < end; j++ {
		if !isContent(lines[j]) {
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(lines[j]), "-") {
			break
		}
		if firstItem {
			itemIndent = indentOf(lines[j])
			firstItem = false
		}
		if m := itemRe.FindStringSubmatch(lines[j]); m != nil {
			present[m[1]] = true
		}
		last = j
	}

	var add []string
	for _, l := range linters {
		if !present[l] {
			add = append(add, l)
		}
	}
	res.Added = add
	if len(add) == 0 {
		return res, nil
	}
	items := make([]string, 0, len(add))
	for _, l := range add {
		items = append(items, itemIndent+"- "+l)
	}
	lines = slices.Insert(lines, last+1, items...)
	res.Changed = true
	return res, write(dir, lines, nl)
}

func write(dir string, lines []string, nl string) error {
	return os.WriteFile(ConfigPath(dir), []byte(strings.Join(lines, nl)+nl), 0o644)
}

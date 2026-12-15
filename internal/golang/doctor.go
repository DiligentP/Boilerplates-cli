package golang

import (
	"io"
	"regexp"
	"strings"
)

var golangciVersionRe = regexp.MustCompile(`version v?(\d+(?:\.\d+)*)`)

// RunDoctor prints non-fatal diagnostics about the Go lint environment. It never fails the build.
func RunDoctor(dir string, out io.Writer) error {
	if err := requireGoMod(dir); err != nil {
		return err
	}

	if _, err := lookPath("go"); err != nil {
		say(out, "경고: go를 PATH에서 찾을 수 없습니다. Go 툴체인을 설치하세요.")
	} else if so, _, err := run(dir, "go", "version"); err != nil {
		say(out, "경고: go version 실행에 실패했습니다.")
	} else {
		sayf(out, "OK: %s\n", strings.TrimSpace(so))
	}

	if _, err := lookPath("golangci-lint"); err != nil {
		say(out, "경고: golangci-lint를 PATH에서 찾을 수 없습니다 (https://golangci-lint.run/welcome/install/).")
	} else if so, se, err := run(dir, "golangci-lint", "version"); err != nil {
		say(out, "경고: golangci-lint version 실행에 실패했습니다.")
	} else if m := golangciVersionRe.FindStringSubmatch(so + se); m == nil {
		say(out, "경고: golangci-lint 버전을 확인하지 못했습니다.")
	} else if major, _, _ := strings.Cut(m[1], "."); major != ConfigVersion {
		sayf(out, "경고: golangci-lint v%s 감지 — boil go와 .golangci.yml(version %q)은 v%s 기준입니다.\n", m[1], ConfigVersion, ConfigVersion)
	} else {
		sayf(out, "OK: golangci-lint v%s\n", m[1])
	}

	version, exists, err := ReadVersion(dir)
	switch {
	case err != nil:
		return err
	case !exists:
		sayf(out, "경고: %s가 없습니다 — boil go init 실행을 권장합니다.\n", ConfigFile)
	case version != ConfigVersion:
		sayf(out, "경고: %s의 version이 %q 입니다 — %q(golangci-lint v2 형식)이 필요합니다.\n", ConfigFile, version, ConfigVersion)
	default:
		sayf(out, "OK: %s (version %q)\n", ConfigFile, version)
	}
	return nil
}

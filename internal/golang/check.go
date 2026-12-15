package golang

import (
	"fmt"
	"io"
	"strings"
)

func say(out io.Writer, a ...any) {
	_, _ = fmt.Fprintln(out, a...)
}

func sayf(out io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(out, format, a...)
}

func unformatted(out string) []string {
	var files []string
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "vendor/") || strings.HasPrefix(l, `vendor\`) {
			continue
		}
		files = append(files, l)
	}
	return files
}

func failureText(stdout, stderr string, err error) string {
	text := strings.TrimSpace(stderr + stdout)
	if text == "" {
		return err.Error()
	}
	return text
}

func writeIndented(out io.Writer, text string) {
	for _, l := range strings.Split(text, "\n") {
		sayf(out, "    %s\n", strings.TrimRight(l, "\r"))
	}
}

// RunCheck runs gofmt, go vet and golangci-lint, prints the result and returns whether all passed.
func RunCheck(dir string, out io.Writer) (bool, error) {
	if err := requireGoMod(dir); err != nil {
		return false, err
	}
	_, configExists, err := ReadVersion(dir)
	if err != nil {
		return false, err
	}
	var missingTools []string
	for _, t := range []string{"go", "gofmt", "golangci-lint"} {
		if _, err := lookPath(t); err != nil {
			missingTools = append(missingTools, t)
		}
	}
	if !configExists || len(missingTools) > 0 {
		say(out, "FAIL")
		if !configExists {
			sayf(out, "  %s:\n", ConfigPath(dir))
			say(out, "    - 설정 파일이 없습니다.")
			say(out, "    해결: boil go init")
		}
		if len(missingTools) > 0 {
			say(out, "  도구:")
			for _, t := range missingTools {
				sayf(out, "    - %s를 PATH에서 찾을 수 없습니다.\n", t)
			}
			say(out, "    해결: Go 툴체인과 golangci-lint v2를 설치하세요 (https://golangci-lint.run/welcome/install/)")
		}
		return false, nil
	}

	failed := false
	section := func(title string) {
		if !failed {
			say(out, "FAIL")
		}
		failed = true
		sayf(out, "  %s:\n", title)
	}

	so, se, err := run(dir, "gofmt", "-l", ".")
	if err != nil {
		section("gofmt")
		writeIndented(out, failureText(so, se, err))
		say(out, "    해결: 문법 오류를 먼저 수정하세요")
	} else if files := unformatted(so); len(files) > 0 {
		section("gofmt")
		for _, f := range files {
			sayf(out, "    - 포맷 깨짐: %s\n", f)
		}
		sayf(out, "    해결: gofmt -w %s\n", strings.Join(files, " "))
	}

	if so, se, err := run(dir, "go", "vet", "./..."); err != nil {
		section("go vet")
		writeIndented(out, failureText(so, se, err))
		say(out, "    해결: 위 출력을 보고 코드를 직접 수정하세요")
	}

	if so, se, err := run(dir, "golangci-lint", "run", "./..."); err != nil {
		section("golangci-lint")
		writeIndented(out, failureText(so, se, err))
		say(out, "    해결: 위 출력을 보고 코드를 직접 수정하세요")
	}

	if failed {
		return false, nil
	}
	say(out, "OK: gofmt, go vet, golangci-lint 모두 통과했습니다.")
	return true, nil
}

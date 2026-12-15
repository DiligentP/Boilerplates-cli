package guard

import (
	"fmt"
	"io"
)

// RunCheck prints the result and returns whether the config satisfies the convention.
func RunCheck(dir string, extra []string, out io.Writer) (bool, error) {
	blocked := uniq(append(append([]string{}, DefaultBlocked...), extra...))
	res, err := Check(dir, blocked)
	if err != nil {
		return false, err
	}
	if res.OK() {
		fmt.Fprintf(out, "OK: %s 에 @diligentp/ui 규약이 적용되어 있습니다.\n", ConfigPath(dir))
		return true, nil
	}
	fmt.Fprintf(out, "FAIL: %s\n", ConfigPath(dir))
	switch {
	case !res.ConfigFound:
		fmt.Fprintln(out, "  - 설정 파일이 없습니다.")
	case !res.RulePresent:
		fmt.Fprintf(out, "  - %s 규칙이 없습니다.\n", RuleName)
	case res.Severity != "error":
		fmt.Fprintf(out, "  - 규칙 심각도가 %q 입니다 (error 필요).\n", res.Severity)
	}
	for _, m := range res.Missing {
		fmt.Fprintf(out, "  - 차단 누락: %s\n", m)
	}
	fmt.Fprintln(out, "해결: boil guard init")
	return false, nil
}

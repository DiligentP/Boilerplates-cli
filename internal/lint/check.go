package lint

import (
	"io"
)

// RunCheck prints the result and returns whether the project satisfies the convention.
func RunCheck(dir string, extra []string, out io.Writer) (bool, error) {
	blocked := uniq(append(append([]string{}, DefaultBlocked...), extra...))

	res, err := Check(dir, blocked)
	if err != nil {
		return false, err
	}
	hits, _, err := CheckPackageJSON(dir, blocked)
	if err != nil {
		return false, err
	}

	if res.OK() && len(hits) == 0 {
		sayf(out, "OK: %s 에 @diligentp/ui 규약이 적용되어 있습니다.\n", ConfigPath(dir))
		return true, nil
	}

	say(out, "FAIL")
	if !res.OK() {
		sayf(out, "  %s:\n", ConfigPath(dir))
		switch {
		case !res.ConfigFound:
			say(out, "    - 설정 파일이 없습니다.")
		case !res.RulePresent:
			sayf(out, "    - %s 규칙이 없습니다.\n", RuleName)
		case res.Severity != "error":
			sayf(out, "    - 규칙 심각도가 %q 입니다 (error 필요).\n", res.Severity)
		}
		for _, m := range res.Missing {
			sayf(out, "    - 차단 누락: %s\n", m)
		}
	}
	if len(hits) > 0 {
		sayf(out, "  %s:\n", PackageJSONFile)
		for _, h := range hits {
			sayf(out, "    - %s에 금지된 패키지 발견: %s@%s\n", h.Field, h.Name, h.Version)
		}
	}
	say(out, "해결: boil lint init")
	return false, nil
}

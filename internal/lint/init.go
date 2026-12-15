package lint

import (
	"fmt"
	"io"
	"strings"
)

type InitOptions struct {
	Dir     string
	Blocked []string
	Out     io.Writer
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

// Init merges the convention into Dir's .oxlintrc.json. Non-interactive:
// callers choose the blocked list up front (defaults + o.Blocked) and it is
// always applied, creating the config file if needed.
func Init(o InitOptions) error {
	blocked := uniq(append(append([]string{}, DefaultBlocked...), o.Blocked...))

	res, err := Merge(o.Dir, blocked)
	if err != nil {
		return err
	}
	if !res.Changed {
		fmt.Fprintf(o.Out, "이미 적용되어 있습니다: %s\n", ConfigPath(o.Dir))
		return nil
	}
	if res.Created {
		fmt.Fprintf(o.Out, "생성: %s\n", ConfigPath(o.Dir))
	} else {
		fmt.Fprintf(o.Out, "수정: %s\n", ConfigPath(o.Dir))
	}
	if res.SeverityRaised {
		fmt.Fprintln(o.Out, "  - 규칙 심각도를 error로 올렸습니다.")
	}
	for _, a := range res.Added {
		fmt.Fprintf(o.Out, "  + %s\n", a)
	}
	fmt.Fprintln(o.Out, "참고: .oxlintrc.json 안의 주석은 저장 시 제거됩니다.")
	return nil
}

package guard

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/huh"
)

type InitOptions struct {
	Dir     string
	Blocked []string
	Yes     bool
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

func Init(o InitOptions) error {
	blocked := uniq(append(append([]string{}, DefaultBlocked...), o.Blocked...))

	if !o.Yes {
		_, exists, err := readConfig(o.Dir)
		if err != nil {
			return err
		}
		if !exists {
			create := true
			err := huh.NewConfirm().
				Title(fmt.Sprintf("%s 파일이 없습니다. 새로 만들까요?", ConfigPath(o.Dir))).
				Value(&create).Run()
			if err != nil {
				return err
			}
			if !create {
				fmt.Fprintln(o.Out, "취소했습니다.")
				return nil
			}
		}

		selected := blocked
		extra := ""
		err = huh.NewForm(huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("차단할 UI 라이브러리 (@diligentp/ui 외)").
				Options(huh.NewOptions(blocked...)...).
				Value(&selected),
			huh.NewInput().
				Title("추가로 차단할 패키지 (쉼표로 구분, 없으면 비움)").
				Value(&extra),
		)).Run()
		if err != nil {
			return err
		}
		blocked = uniq(append(selected, strings.Split(extra, ",")...))
		if len(blocked) == 0 {
			fmt.Fprintln(o.Out, "선택된 패키지가 없어 변경하지 않았습니다.")
			return nil
		}
	}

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

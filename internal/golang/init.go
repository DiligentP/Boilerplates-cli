package golang

import "io"

// InitOptions configures Init.
type InitOptions struct {
	Dir    string
	Enable []string
	Out    io.Writer
}

// Init merges the convention into Dir's .golangci.yml, creating it if needed.
func Init(o InitOptions) error {
	if err := requireGoMod(o.Dir); err != nil {
		return err
	}
	linters := uniq(append(append([]string{}, DefaultLinters...), o.Enable...))

	res, err := Merge(o.Dir, linters)
	if err != nil {
		return err
	}
	if !res.Changed {
		sayf(o.Out, "이미 적용되어 있습니다: %s\n", ConfigPath(o.Dir))
		return nil
	}
	if res.Created {
		sayf(o.Out, "생성: %s\n", ConfigPath(o.Dir))
	} else {
		sayf(o.Out, "수정: %s\n", ConfigPath(o.Dir))
	}
	for _, a := range res.Added {
		sayf(o.Out, "  + %s\n", a)
	}
	return nil
}

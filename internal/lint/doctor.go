package lint

import (
	"io"
)

// RunDoctor prints non-fatal diagnostics about the lint setup (e.g. whether
// oxlint itself is installed). Unlike RunCheck, this never fails the build —
// it only surfaces things worth a human's attention.
func RunDoctor(dir string, out io.Writer) error {
	hasOxlint, err := HasAnyDependency(dir, []string{"oxlint"})
	if err != nil {
		return err
	}
	if hasOxlint {
		say(out, "OK: package.json에 oxlint devDependency가 있습니다.")
		return nil
	}
	say(out, "경고: package.json에 oxlint devDependency가 없습니다.")
	say(out, "  .oxlintrc.json 규칙은 oxlint가 실행돼야 적용됩니다. 모노레포라면 상위")
	say(out, "  패키지에서 실행할 수도 있으니, 실제로 실행하는 게 있는지 확인하세요.")
	return nil
}

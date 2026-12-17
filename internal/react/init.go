package react

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/DiligentP/Boilerplates-cli/internal/lint"
)

var reactDeps = []string{"react", "react-dom"}

// InitOptions configures Init.
type InitOptions struct {
	Dir     string
	Blocked []string
	PM      string
	Create  bool
	Out     io.Writer
}

func isEmptyDir(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

func scaffoldVite(pm, dir string, out io.Writer) error {
	var args []string
	switch pm {
	case "npm":
		args = []string{"create", "vite@latest", dir, "--", "--template", "react-ts"}
	case "pnpm", "yarn":
		args = []string{"create", "vite", dir, "--template", "react-ts"}
	default:
		return fmt.Errorf("지원하지 않는 패키지 매니저: %s (npm/pnpm/yarn 중 하나)", pm)
	}
	cmd := exec.Command(pm, args...)
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd.Run()
}

// Init ensures Dir is a React project, then applies the same convention as
// lint.Init to it. Fully non-interactive: if Dir isn't a React project and
// Create is false, it fails rather than guessing; if Create is true but Dir
// is non-empty, it fails rather than picking a directory name on its own.
func Init(o InitOptions) error {
	pm := o.PM
	if pm == "" {
		pm = "npm"
	}

	has, err := lint.HasAnyDependency(o.Dir, reactDeps)
	if err != nil {
		return err
	}

	if !has {
		if !o.Create {
			return fmt.Errorf("%s 는 리액트 프로젝트가 아닙니다. 새로 만들려면 --create를 지정하세요", o.Dir)
		}
		empty, err := isEmptyDir(o.Dir)
		if err != nil {
			return err
		}
		if !empty {
			return fmt.Errorf("%s 디렉터리가 비어있지 않아 새 프로젝트를 만들 수 없습니다. 비어있는 --path를 지정하세요", o.Dir)
		}

		_, _ = fmt.Fprintf(o.Out, "%s create vite 실행: %s\n", pm, o.Dir)
		if err := scaffoldVite(pm, o.Dir, o.Out); err != nil {
			return fmt.Errorf("vite 스캐폴딩 실패: %w", err)
		}
	}

	return lint.Init(lint.InitOptions{Dir: o.Dir, Blocked: o.Blocked, Out: o.Out})
}

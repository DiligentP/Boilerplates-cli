// Package react implements `boil react`: React project setup plus the lint convention.
package react

import (
	"github.com/spf13/cobra"
)

// Command builds the `boil react` command tree.
func Command() *cobra.Command {
	var dir string
	var extra []string
	var pm string
	var create bool

	reactCmd := &cobra.Command{
		Use:   "react",
		Short: "React 프로젝트 준비 + @diligentp/ui 규약 적용",
	}
	reactCmd.PersistentFlags().StringVarP(&dir, "path", "p", ".", "대상 프로젝트 디렉터리")
	reactCmd.PersistentFlags().StringSliceVar(&extra, "block", nil, "추가로 차단할 패키지 (반복 가능)")

	initCmd := &cobra.Command{
		Use:   "init",
		Short: "리액트 프로젝트 확인/생성 후 lint init과 동일한 규약 적용",
		Long: `대상 디렉터리가 리액트 프로젝트인지 확인하고, lint init과 동일한
@diligentp/ui 규약을 적용한다. 판별 기준은 package.json의 dependencies
또는 devDependencies에 react 또는 react-dom이 있는지다 (package.json이
없으면 리액트 아님으로 취급).

리액트 프로젝트가 아니고 --create가 없으면: 에러로 즉시 종료한다
(exit 1). 프로젝트를 함부로 만들지 않는다.

--create를 주면: 대상 디렉터리가 비어있을 때만 "<pm> create vite@latest
--template react-ts"로 새로 만든다. 디렉터리가 비어있지 않으면 역시
에러로 종료한다(하위 디렉터리 이름을 추측해서 만들지 않는다 -- 다른
--path를 지정해야 한다). --pm으로 npm/pnpm/yarn 중 고를 수 있다(기본 npm).

프로젝트가 준비되면 boil lint init과 완전히 같은 동작으로 규약을
적용한다 (--block, 종료 코드 등도 동일).`,
		Example: `  boil react init                     # 이미 리액트 프로젝트면 바로 규약 적용
  boil react init --create            # 리액트 프로젝트가 아니면 vite(npm)로 새로 생성 후 규약 적용
  boil react init --create --pm pnpm -p ./apps/web`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return Init(InitOptions{Dir: dir, Blocked: extra, PM: pm, Create: create, Out: cmd.OutOrStdout()})
		},
	}
	initCmd.Flags().StringVar(&pm, "pm", "npm", "리액트 프로젝트 생성 시 사용할 패키지 매니저 (npm/pnpm/yarn)")
	initCmd.Flags().BoolVar(&create, "create", false, "리액트 프로젝트가 아니면 vite로 새로 생성 (대상 디렉터리가 비어있어야 함)")

	reactCmd.AddCommand(initCmd)
	return reactCmd
}

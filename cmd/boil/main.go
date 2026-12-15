package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/DiligentP/Boilerplates/internal/lint"
	"github.com/DiligentP/Boilerplates/internal/react"
)

func main() {
	root := &cobra.Command{
		Use:   "boil",
		Short: "Boilerplate 도구 모음 (boil <domain> <action>)",
		Long: `Boilerplate 도구 모음. boil <domain> <action> 패턴을 따른다.

전부 비대화형이다: 프롬프트가 없고, 플래그만으로 동작이 결정된다.
성공하면 exit 0, 실패하거나(lint check의 경우) 규약 미적용이면 exit 1이고
무엇이 문제인지는 항상 stdout/stderr 메시지로 설명한다. 사람이든 AI
에이전트든 --help만 보고 바로 쓸 수 있게 하는 게 목표라, 별도 문서를
찾아볼 필요는 없다.

도메인:
  lint   @diligentp/ui 사용 규약을 oxlint 설정으로 강제
  react  리액트 프로젝트 준비 + lint 규약 적용`,
		SilenceUsage:  true,
		SilenceErrors: false,
	}

	root.AddCommand(newLintCmd(), newReactCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func newLintCmd() *cobra.Command {
	var dir string
	var extra []string

	lintCmd := &cobra.Command{
		Use:   "lint",
		Short: "@diligentp/ui 사용 규약을 oxlint 설정으로 강제",
		Long: `@diligentp/ui 사용 규약을 oxlint 설정(.oxlintrc.json)으로 강제한다.

기본으로 차단하는 패키지: antd, @mui/*, @radix-ui/*, styled-components
(--block으로 추가 가능, 반복 사용 가능).`,
	}
	lintCmd.PersistentFlags().StringVarP(&dir, "path", "p", ".", "대상 프로젝트 디렉터리")
	lintCmd.PersistentFlags().StringSliceVar(&extra, "block", nil, "추가로 차단할 패키지 (반복 가능, 예: --block foo --block \"@bar/*\")")

	initCmd := &cobra.Command{
		Use:   "init",
		Short: ".oxlintrc.json에 no-restricted-imports 규칙을 병합",
		Long: `.oxlintrc.json에 no-restricted-imports 규칙을 병합한다. 파일이 없으면 새로 만든다.

기존 설정과 사용자가 이미 추가해둔 차단 항목은 그대로 두고, 기본 차단
목록(+ --block으로 넘긴 것)에서 빠진 항목만 추가한다. 규칙이 이미
off/warn이면 error로 올린다. 변경사항이 없으면 그 사실만 출력하고
끝낸다(exit 0). 주의: .oxlintrc.json에 주석이 있으면 저장할 때 사라진다.`,
		Example: `  boil lint init
  boil lint init -p ./apps/web --block styled-jsx`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return lint.Init(lint.InitOptions{Dir: dir, Blocked: extra, Out: cmd.OutOrStdout()})
		},
	}

	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "규약 적용 여부 검사 (미적용 시 exit 1)",
		Long: `규약이 적용돼 있는지 검사한다. CI/에이전트가 결과를 바로 분기할 수 있도록
통과하면 exit 0, 하나라도 어긋나면 exit 1이고 무엇이 왜 실패했는지
(규칙 없음/severity 문제/차단 목록 누락/package.json에서 금지 패키지 발견)
사람이 읽을 수 있는 메시지로 stdout에 출력한다.

검사 대상:
  - .oxlintrc.json의 no-restricted-imports 규칙 (존재 + severity=error + 차단 목록 전부 포함)
  - package.json의 dependencies/devDependencies에 금지 패키지가 있는지

실패했을 때 고치는 방법은 boil lint init 실행.`,
		Example: `  boil lint check
  boil lint check -p ./apps/web`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := lint.RunCheck(dir, extra, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			if !ok {
				os.Exit(1)
			}
			return nil
		},
	}

	lintCmd.AddCommand(initCmd, checkCmd)
	return lintCmd
}

func newReactCmd() *cobra.Command {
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
		RunE: func(cmd *cobra.Command, args []string) error {
			return react.Init(react.InitOptions{Dir: dir, Blocked: extra, PM: pm, Create: create, Out: cmd.OutOrStdout()})
		},
	}
	initCmd.Flags().StringVar(&pm, "pm", "npm", "리액트 프로젝트 생성 시 사용할 패키지 매니저 (npm/pnpm/yarn)")
	initCmd.Flags().BoolVar(&create, "create", false, "리액트 프로젝트가 아니면 vite로 새로 생성 (대상 디렉터리가 비어있어야 함)")

	reactCmd.AddCommand(initCmd)
	return reactCmd
}

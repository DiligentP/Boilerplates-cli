package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/DiligentP/Boilerplates/internal/lint"
	"github.com/DiligentP/Boilerplates/internal/react"
)

func main() {
	root := &cobra.Command{
		Use:           "boil",
		Short:         "Boilerplate 도구 모음 (boil <domain> <action>)",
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
	}
	lintCmd.PersistentFlags().StringVarP(&dir, "path", "p", ".", "대상 프로젝트 디렉터리")
	lintCmd.PersistentFlags().StringSliceVar(&extra, "block", nil, "추가로 차단할 패키지 (반복 가능)")

	initCmd := &cobra.Command{
		Use:   "init",
		Short: ".oxlintrc.json에 no-restricted-imports 규칙을 병합 (비대화형)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return lint.Init(lint.InitOptions{Dir: dir, Blocked: extra, Out: cmd.OutOrStdout()})
		},
	}

	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "규약 적용 여부 검사 (미적용 시 exit 1)",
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
		Short: "리액트 프로젝트 확인/생성 후 lint init과 동일한 규약 적용 (비대화형)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return react.Init(react.InitOptions{Dir: dir, Blocked: extra, PM: pm, Create: create, Out: cmd.OutOrStdout()})
		},
	}
	initCmd.Flags().StringVar(&pm, "pm", "npm", "리액트 프로젝트 생성 시 사용할 패키지 매니저 (npm/pnpm/yarn)")
	initCmd.Flags().BoolVar(&create, "create", false, "리액트 프로젝트가 아니면 vite로 새로 생성 (대상 디렉터리가 비어있어야 함)")

	reactCmd.AddCommand(initCmd)
	return reactCmd
}

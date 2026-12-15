package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/DiligentP/Boilerplates/internal/guard"
)

func main() {
	var dir string
	var extra []string
	var yes bool

	root := &cobra.Command{
		Use:           "boil",
		Short:         "Boilerplate 도구 모음",
		SilenceUsage:  true,
		SilenceErrors: false,
	}

	guardCmd := &cobra.Command{
		Use:   "guard",
		Short: "@diligentp/ui 사용 규약을 oxlint 설정으로 강제",
	}
	guardCmd.PersistentFlags().StringVarP(&dir, "path", "p", ".", "대상 프로젝트 디렉터리")
	guardCmd.PersistentFlags().StringSliceVar(&extra, "block", nil, "추가로 차단할 패키지 (반복 가능)")

	initCmd := &cobra.Command{
		Use:   "init",
		Short: ".oxlintrc.json에 no-restricted-imports 규칙을 병합 (대화형)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return guard.Init(guard.InitOptions{Dir: dir, Blocked: extra, Yes: yes, Out: cmd.OutOrStdout()})
		},
	}
	initCmd.Flags().BoolVarP(&yes, "yes", "y", false, "대화형 입력 없이 기본값으로 적용 (CI/AI 에이전트용)")

	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "규약 적용 여부 검사 (미적용 시 exit 1)",
		RunE: func(cmd *cobra.Command, args []string) error {
			ok, err := guard.RunCheck(dir, extra, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			if !ok {
				os.Exit(1)
			}
			return nil
		},
	}

	guardCmd.AddCommand(initCmd, checkCmd)
	root.AddCommand(guardCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

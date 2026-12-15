// Package lint implements `boil lint`: the @diligentp/ui convention via oxlint config.
package lint

import (
	"os"

	"github.com/spf13/cobra"
)

// Command builds the `boil lint` command tree.
func Command() *cobra.Command {
	var dir string
	var extra []string

	lintCmd := &cobra.Command{
		Use:   "lint",
		Short: "@diligentp/ui 사용 규약을 oxlint 설정으로 강제",
		Long:  lintLong,
	}
	lintCmd.PersistentFlags().StringVarP(&dir, "path", "p", ".", "대상 프로젝트 디렉터리")
	lintCmd.PersistentFlags().StringSliceVar(&extra, "block", nil, "추가로 차단할 패키지 (반복 가능, 예: --block foo --block \"@bar/*\")")

	initCmd := &cobra.Command{
		Use:     "init",
		Short:   ".oxlintrc.json에 no-restricted-imports 규칙을 병합",
		Long:    initLong,
		Example: initExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return Init(InitOptions{Dir: dir, Blocked: extra, Out: cmd.OutOrStdout()})
		},
	}

	checkCmd := &cobra.Command{
		Use:     "check",
		Short:   "규약 적용 여부 검사 (미적용 시 exit 1)",
		Long:    checkLong,
		Example: checkExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ok, err := RunCheck(dir, extra, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			if !ok {
				os.Exit(1)
			}
			return nil
		},
	}

	doctorCmd := &cobra.Command{
		Use:     "doctor",
		Short:   "oxlint 설치 여부 등 진단성 경고 출력 (exit 0 고정)",
		Long:    doctorLong,
		Example: doctorExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunDoctor(dir, cmd.OutOrStdout())
		},
	}

	lintCmd.AddCommand(initCmd, checkCmd, doctorCmd)
	return lintCmd
}

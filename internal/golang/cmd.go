// Package golang implements `boil go`: gofmt, go vet and golangci-lint conventions.
package golang

import (
	"os"

	"github.com/spf13/cobra"
)

// Command builds the `boil go` command tree.
func Command() *cobra.Command {
	var dir string
	var enable []string

	goCmd := &cobra.Command{
		Use:   "go",
		Short: "Go 프로젝트 gofmt/go vet/golangci-lint 규약 강제",
		Long:  goLong,
	}
	goCmd.PersistentFlags().StringVarP(&dir, "path", "p", ".", "대상 프로젝트 디렉터리")

	initCmd := &cobra.Command{
		Use:     "init",
		Short:   ".golangci.yml에 기본 린터를 병합",
		Long:    initLong,
		Example: initExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return Init(InitOptions{Dir: dir, Enable: enable, Out: cmd.OutOrStdout()})
		},
	}
	initCmd.Flags().StringSliceVar(&enable, "enable", nil, "추가로 켤 린터 (반복 가능, 예: --enable gocritic)")

	checkCmd := &cobra.Command{
		Use:     "check",
		Short:   "gofmt/go vet/golangci-lint 실행 (실패 시 exit 1)",
		Long:    checkLong,
		Example: checkExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ok, err := RunCheck(dir, cmd.OutOrStdout())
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
		Short:   "Go/golangci-lint 설치·버전·설정 진단 (exit 0 고정)",
		Long:    doctorLong,
		Example: doctorExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunDoctor(dir, cmd.OutOrStdout())
		},
	}

	goCmd.AddCommand(initCmd, checkCmd, doctorCmd)
	return goCmd
}

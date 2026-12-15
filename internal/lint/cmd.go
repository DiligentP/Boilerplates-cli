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
			return Init(InitOptions{Dir: dir, Blocked: extra, Out: cmd.OutOrStdout()})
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

	lintCmd.AddCommand(initCmd, checkCmd)
	return lintCmd
}

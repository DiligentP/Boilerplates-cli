// Command boil is a non-interactive CLI that enforces project conventions.
package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/DiligentP/Boilerplates-cli/internal/golang"
	"github.com/DiligentP/Boilerplates-cli/internal/lint"
	"github.com/DiligentP/Boilerplates-cli/internal/react"
	"github.com/DiligentP/Boilerplates-cli/internal/version"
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
  react  리액트 프로젝트 준비 + lint 규약 적용
  go     Go 프로젝트 gofmt/go vet/golangci-lint 규약 강제

그 외:
  version  boil 버전 출력, --check로 최신 버전 확인`,
		Version:       version.Current(),
		SilenceUsage:  true,
		SilenceErrors: false,
	}

	root.AddCommand(lint.Command(), react.Command(), golang.Command(), version.Command())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

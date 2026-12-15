package version

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
)

const versionLong = `현재 boil 버전을 출력한다. --check를 주면 Nexus npm 레지스트리
(@diligentp/boil의 latest 태그)와 비교해 새 버전이 있는지 알려준다.

--check는 정보 제공용이라 새 버전이 있어도, 레지스트리에 닿지 못해도 exit 0이다
(내부망 밖이거나 레지스트리 인증이 필요하면 경고만 출력). 매 실행마다 자동으로
확인하지 않는다 — CI/에이전트가 stdout을 파싱하기 때문이다.

레지스트리는 인증이 필요하다. 토큰은 BOIL_REGISTRY_TOKEN 환경변수, 없으면
프로젝트/홈의 .npmrc에 있는 해당 레지스트리의 _authToken을 쓴다(그 레지스트리로만
전송하고 출력하지 않는다). 주소는 BOIL_REGISTRY 환경변수로 바꿀 수 있다.
릴리즈 바이너리는 빌드 시 태그가 주입되고, 로컬 빌드는 "dev"로 표시된다.`

const versionExample = `  boil version
  boil version --check
  boil --version`

func say(out io.Writer, a ...any) {
	_, _ = fmt.Fprintln(out, a...)
}

// RunCheck prints the current version and whether the registry has a newer one. It never fails.
func RunCheck(out io.Writer, current, registry, token string, client *http.Client) {
	say(out, "현재 버전:", current)
	latest, err := Latest(registry, token, client)
	if err != nil {
		say(out, "경고: 최신 버전을 확인하지 못했습니다:", err.Error())
		return
	}
	say(out, "최신 버전:", latest)
	cmp, ok := Compare(current, latest)
	switch {
	case !ok:
		say(out, "참고: 개발 빌드이거나 버전 형식이 달라 비교하지 않았습니다.")
	case cmp < 0:
		say(out, "새 버전이 있습니다. 업데이트: pnpm up @diligentp/boil (npm 설치) 또는 설치 스크립트를 다시 실행하세요.")
	default:
		say(out, "최신 버전입니다.")
	}
}

// Command builds the `boil version` command.
func Command() *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:     "version",
		Short:   "boil 버전 출력 (--check로 최신 버전 확인)",
		Long:    versionLong,
		Example: versionExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			if !check {
				say(out, "boil", Current())
				return nil
			}
			registry := os.Getenv(RegistryEnv)
			if registry == "" {
				registry = DefaultRegistry
			}
			token := TokenFor(registry, NpmrcFiles()...)
			RunCheck(out, Current(), registry, token, &http.Client{Timeout: 5 * time.Second})
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "레지스트리에서 최신 버전을 확인")
	return cmd
}

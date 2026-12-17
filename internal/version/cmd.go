package version

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
)

const versionLong = `현재 boil 버전을 출력한다. --check를 주면 GitHub 최신 릴리즈와 비교해
새 버전이 있는지 알려준다.

--check는 정보 제공용이라 새 버전이 있어도, GitHub에 닿지 못해도 exit 0이다
(네트워크가 막혔거나 API 요청 한도를 넘으면 경고만 출력). 매 실행마다 자동으로
확인하지 않는다 — CI/에이전트가 stdout을 파싱하기 때문이다.

조회 주소는 BOIL_RELEASE_URL 환경변수로 바꿀 수 있다(GitHub releases API 형식).
릴리즈 바이너리는 빌드 시 태그가 주입되고, 로컬 빌드는 "dev"로 표시된다.`

const versionExample = `  boil version
  boil version --check
  boil --version`

func say(out io.Writer, a ...any) {
	_, _ = fmt.Fprintln(out, a...)
}

// RunCheck prints the current version and whether the latest release is newer. It never fails.
func RunCheck(out io.Writer, current, releaseURL string, client *http.Client) {
	say(out, "현재 버전:", current)
	latest, err := Latest(releaseURL, client)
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
		say(out, "새 버전이 있습니다. 설치 스크립트를 다시 실행해 업데이트하세요.")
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
			releaseURL := os.Getenv(ReleaseURLEnv)
			if releaseURL == "" {
				releaseURL = DefaultReleaseURL
			}
			RunCheck(out, Current(), releaseURL, &http.Client{Timeout: 5 * time.Second})
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "GitHub 최신 릴리즈와 비교해 새 버전 확인")
	return cmd
}

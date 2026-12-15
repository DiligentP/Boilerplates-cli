package lint

// Config file name, rule name and message used by the lint convention.
const (
	ConfigFile = ".oxlintrc.json"
	RuleName   = "no-restricted-imports"
	Message    = "UI는 Nexus의 @diligentp/ui만 사용하세요. 필요한 컴포넌트가 없으면 @diligentp/ui에 추가하세요."
)

// DefaultBlocked are the packages blocked by default.
var DefaultBlocked = []string{
	"antd",
	"@mui/*",
	"@radix-ui/*",
	"styled-components",
}

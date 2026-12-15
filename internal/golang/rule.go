package golang

// Config file name, supported golangci-lint config version and the go.mod marker file.
const (
	ConfigFile    = ".golangci.yml"
	ConfigVersion = "2"
	GoModFile     = "go.mod"
)

// DefaultLinters are the linters boil go init enables.
var DefaultLinters = []string{
	"errcheck",
	"staticcheck",
	"revive",
}

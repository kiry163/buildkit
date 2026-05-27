package spec

type ProjectType string

const (
	TypeHTTP ProjectType = "http"
	TypeCLI  ProjectType = "cli"
)

type ProjectSpec struct {
	Name      string
	Module    string
	Type      ProjectType
	OutputDir string
	Defaults  bool
	HTTP      *HTTPOptions
	CLI       *CLIOptions
}

type HTTPOptions struct {
	Framework string
	Config    string
	Logger    string
	Database  string
	Redis     bool
	Docker    bool
	Makefile  bool
}

type CLIOptions struct{}

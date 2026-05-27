package manifest

type Module struct {
	Name      string       `yaml:"name"`
	Kind      string       `yaml:"kind"`
	Requires  []string     `yaml:"requires"`
	Conflicts []string     `yaml:"conflicts"`
	GoDeps    []GoDep      `yaml:"goDeps"`
	Files     []ModuleFile `yaml:"files"`
}

type ModuleFile struct {
	Src  string `yaml:"src"`
	Dest string `yaml:"dest"`
}

type GoDep struct {
	Module  string `yaml:"module"`
	Version string `yaml:"version"`
}

package manifest

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Module{}, fmt.Errorf("read manifest: %w", err)
	}

	var m Module
	if err := yaml.Unmarshal(data, &m); err != nil {
		return Module{}, fmt.Errorf("unmarshal manifest: %w", err)
	}

	return m, nil
}

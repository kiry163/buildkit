package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
)

func FindRoot(start string) (string, error) {
	dir := start
	for {
		candidate := filepath.Join(dir, "scaffolds")
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("scaffolds directory not found from %s", start)
		}
		dir = parent
	}
}

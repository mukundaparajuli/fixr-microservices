package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadEnvFile searches for filename in the current directory and up to four
// parent directories. This lets services be started either from the repository
// root or from their own module directory.
func LoadEnvFile(filename string, override bool) error {
	path, err := findFileUp(filename, 4)
	if err != nil {
		return err
	}

	if override {
		return godotenv.Overload(path)
	}

	return godotenv.Load(path)
}

func findFileUp(filename string, maxDepth int) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for depth := 0; depth <= maxDepth; depth++ {
		candidate := filepath.Join(dir, filename)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("%s not found in the current directory or its parents", filename)
}

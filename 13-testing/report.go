package testlab

import (
	"os"
	"path/filepath"
	"strings"
)

func WriteReport(dir, name string, lines []string) (string, error) {
	path := filepath.Join(dir, name)
	content := strings.Join(lines, "\n") + "\n"

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}

	return path, nil
}

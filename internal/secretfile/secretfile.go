package secretfile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxSecretBytes = 16 * 1024

// Read accepts either NAME or NAME_FILE. File-backed values never enter the
// container environment or Docker's persisted container configuration.
func Read(name string) (string, error) {
	value := os.Getenv(name)
	path := os.Getenv(name + "_FILE")
	if path == "" {
		return value, nil
	}
	if value != "" {
		return "", fmt.Errorf("%s and %s_FILE cannot both be set", name, name)
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%s_FILE must be an absolute path", name)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s_FILE: %w", name, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s_FILE must name a regular file", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSecretBytes+1))
	if err != nil {
		return "", fmt.Errorf("read %s_FILE: %w", name, err)
	}
	if len(data) == 0 || len(data) > maxSecretBytes || strings.ContainsAny(string(data), "\r\n\x00") {
		return "", errors.New(name + "_FILE contains an empty, oversized, or multiline secret")
	}
	return string(data), nil
}

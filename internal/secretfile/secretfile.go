package secretfile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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
	path = filepath.Clean(path)
	info, err := os.Stat(path) //nolint:gosec // G703: operator-configured absolute secret file path from *_FILE env var
	if err != nil {
		return "", fmt.Errorf("stat %s_FILE: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s_FILE must name a regular file", name)
	}
	// A path can change after Stat. O_NONBLOCK also keeps a swapped-in FIFO
	// from hanging startup before the descriptor's type is checked below.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0) //nolint:gosec // G703: operator-configured absolute secret file path from *_FILE env var
	if err != nil {
		return "", fmt.Errorf("open %s_FILE: %w", name, err)
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s_FILE must name a regular file", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSecretBytes+1))
	if err != nil {
		return "", fmt.Errorf("read %s_FILE: %w", name, err)
	}
	secret := string(data)
	if len(data) == 0 || len(data) > maxSecretBytes || strings.ContainsAny(secret, "\r\n\x00") || strings.TrimSpace(secret) != secret {
		return "", errors.New(name + "_FILE contains an empty, oversized, multiline, or whitespace-padded secret")
	}
	return secret, nil
}

package secretfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileSecret(t *testing.T) {
	const name = "CHICANE_TEST_SECRET"
	t.Setenv(name, "")
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("test-secret-value"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(name+"_FILE", path)
	got, err := Read(name)
	if err != nil || got != "test-secret-value" {
		t.Fatalf("Read() = %q, %v", got, err)
	}
	t.Setenv(name, "also-in-env")
	if _, err := Read(name); err == nil {
		t.Fatal("environment and file together were accepted")
	}
	t.Setenv(name, "")
	for _, invalid := range []string{"", "line\nfeed", strings.Repeat("x", maxSecretBytes+1)} {
		if err := os.WriteFile(path, []byte(invalid), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(name); err == nil {
			t.Fatalf("invalid file secret of length %d was accepted", len(invalid))
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", path); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(name); err == nil {
		t.Fatal("missing file target was accepted")
	}
}

package pathx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// checkIs notices a directory that was replaced or removed since.
func TestCheckIs(t *testing.T) {
	directory, other := t.TempDir(), t.TempDir()
	info, err := os.Stat(directory)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkIs(info, directory); err != nil {
		t.Errorf("the same directory: %v", err)
	}
	if err := checkIs(info, other); err == nil {
		t.Error("another directory passed")
	}
	if err := checkIs(info, filepath.Join(other, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a missing directory: %v", err)
	}
}

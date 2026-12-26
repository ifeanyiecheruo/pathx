package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// Wherever the uploads are, they are their own root, so that nothing in them
// leads out, not even to the directory they are in.
func TestUploadsDirectoryIsItsOwnRoot(t *testing.T) {
	current, absolute := t.TempDir(), t.TempDir()
	t.Chdir(current)
	for argument, want := range map[string]string{
		"":           filepath.Join(os.TempDir(), "image-server"),
		"a/uploads":  filepath.Join(current, "a", "uploads"),
		"../uploads": filepath.Join(filepath.Dir(current), "uploads"),
		absolute:     absolute,
	} {
		got, err := uploadsDirectory(argument)
		if err != nil || got.String() != want || got.Root() != got {
			t.Errorf("-directory %q = %q with the root %q, %v; want %q, its own root", argument, got, got.Root(), err, want)
		}
	}
}

// With all it needs it gets as far as listening, for which this address is
// invalid.
func TestRunMakesUploads(t *testing.T) {
	uploads := filepath.Join(t.TempDir(), "a", "uploads")
	arguments := []string{"-username", "someone", "-password", "secret", "-address", "localhost:-1", "-directory", uploads}
	if err := run(arguments, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("it listens on port -1")
	}
	if info, err := os.Stat(uploads); err != nil || !info.IsDir() {
		t.Errorf("the uploads: %v, %v", info, err)
	}
}

func TestRunRefusesArguments(t *testing.T) {
	if err := run([]string{"-password"}, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("a flag without its value was accepted")
	}
	if err := run([]string{"-username", "someone", "-password", "secret", "-directory", "a\x00"}, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("a directory that is no path was accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-username", "someone", "-password", "secret", "-directory", filepath.Join(file, "uploads")}, slog.New(slog.DiscardHandler)); err == nil {
		t.Error("a directory in a file was accepted")
	}
}

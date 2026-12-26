package pathx

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The constructors refuse what a path cannot hold; the Convert ones fix
// separators first.
func TestConstructors(t *testing.T) {
	if _, err := ParseOSPath(atTop("a\x00b")); err == nil {
		t.Error("ParseOSPath accepted a NUL")
	}
	joined := mustDirectory(t, atTop("a"), "b")
	if converted, err := ConvertToOSPath(atTop("a"), "b"); err != nil || converted != joined {
		t.Errorf("ConvertToOSPath = %q, %v; want ParseOSPath's %q", converted, err, joined)
	}
	if _, err := ParseOSPath(atTop("a"), "b\x00"); err == nil {
		t.Error("ParseOSPath accepted a NUL")
	}
	if got := joined.Join(MustParseOSSubPath("c")); got.Name() != "c" {
		t.Errorf("Join = %q", got)
	}
	if _, err := joined.ConvertAndJoin("c\x00"); err == nil {
		t.Error("ConvertAndJoin accepted a NUL")
	}
}

// WalkDir gives each entry's path, and can skip a directory.
func TestOnDisk(t *testing.T) {
	temporary := mustDirectory(t, t.TempDir())
	directory := temporary.Join(MustParseOSSubPath("x", "y"))
	if err := directory.MkdirAll(0o755); err != nil || !isDirectory(directory) {
		t.Fatalf("MkdirAll: %v", err)
	}
	file := directory.Join(MustParseOSSubPath("f.txt"))
	if err := file.WriteFile([]byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, err := file.ReadFile(); err != nil || string(data) != "hi" || !exists(file) {
		t.Errorf("ReadFile = %q, %v", data, err)
	}
	if err := directory.Join(MustParseOSSubPath("sub")).MkdirAll(0o755); err != nil {
		t.Fatal(err)
	}
	var walked []OSPath
	err := temporary.WalkDir(func(entry DirEntry, err error) error {
		if err != nil {
			return err
		}
		walked = append(walked, entry.Path)
		if entry.Name() == "sub" {
			return filepath.SkipDir
		}
		return nil
	})
	want := []OSPath{temporary, temporary.Join(MustParseOSSubPath("x")), directory, file, directory.Join(MustParseOSSubPath("sub"))}
	if err != nil || !slices.Equal(walked, want) {
		t.Errorf("WalkDir = %v, %v; want %v", walked, err, want)
	}
}

// Parsing cleans: "." and ".." resolve away.
func TestParseCleans(t *testing.T) {
	separator := string(filepath.Separator)
	text := atTop() + strings.Join([]string{"a", ".", "b", "..", "c"}, separator)
	if parsed, want := mustDirectory(t, text), mustDirectory(t, atTop("a", "c")); parsed != want {
		t.Errorf("ParseOSPath(%q) = %q, want %q", text, parsed, want)
	}
}

// atTop is the absolute path of names below the top of the file system, on
// the drive that holds temporary files on Windows.
func atTop(names ...string) string {
	top := filepath.VolumeName(os.TempDir()) + string(filepath.Separator)
	return filepath.Join(append([]string{top}, names...)...)
}

func mustDirectory(t *testing.T, text ...string) OSPath {
	t.Helper()
	parsed, err := ParseOSPath(text...)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// exists reports whether something is at path; false on any error.
func exists(path OSPath) bool {
	_, err := path.Stat()
	return err == nil
}

// isDirectory reports whether a directory is at path; false on any error.
func isDirectory(path OSPath) bool {
	info, err := path.Stat()
	return err == nil && info.IsDir()
}

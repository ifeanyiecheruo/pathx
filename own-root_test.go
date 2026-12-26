package pathx_test

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Every file operation works on a file that is its own root, though os.Root
// opens only directories.
func TestFileAsRoot(t *testing.T) {
	file := pathxtest.MustPath(t.TempDir(), "f.txt")
	if _, err := file.ReadFile(); err == nil || exists(file) || isDirectory(file) {
		t.Errorf("before it is written: read gives %v, exists %v, is a directory %v", err, exists(file), isDirectory(file))
	}
	mustWrite(t, file, "hi")
	if data, err := file.ReadFile(); err != nil || string(data) != "hi" || !exists(file) || isDirectory(file) {
		t.Errorf("read %q, %v; exists %v, is a directory %v", data, err, exists(file), isDirectory(file))
	}
	if info, err := file.Stat(); err != nil || info.Name() != "f.txt" || info.Size() != 2 {
		t.Errorf("Stat = %v, %v", info, err)
	}
	if err := file.Chmod(0o444); err != nil {
		t.Errorf("Chmod: %v", err)
	}
	if info, err := file.Stat(); err != nil || info.Mode().Perm()&0o200 != 0 {
		t.Errorf("after Chmod: %v, %v; want it read-only", info, err)
	}
	if err := file.Chmod(0o644); err != nil {
		t.Errorf("Chmod back: %v", err)
	}
	if entries, err := fs.ReadDir(file.DirFS(), "."); err == nil {
		t.Errorf("listed a file: %v", entries)
	}
	if err := file.MkdirAll(0o755); err == nil {
		t.Error("made a directory where a file is")
	}
	below := file.Join(pathxtest.MustSubPath("x"))
	if err := below.WriteFile([]byte("hi"), 0o644); err == nil || exists(below) {
		t.Error("wrote a file below a file")
	}
}

// WalkDir visits a file that is its own root once, and what visit returns ends
// the walk as it does for a directory.
func TestWalkDirFileAsRoot(t *testing.T) {
	file := mustWrite(t, pathxtest.MustPath(t.TempDir(), "f.txt"), "hi")
	for _, testCase := range []struct{ returned, want error }{
		{nil, nil}, {fs.SkipDir, nil}, {fs.SkipAll, nil}, {fs.ErrInvalid, fs.ErrInvalid},
	} {
		var walked []pathx.OSPath
		err := file.WalkDir(func(entry pathx.DirEntry, err error) error {
			if err != nil || entry.IsDir() || entry.Name() != "f.txt" {
				t.Errorf("visited %v, %v", entry, err)
			}
			walked = append(walked, entry.Path)
			return testCase.returned
		})
		if err != testCase.want || !slices.Equal(walked, []pathx.OSPath{file}) {
			t.Errorf("visit returns %v: WalkDir = %v over %v; want %v over the file", testCase.returned, err, walked, testCase.want)
		}
	}
}

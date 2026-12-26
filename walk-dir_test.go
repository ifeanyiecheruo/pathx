package pathx_test

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// If nothing is where the walk starts, visit is told so once, and decides what
// becomes of it, whether that is a root, below one, or below a missing one.
func TestWalkDirMissing(t *testing.T) {
	missing, sub := pathxtest.MustPath(t.TempDir(), "missing"), pathxtest.MustSubPath("x")
	for name, start := range map[string]pathx.OSPath{
		"a root":               missing,
		"below a root":         pathxtest.MustPath(t.TempDir()).Join(sub),
		"below a missing root": missing.Join(sub),
	} {
		for _, testCase := range []struct{ returned, want error }{
			{nil, nil}, {fs.SkipDir, nil}, {fs.SkipAll, nil}, {errBroken, errBroken},
		} {
			visited := 0
			err := start.WalkDir(func(entry pathx.DirEntry, err error) error {
				visited++
				if !errors.Is(err, fs.ErrNotExist) || entry.Path != start || entry.DirEntry != nil {
					t.Errorf("%s: visited %q, %v, %v; want %q, and that it is missing", name, entry.Path, entry.DirEntry, err, start)
				}
				return testCase.returned
			})
			if visited != 1 || !errors.Is(err, testCase.want) {
				t.Errorf("%s: visit returns %v: WalkDir = %v after %d visits; want %v after 1", name, testCase.returned, err, visited, testCase.want)
			}
		}
	}
}

// The zero OSPath is a mistake in the program, not something to visit.
func TestWalkDirZero(t *testing.T) {
	err := pathx.OSPath{}.WalkDir(func(pathx.DirEntry, error) error {
		t.Error("visited the zero OSPath")
		return nil
	})
	if err == nil {
		t.Error("no error")
	}
}

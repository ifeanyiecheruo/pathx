package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Root is the path another was made from, however far below it that is, and a
// path made from text is its own root.
func TestOSPathRoot(t *testing.T) {
	directory := pathxtest.MustPath(atTop("project"))
	file := pathxtest.MustPath(atTop("project", "f.txt"))
	below := directory.Join(pathxtest.MustSubPath("a/b"))
	for _, testCase := range []struct{ path, want pathx.OSPath }{
		{directory, directory},
		{directory.Join(pathxtest.MustSubPath(".")), directory},
		{below, directory},
		{below.Root(), directory},
		{file, file},
		{pathx.OSPath{}, pathx.OSPath{}},
	} {
		if got := testCase.path.Root(); got != testCase.want {
			t.Errorf("the root of %q = %q; want %q", testCase.path, got, testCase.want)
		}
	}
}

// The root shares its paths' confinement, so files can be renamed between
// what is below it and what they came from.
func TestOSPathRootOnDisk(t *testing.T) {
	from := pathxtest.MustPath(t.TempDir()).Join(pathxtest.MustSubPath("f.txt"))
	if err := from.WriteFile([]byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	to := from.Root().Join(pathxtest.MustSubPath("g.txt"))
	if err := from.Rename(to); err != nil || exists(from) || !exists(to) {
		t.Errorf("Rename: %v; f.txt exists %v, g.txt exists %v", err, exists(from), exists(to))
	}
}

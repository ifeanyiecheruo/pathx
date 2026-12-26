package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// A path outside an OSPath's root is a new OSPath, built from the old one's
// text, with a root of its own.
func TestBuildOutsideRoot(t *testing.T) {
	root := pathxtest.MustPath(atTop("project", "app"))
	for _, testCase := range []struct {
		from pathx.OSPath
		text string
		want string
	}{
		{root, "../example.txt", atTop("project", "example.txt")},
		{root.Join(pathxtest.MustSubPath("sub")), "../../example.txt", atTop("project", "example.txt")},
		{root, "a/../../b/example.txt", atTop("project", "b", "example.txt")},
		{root, "../../../example.txt", atTop("example.txt")}, // there is nothing above the top
	} {
		want := pathxtest.MustPath(testCase.want)
		if got, err := pathx.ConvertToOSPath(testCase.from.String(), testCase.text); err != nil || got != want {
			t.Errorf("%q from %q = %q, %v; want %q", testCase.text, testCase.from, got, err, want)
		}
	}
}

// A path's own text makes it a root, and ".." after it makes the directory it
// is in one.
func TestBuildOwnRoot(t *testing.T) {
	directory := pathxtest.MustPath(atTop("project")).Join(pathxtest.MustSubPath("sub"))
	own, err := pathx.ParseOSPath(directory.String())
	if err != nil || own.String() != directory.String() || own.Root() != own {
		t.Errorf("%q as its own root = %q, %v, its root %q; want itself, twice", directory, own, err, own.Root())
	}
	above, err := pathx.ParseOSPath(directory.String(), "..")
	if err != nil || above != directory.Root() {
		t.Errorf("the directory %q is in = %q, %v; want %q", directory, above, err, directory.Root())
	}
}

// The zero OSPath is no path, so nothing can be built from its text: it does
// not stand for the current directory.
func TestBuildFromZeroOSPath(t *testing.T) {
	for _, build := range []func(text ...string) (pathx.OSPath, error){
		pathx.ParseOSPath, pathx.ConvertToOSPath,
	} {
		if got, err := build((pathx.OSPath{}).String(), "example.txt"); err == nil {
			t.Errorf("example.txt from the zero OSPath = %q; want an error", got)
		}
	}
}

// The new path reaches the disk, though the old one could not.
func TestBuildOutsideRootOnDisk(t *testing.T) {
	outer := pathxtest.MustPath(t.TempDir())
	inner := pathxtest.MustPath(outer.Join(pathxtest.MustSubPath("inner")).String())
	if err := inner.MkdirAll(0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := inner.ConvertAndJoin("../f.txt"); err == nil {
		t.Error("ConvertAndJoin left the root")
	}
	file, err := pathx.ConvertToOSPath(inner.String(), "../f.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := file.WriteFile([]byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, err := outer.Join(pathxtest.MustSubPath("f.txt")).ReadFile(); err != nil || string(data) != "hi" {
		t.Errorf("read %q, %v; want what was written outside the inner root", data, err)
	}
}

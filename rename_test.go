package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

func mustWrite(t *testing.T, file pathx.OSPath, text string) pathx.OSPath {
	t.Helper()
	if err := file.WriteFile([]byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

// checkRenamed renames from to to, and checks that what was at from, a file
// holding text, is at to and only there.
func checkRenamed(t *testing.T, from, to pathx.OSPath, text string) {
	t.Helper()
	if err := from.Rename(to); err != nil {
		t.Errorf("rename %q to %q: %v", from, to, err)
		return
	}
	if data, err := to.ReadFile(); err != nil || string(data) != text || exists(from) {
		t.Errorf("after renaming %q to %q: read %q, %v, the old path exists %v", from, to, data, err, exists(from))
	}
}

// The two paths need not have the same root: a file can be written beside
// another and renamed over it, or moved to an unrelated directory.
func TestRenameBetweenRoots(t *testing.T) {
	project := pathxtest.MustPath(t.TempDir())
	folder := project.Join(pathxtest.MustSubPath("a"))
	if err := folder.MkdirAll(0o755); err != nil {
		t.Fatal(err)
	}
	file := mustWrite(t, folder.Join(pathxtest.MustSubPath("f.txt")), "old")
	beside, err := pathx.ConvertToOSPath(file.String(), "..")
	if err != nil {
		t.Fatal(err)
	}
	checkRenamed(t, mustWrite(t, beside.Join(pathxtest.MustSubPath("f.tmp")), "new"), file, "new")

	elsewhere := pathxtest.MustPath(t.TempDir())
	checkRenamed(t, file, elsewhere.Join(pathxtest.MustSubPath("g.txt")), "new")

	mustWrite(t, folder.Join(pathxtest.MustSubPath("h.txt")), "inside")
	moved := elsewhere.Join(pathxtest.MustSubPath("moved"))
	if err := folder.Rename(moved); err != nil || exists(folder) {
		t.Fatalf("rename a directory: %v; the old one exists %v", err, exists(folder))
	}
	if data, err := moved.Join(pathxtest.MustSubPath("h.txt")).ReadFile(); err != nil || string(data) != "inside" {
		t.Errorf("read %q, %v in the renamed directory", data, err)
	}
}

// A root itself can be renamed, and renamed onto: the text it was made from
// says where it is.
func TestRenameRoot(t *testing.T) {
	folder := pathxtest.MustPath(t.TempDir())
	file := mustWrite(t, pathxtest.MustPath(folder.String(), "f.txt"), "new")
	old := mustWrite(t, pathxtest.MustPath(folder.String(), "g.txt"), "old")
	checkRenamed(t, file, old, "new")
	below := folder.Join(pathxtest.MustSubPath("h.txt"))
	checkRenamed(t, old, below, "new")
	checkRenamed(t, below, file, "new")

	directory := pathxtest.MustPath(folder.String(), "directory")
	if err := directory.MkdirAll(0o755); err != nil {
		t.Fatal(err)
	}
	moved := folder.Join(pathxtest.MustSubPath("moved"))
	if err := directory.Rename(moved); err != nil || exists(directory) || !isDirectory(moved) {
		t.Errorf("rename a root directory: %v; the old one exists %v", err, exists(directory))
	}
}

// Nothing is renamed into itself or over a directory, and the zero OSPath is
// no path.
func TestRenameRefuses(t *testing.T) {
	root, other := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	file := mustWrite(t, root.Join(pathxtest.MustSubPath("f.txt")), "hi")
	name := pathxtest.MustSubPath("x")
	for _, testCase := range []struct{ from, to pathx.OSPath }{
		{file, other},
		{file, root},
		{root, root.Join(name)},
		{file, pathx.OSPath{}},
		{pathx.OSPath{}, other.Join(name)},
		{pathx.OSPath{}, pathx.OSPath{}},
		{root.Join(name), other.Join(name)},               // nothing to rename
		{file, other.Join(pathxtest.MustSubPath("no/x"))}, // no directory to rename into
	} {
		if err := testCase.from.Rename(testCase.to); err == nil {
			t.Errorf("rename %q to %q succeeded", testCase.from, testCase.to)
		}
	}
	if !exists(file) || !isDirectory(root) || !isDirectory(other) {
		t.Error("a refused rename changed something")
	}
}

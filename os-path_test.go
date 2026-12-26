package pathx

import (
	"path/filepath"
	"slices"
	"testing"
)

// An OSSubPath stays below where it starts: absolute, empty or upward text
// is refused, piece by piece, so an absolute piece is not made relative.
func TestOSSubPath(t *testing.T) {
	for _, testCase := range []struct {
		pieces []string
		valid  bool
	}{
		{[]string{"package.json"}, true},
		{[]string{"a", "b"}, true},
		{[]string{"."}, true},
		{[]string{filepath.FromSlash("a/../b")}, true},
		{[]string{filepath.FromSlash("../x")}, false},
		{[]string{filepath.FromSlash("a/../..")}, false},
		{[]string{""}, false},
		{[]string{"a", filepath.FromSlash("/x")}, false},
		{[]string{string(filepath.Separator) + "x"}, false},
	} {
		if _, err := ParseOSSubPath(testCase.pieces...); (err == nil) != testCase.valid {
			t.Errorf("ParseOSSubPath(%q) = %v, want valid %v", testCase.pieces, err, testCase.valid)
		}
	}
	if got := MustParseOSSubPath("a").Join(MustParseOSSubPath("b")); got.String() != filepath.Join("a", "b") {
		t.Errorf("Join = %q", got)
	}
	if (OSSubPath{}).String() != "." {
		t.Error("the zero OSSubPath is not .")
	}
}

// A path made from text is its own root; joins go below the root, which stays
// the same.
func TestOSPathConstructors(t *testing.T) {
	directory, err := ParseOSPath(atTop("project"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := directory.Join(MustParseOSSubPath("package.json"))
	if manifest.String() != atTop("project", "package.json") || manifest.Name() != "package.json" || manifest.Ext() != ".json" {
		t.Errorf("Join = %q", manifest)
	}
	if got := manifest.Root(); got != directory {
		t.Errorf("Root = %q; want %q", got, directory)
	}
	if _, err := directory.ConvertAndJoin("../outside"); err == nil {
		t.Error("ConvertAndJoin reached above the root")
	}
	file, err := ParseOSPath(atTop("project"), "package.json")
	if err != nil || file.String() != manifest.String() || file.Root() != file {
		t.Errorf("ParseOSPath = %q, %v (root %q); want project/package.json, its own root", file, err, file.Root())
	}
}

// The file operations work below the root: write, read, make directories,
// and walk, each entry's path in the same root.
func TestOSPathOnDisk(t *testing.T) {
	root := mustDirectory(t, t.TempDir())
	sub := root.Join(MustParseOSSubPath("sub"))
	if err := sub.MkdirAll(0o755); err != nil || !isDirectory(sub) {
		t.Fatalf("MkdirAll: %v", err)
	}
	file := root.Join(MustParseOSSubPath("f.txt"))
	if err := file.WriteFile([]byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, err := file.ReadFile(); err != nil || string(data) != "hi" || !exists(file) || isDirectory(file) {
		t.Errorf("ReadFile = %q, %v", data, err)
	}
	if exists(root.Join(MustParseOSSubPath("missing"))) {
		t.Error("a missing file exists")
	}
	var walked []OSPath
	if err := root.WalkDir(func(entry DirEntry, err error) error {
		if err != nil {
			return err
		}
		walked = append(walked, entry.Path)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if want := []OSPath{root, file, sub}; !slices.Equal(walked, want) {
		t.Errorf("WalkDir = %v, want %v", walked, want)
	}
	if _, err := (OSPath{}).ReadFile(); err == nil {
		t.Error("the zero OSPath read a file")
	}

	renamed := root.Join(MustParseOSSubPath("sub", "g.txt"))
	if err := file.Rename(renamed); err != nil || exists(file) || !exists(renamed) {
		t.Errorf("Rename: %v; f.txt exists %v, sub/g.txt exists %v", err, exists(file), exists(renamed))
	}
}

// Name and Ext read the path in place, and String and Join each build the
// joined path in one allocation: nothing builds a slice to join with.
// Ext of the root itself is the root's.
func TestOSPathAttributesAllocate(t *testing.T) {
	file := mustDirectory(t, atTop("project")).Join(MustParseOSSubPath("sub", "f.txt"))
	root := mustDirectory(t, atTop("archive.d"))
	if allocations := testing.AllocsPerRun(100, func() { _ = file.Name(); _ = file.Ext(); _ = root.Name() }); allocations != 0 {
		t.Errorf("Name and Ext allocated %v times; want none", allocations)
	}
	if allocations := testing.AllocsPerRun(100, func() { _ = file.String() }); allocations > 1 {
		t.Errorf("String allocated %v times; want at most one, for the joined path", allocations)
	}
	lib, index := MustParseOSSubPath("lib"), MustParseOSSubPath("index.js")
	if allocations := testing.AllocsPerRun(100, func() { _ = file.Join(lib, index) }); allocations > 1 {
		t.Errorf("Join of two allocated %v times; want one, for the joined path", allocations)
	}
	if root.Name() != "archive.d" || root.Ext() != ".d" || file.Ext() != ".txt" {
		t.Errorf("root %q ext %q, file ext %q", root.Name(), root.Ext(), file.Ext())
	}
}

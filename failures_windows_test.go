//go:build windows

package pathx_test

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// A program can go around Windows to make a file with a name that others
// cannot use. It is reported, not passed over, or taken for the file "x".
func TestWindowsNamesOnDisk(t *testing.T) {
	directory := t.TempDir()
	odd := `\\?\` + directory + `\x.`
	mustSucceed(t, os.WriteFile(odd, nil, 0o600))
	defer func() { mustSucceed(t, os.Remove(odd)) }()
	root := pathxtest.MustPath(directory)
	if err := root.WalkDir(func(_ pathx.DirEntry, err error) error { return err }); err == nil {
		t.Error("WalkDir gave a name that ends with a dot")
	}
	if found, err := root.Glob("*"); err == nil {
		t.Errorf("Glob = %q; want an error", found)
	}
}

func TestWindowsCopyFSRefusesNames(t *testing.T) {
	if err := pathxtest.MustPath(t.TempDir()).CopyFS(fstest.MapFS{"a:b": {}}); err == nil {
		t.Error("CopyFS made a file whose name Windows cannot hold")
	}
}

// A share is all volume, with no separator after it.
func TestWindowsShareAsRoot(t *testing.T) {
	share := pathxtest.MustPath(`\\server\share`)
	if got := share.Join(pathxtest.MustSubPath("a"), pathxtest.MustSubPath("b")); got.String() != `\\server\share\a\b` {
		t.Errorf("joined onto a share: %q", got)
	}
}

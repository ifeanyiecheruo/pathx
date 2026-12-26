//go:build !windows

package pathx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// A symlink out of a root is refused below that root, but followed when it is
// made a root itself. (Windows needs a privilege to make one.)
func TestSymlinkAsRootIsFollowed(t *testing.T) {
	outside, inside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "f.txt"), []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(inside, "link")); err != nil {
		t.Fatal(err)
	}
	link, file := pathxtest.MustPath(inside).Join(pathxtest.MustSubPath("link")), pathxtest.MustSubPath("f.txt")
	if data, err := link.Join(file).ReadFile(); err == nil {
		t.Errorf("read %q through a symlink out of the root", data)
	}
	if data, err := pathxtest.MustPath(link.String()).Join(file).ReadFile(); err != nil || string(data) != "hi" {
		t.Errorf("read %q, %v below the symlink as a root; want the file", data, err)
	}
}

// A file is no different: a symlink to one is followed when it is a root, and
// refused when it is joined onto the directory it is in.
func TestSymlinkedFileAsRootIsFollowed(t *testing.T) {
	outside, inside := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	target := mustWrite(t, outside.Join(pathxtest.MustSubPath("f.txt")), "hi")
	link := inside.Join(pathxtest.MustSubPath("link"))
	if err := os.Symlink(target.String(), link.String()); err != nil {
		t.Fatal(err)
	}
	if data, err := link.ReadFile(); err == nil {
		t.Errorf("read %q through a symlink out of the root", data)
	}
	if data, err := pathxtest.MustPath(link.String()).ReadFile(); err != nil || string(data) != "hi" {
		t.Errorf("read %q, %v from the symlink as a root; want the file", data, err)
	}
}

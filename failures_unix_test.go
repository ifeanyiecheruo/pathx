//go:build !windows

package pathx_test

import (
	"testing"
	"testing/fstest"

	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// A tree is copied with its symlinks, from pathx's own file system too.
// (Windows needs a privilege to make them.)
func TestCopyFSSymlinks(t *testing.T) {
	from, to := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	link := pathxtest.MustSubPath("link")
	mustWrite(t, from.Join(pathxtest.MustSubPath("f")), "hi")
	mustSucceed(t, from.Join(link).Symlink("f"))
	mustSucceed(t, fstest.TestFS(from.DirFS(), "f", "link"))
	mustSucceed(t, to.CopyFS(from.DirFS()))
	if target, err := to.Join(link).Readlink(); err != nil || target != "f" {
		t.Errorf("the copied symlink leads to %q, %v", target, err)
	}
	checkHolds(t, to.Join(link), "hi")
}

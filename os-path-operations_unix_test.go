//go:build !windows

package pathx_test

import (
	"errors"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// No operation below a root follows a symlink out of it: not one on the way,
// nor one at the path itself. (Windows needs a privilege to make one.)
func TestOperationsRefuseSymlinksOut(t *testing.T) {
	t.Chdir(t.TempDir())
	outside, inside := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	secret := mustWrite(t, outside.Join(pathxtest.MustSubPath("f")), "token")
	long := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	mustSucceed(t, secret.Chtimes(long, long))
	folder, file := inside.Join(pathxtest.MustSubPath("folder")), inside.Join(pathxtest.MustSubPath("file"))
	mustSucceed(t, folder.Symlink(outside.String()))
	mustSucceed(t, file.Symlink(secret.String()))
	through, fresh := folder.Join(pathxtest.MustSubPath("f")), folder.Join(pathxtest.MustSubPath("new"))
	mine := mustWrite(t, inside.Join(pathxtest.MustSubPath("mine")), "mine")
	elsewhere := pathxtest.MustPath(t.TempDir(), "x")

	only := func(_ any, err error) error { return err }
	_, _, createTempError := folder.CreateTemp("a")
	attempts := map[string]error{
		"OpenRoot": only(folder.OpenRoot()), "Chdir": folder.Chdir(), "CreateTemp": createTempError,
		"MkdirTemp": only(folder.MkdirTemp("a")), "Mkdir": fresh.Mkdir(0o700), "Symlink": fresh.Symlink("f"),
		"CopyFS":  folder.CopyFS(fstest.MapFS{"new": {}}),
		"DirFS":   only(inside.DirFS().Open("folder/f")),
		"Link to": mine.Link(fresh), "Link to, own root": pathxtest.MustPath(mine.String()).Link(fresh),
		"Link from": through.Link(inside.Join(pathxtest.MustSubPath("y"))), "Link from, own root": through.Link(elsewhere),
		"Link of a symlink, own root": file.Link(elsewhere),
		"Remove":                      through.Remove(), "RemoveAll": through.RemoveAll(),
		"Lstat": only(through.Lstat()), "Readlink": only(through.Readlink()), "Lchown": through.Lchown(-1, -1),
	}
	for name, path := range map[string]pathx.OSPath{"on the way": through, "at the path": file} {
		attempts["Open "+name] = only(path.Open())
		attempts["Create "+name] = only(path.Create())
		attempts["OpenFile "+name] = only(path.OpenFile(os.O_RDWR|os.O_TRUNC, 0))
		attempts["Truncate "+name] = path.Truncate(0)
		attempts["Chown "+name] = path.Chown(-1, -1)
		attempts["Chtimes "+name] = path.Chtimes(time.Now(), time.Now())
	}
	for name, err := range attempts {
		if err == nil {
			t.Errorf("%s left the root", name)
		}
	}
	checkHolds(t, secret, "token")
	if entries, err := fs.ReadDir(outside.DirFS(), "."); err != nil || len(entries) != 1 {
		t.Errorf("outside the root there is now %v, %v", entries, err)
	}
	if info, err := secret.Stat(); err != nil || !info.ModTime().Equal(long) {
		t.Errorf("the file outside the root changed: %v, %v", info, err)
	}
}

// Removing a symlink, even with RemoveAll, leaves what it points to.
func TestRemoveSymlink(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		outside := pathxtest.MustPath(t.TempDir())
		kept := mustWrite(t, outside.Join(pathxtest.MustSubPath("f")), "kept")
		removeAll := func() error { return path.RemoveAll(pathx.RemoveAllOptions{RemoveRoot: true}) }
		for name, remove := range map[string]func() error{"Remove": path.Remove, "RemoveAll": removeAll} {
			mustSucceed(t, path.Symlink(outside.String()))
			mustSucceed(t, remove())
			if _, err := path.Lstat(); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s left the symlink: %v", name, err)
			}
		}
		mustSucceed(t, path.Mkdir(0o755))
		mustSucceed(t, path.Join(pathxtest.MustSubPath("link")).Symlink(outside.String()))
		mustSucceed(t, removeAll())
		checkHolds(t, kept, "kept")
	})
}

// A symlink's target is kept as written, and followed below a root if it stays
// in it; Lstat describes the symlink, Stat the file.
func TestSymlink(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		mustSucceed(t, path.Symlink("target"))
		mustWrite(t, pathxtest.MustPath(path.String(), "..", "target"), "hi")
		checkHolds(t, path, "hi")
		if target, err := path.Readlink(); err != nil || target != "target" {
			t.Errorf("Readlink = %q, %v", target, err)
		}
		if info, err := path.Lstat(); err != nil || info.Mode()&fs.ModeSymlink == 0 {
			t.Errorf("Lstat = %v, %v; want the symlink", info, err)
		}
		mustSucceed(t, path.Lchown(os.Getuid(), os.Getgid()))
		mustSucceed(t, path.Chown(os.Getuid(), os.Getgid()))
	})
}

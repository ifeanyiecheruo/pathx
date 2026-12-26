//go:build !windows

package pathx_test

import (
	"os"
	"testing"

	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Each end stays below its own root: a symlink on the way that points out of
// it is refused, though one that stays below it is followed, and a symlink
// renamed is itself moved. (Windows needs a privilege to make one.)
func TestRenameBetweenRootsRefusesSymlinksOut(t *testing.T) {
	outside, inside, other := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	name := pathxtest.MustSubPath("f.txt")
	secret := mustWrite(t, outside.Join(name), "token")
	link, real := inside.Join(pathxtest.MustSubPath("link")), inside.Join(pathxtest.MustSubPath("real"))
	within := inside.Join(pathxtest.MustSubPath("within"))
	if err := real.MkdirAll(0o755); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{outside.String(), link.String()}, {"real", within.String()}} {
		if err := os.Symlink(pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := link.Join(name).Rename(other.Join(name)); err == nil {
		t.Error("renamed a file from outside the root")
	}
	mine := mustWrite(t, other.Join(pathxtest.MustSubPath("mine")), "mine")
	if err := mine.Rename(link.Join(name)); err == nil {
		t.Error("renamed a file to outside the root")
	}
	if data, err := secret.ReadFile(); err != nil || string(data) != "token" || !exists(mine) {
		t.Errorf("a refused rename changed something: %q, %v, mine exists %v", data, err, exists(mine))
	}
	checkRenamed(t, mine, within.Join(name), "mine")
	if !exists(real.Join(name)) {
		t.Error("a rename through a symlink below the root did not follow it")
	}
	if err := link.Rename(other.Join(pathxtest.MustSubPath("link"))); err != nil || !exists(secret) {
		t.Errorf("rename the symlink itself: %v; what it points to exists %v", err, exists(secret))
	}
}

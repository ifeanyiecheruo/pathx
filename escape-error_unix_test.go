//go:build !windows

package pathx_test

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// A symlink that leads out gives an EscapeError too, with the system's own
// error in it. (Windows needs a privilege to make one.)
func TestEscapeErrorForSymlinks(t *testing.T) {
	root, other := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	link := root.Join(pathxtest.MustSubPath("link"))
	mustSucceed(t, os.Symlink(t.TempDir(), link.String()))
	file := link.Join(pathxtest.MustSubPath("f"))
	_, open := file.Open()
	walked := 0
	walk := link.WalkDir(func(_ pathx.DirEntry, err error) error {
		walked++
		checkEscape(t, "what WalkDir tells visit", err, link.String(), root.String())
		return err
	})
	if walked != 1 {
		t.Errorf("WalkDir called visit %d times", walked)
	}
	for operation, err := range map[string]error{
		"Open":      open,
		"WriteFile": file.WriteFile(nil, 0o600),
		"MkdirAll":  file.MkdirAll(0o755),
		"Remove":    file.Remove(),
		"Rename":    file.Rename(other.Join(pathxtest.MustSubPath("f"))),
	} {
		checkEscape(t, operation, err, file.String(), root.String())
		var cause *fs.PathError
		if !errors.As(err, &cause) {
			t.Errorf("%s: %v; want the system's error in it", operation, err)
		}
	}
	checkEscape(t, "WalkDir", walk, link.String(), root.String())
	_, err := link.DirFS().Open("f")
	checkEscape(t, "DirFS", err, file.String(), root.String())
}

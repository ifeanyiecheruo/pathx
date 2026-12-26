package pathx_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// A name can lead to the root it is joined onto, which RemoveAll removes only
// if it is told to.
func TestRemoveAllRefusesRoot(t *testing.T) {
	root := pathxtest.MustPath(t.TempDir(), "root")
	file := root.Join(pathxtest.MustSubPath("a/f"))
	mustSucceed(t, file.Join(pathxtest.MustSubPath("..x")).MkdirAll(0o755))
	refuses := func(path pathx.OSPath, options ...pathx.RemoveAllOptions) {
		t.Helper()
		err := path.RemoveAll(options...)
		var escape *pathx.EscapeError
		if err == nil || errors.As(err, &escape) || !strings.Contains(err.Error(), "RemoveRoot") {
			t.Errorf("RemoveAll(%v) of %q: %v; want an error that says how to do it", options, path, err)
		}
	}
	for _, name := range []string{".", "a/.."} {
		refuses(root.Join(pathxtest.MustSubPath(name)))
	}
	refuses(root, pathx.RemoveAllOptions{})
	refuses(pathxtest.MustPath(file.String()))
	refuses(pathxtest.MustPath(root.String(), "missing"))
	if !exists(file) {
		t.Fatal("a refused RemoveAll removed something")
	}

	mustSucceed(t, file.RemoveAll())
	if exists(file) || !exists(root) {
		t.Error("below the root, RemoveAll did not remove just what it was asked to")
	}
	mustSucceed(t, root.RemoveAll(pathx.RemoveAllOptions{RemoveRoot: true}))
	if exists(root) {
		t.Error("RemoveAll left a root it was told to remove")
	}
}

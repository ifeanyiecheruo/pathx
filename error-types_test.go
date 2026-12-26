package pathx_test

import (
	"os"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Errors are those that package os gives, not wrapped in another, for code
// that uses os.IsNotExist and the like, which do not look for one within.
func TestErrorsAreNotWrapped(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		_, open := path.Open()
		_, read := path.ReadFile()
		_, stat := path.Stat()
		_, list := path.DirFS().Open("f")
		for operation, err := range map[string]error{
			"Open": open, "ReadFile": read, "Stat": stat, "DirFS": list,
			"Remove": path.Remove(), "Truncate": path.Truncate(0), "Chdir": path.Chdir(),
			"Mkdir": path.Join(pathxtest.MustSubPath("x")).Mkdir(0o755),
		} {
			if !os.IsNotExist(err) {
				t.Errorf("%s of what is missing: %T %v; want os.IsNotExist", operation, err, err)
			}
		}
	})
}

// WalkDir gives the very error that visit returned, as filepath.WalkDir does.
func TestWalkDirReturnsVisitsError(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		mustSucceed(t, path.MkdirAll(0o755))
		err := path.WalkDir(func(pathx.DirEntry, error) error { return errBroken })
		if err != errBroken {
			t.Errorf("WalkDir = %#v; want what visit returned", err)
		}
	})
}

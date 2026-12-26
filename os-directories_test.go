package pathx_test

import (
	"os"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Each gives the same place as package os does, with what is given joined on, as
// its own root.
func TestSystemDirectories(t *testing.T) {
	executable := func(...pathx.OSSubPath) (pathx.OSPath, error) { return pathx.Executable() }
	temporary := func() (string, error) { return os.TempDir(), nil }
	app, settings := pathxtest.MustSubPath("app"), pathxtest.MustSubPath("a/settings.json")
	for name, pair := range map[string]struct {
		ours func(elem ...pathx.OSSubPath) (pathx.OSPath, error)
		os   func() (string, error)
	}{
		"Executable": {executable, os.Executable}, "Getwd": {pathx.Getwd, os.Getwd},
		"TempDir": {pathx.TempDir, temporary}, "UserCacheDir": {pathx.UserCacheDir, os.UserCacheDir},
		"UserConfigDir": {pathx.UserConfigDir, os.UserConfigDir}, "UserHomeDir": {pathx.UserHomeDir, os.UserHomeDir},
	} {
		text, osErr := pair.os()
		got, err := pair.ours()
		if (err == nil) != (osErr == nil) {
			t.Errorf("%s gives %v; package os %v", name, err, osErr)
			continue
		}
		if err != nil {
			continue // the system does not say, such as with no home directory
		}
		if want, err := pathx.ConvertToOSPath(text); err != nil || got != want || got.Root() != got {
			t.Errorf("%s = %q; want %q, %v", name, got, want, err)
		}
		if name == "Executable" {
			continue // a file, with nothing below it
		}
		if below, err := pair.ours(app, settings); err != nil || below.String() != got.Join(app, settings).String() || below.Root() != below {
			t.Errorf("%s with %q and %q = %q with the root %q, %v; want them joined on, as its own root", name, app, settings, below, below.Root(), err)
		}
	}
}

// A directory the environment gives as a relative path is refused.
func TestSystemDirectoriesRefuseRelative(t *testing.T) {
	for _, variable := range []string{"HOME", "USERPROFILE", "home"} {
		t.Setenv(variable, "relative")
	}
	for _, elem := range [][]pathx.OSSubPath{nil, {pathxtest.MustSubPath("app")}} {
		if got, err := pathx.UserHomeDir(elem...); err == nil || !got.IsZero() {
			t.Errorf("UserHomeDir with %q = %q, %v; want an error", elem, got, err)
		}
	}
}

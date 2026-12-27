package pathx_test

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// setTempDir makes text the directory for temporary files.
func setTempDir(t *testing.T, text string) {
	t.Helper()
	for _, variable := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(variable, text)
	}
}

// Each call makes a new, private directory for temporary files, which is its
// own root.
func TestMkdirTemp(t *testing.T) {
	setTempDir(t, t.TempDir())
	temp, err := pathx.TempDir()
	mustSucceed(t, err)
	first, err := pathx.MkdirTemp("uploads-*.d")
	mustSucceed(t, err)
	second, err := pathx.MkdirTemp("uploads-*.d")
	mustSucceed(t, err)
	if first == second {
		t.Errorf("both are %q", first)
	}
	for _, made := range []pathx.OSPath{first, second} {
		if made.Root() != made {
			t.Errorf("%q has the root %q; want itself", made, made.Root())
		}
		name := made.Name()
		if want := temp.Join(pathxtest.MustSubPath(name)); made.String() != want.String() {
			t.Errorf("made %q; want it in %q", made, temp)
		}
		if !strings.HasPrefix(name, "uploads-") || !strings.HasSuffix(name, ".d") {
			t.Errorf("made %q; want uploads-*.d", name)
		}
		info, err := os.Stat(made.String())
		mustSucceed(t, err)
		if !info.IsDir() || runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
			t.Errorf("%q is %v; want a directory only its owner can use", made, info.Mode())
		}
		if got, err := made.ConvertAndJoin("../" + name + "-other"); err == nil {
			t.Errorf("joined out of it to %q", got)
		}
		mustSucceed(t, made.RemoveAll(pathx.RemoveAllOptions{RemoveRoot: true}))
	}
}

// Nothing is made for a pattern that is not a name, or with nowhere to make it.
func TestMkdirTempFails(t *testing.T) {
	directory := t.TempDir()
	setTempDir(t, directory)
	if got, err := pathx.MkdirTemp("../x-*"); err == nil || !got.IsZero() {
		t.Errorf("with a separator = %q, %v; want an error", got, err)
	}
	if entries, err := os.ReadDir(directory); err != nil || len(entries) != 0 {
		t.Errorf("the directory holds %v, %v; want nothing", entries, err)
	}
	setTempDir(t, pathxtest.MustPath(directory).Join(pathxtest.MustSubPath("missing")).String())
	if got, err := pathx.MkdirTemp("x-*"); !os.IsNotExist(err) || !got.IsZero() {
		t.Errorf("in a missing directory = %q, %v; want that it does not exist", got, err)
	}
}

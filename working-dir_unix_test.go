//go:build !windows

package pathx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// Absolute text does not need a current directory; relative text does. Whether
// there still is one after it is removed is for the system to say: Linux gives
// an error, macOS the path it had. (Windows does not let it be removed.)
func TestConvertFromMissingWorkingDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	mustSucceed(t, os.Mkdir(missing, 0o755))
	t.Chdir(missing)
	mustSucceed(t, os.Remove(missing))
	if got, err := pathx.ConvertFromWorkingDir("/a"); err != nil || got.String() != "/a" {
		t.Errorf("/a = %q, %v", got, err)
	}
	want, wantErr := os.Getwd()
	if wantErr == nil {
		want = filepath.Join(want, "a")
	}
	if got, err := pathx.ConvertFromWorkingDir("a"); (err == nil) != (wantErr == nil) || got.String() != want {
		t.Errorf("a = %q, %v; want %q, %v", got, err, want, wantErr)
	}
}

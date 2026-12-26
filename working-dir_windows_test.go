//go:build windows

package pathx_test

import (
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// On Windows text may also be relative to a drive, which works for the drive of
// the current directory. Another drive has a current directory of its own, which
// is not the one that is asked for.
func TestWindowsConvertFromWorkingDir(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	drive := filepath.VolumeName(directory)
	other := "Q:"
	if drive == other {
		other = "R:"
	}
	for _, testCase := range []struct {
		text string
		want string // "" for an error
	}{
		{`\a`, drive + `\a`},
		{drive + `a`, filepath.Join(directory, "a")},
		{other + `\a`, other + `\a`},
		{other + `a`, ""},
	} {
		got, err := pathx.ConvertFromWorkingDir(testCase.text)
		if (err != nil) != (testCase.want == "") || got.String() != testCase.want {
			t.Errorf("%q = %q, %v; want %q", testCase.text, got, err, testCase.want)
		}
	}
}

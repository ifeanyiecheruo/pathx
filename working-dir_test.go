package pathx_test

import (
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// Relative text is resolved from the current directory, once: the result stays
// where it is when that changes, and is its own root.
func TestConvertFromWorkingDir(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	for _, testCase := range []struct {
		pieces []string
		want   string
	}{
		{[]string{"a/b"}, filepath.Join(directory, "a", "b")},
		{[]string{"a", "../b"}, filepath.Join(directory, "b")},
		{[]string{"."}, directory},
		{[]string{"../a"}, filepath.Join(filepath.Dir(directory), "a")},
		{[]string{atTop("a")}, atTop("a")},
		{[]string{"a", atTop("b"), "c"}, atTop("b", "c")},
	} {
		got, err := pathx.ConvertFromWorkingDir(testCase.pieces...)
		if err != nil || got.String() != testCase.want || got.Root() != got {
			t.Errorf("%q = %q with the root %q, %v; want %q, its own root", testCase.pieces, got, got.Root(), err, testCase.want)
		}
	}
}

// Text that is missing or no path does not become the current directory.
func TestConvertFromWorkingDirRefuses(t *testing.T) {
	for _, pieces := range [][]string{nil, {""}, {"", "a"}, {"a", ""}, {atTop("a"), ""}, {"a\x00"}} {
		if got, err := pathx.ConvertFromWorkingDir(pieces...); err == nil || !got.IsZero() {
			t.Errorf("%q = %q, %v; want an error", pieces, got, err)
		}
	}
}

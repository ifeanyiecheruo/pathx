package pathx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// constructorCase is text, and whether it names a path.
type constructorCase struct {
	pieces []string
	valid  bool
}

// Text that does not say where a path is, is refused when the path is made,
// not when it is used: a relative path would mean another place as the
// current directory changes. What counts is all the pieces together.
func TestOSPathConstructorsRefuse(t *testing.T) {
	checkConstructors(t, []constructorCase{
		{nil, false},
		{[]string{""}, false},
		{[]string{"", ""}, false},
		{[]string{"", atTop("a")}, false},
		{[]string{atTop("a"), ""}, false},

		{[]string{"."}, false},
		{[]string{".."}, false},
		{[]string{"a"}, false},
		{[]string{"a", "b"}, false},
		{[]string{filepath.FromSlash("./a")}, false},
		{[]string{filepath.FromSlash("../a")}, false},
		{[]string{filepath.FromSlash("a/..")}, false},

		{[]string{atTop()}, true},
		{[]string{atTop("a")}, true},
		{[]string{atTop(), "a"}, true},
		{[]string{atTop("a"), "."}, true},
		{[]string{atTop("a"), ".."}, true},
		{[]string{atTop("a"), "..", "b"}, true},
		{[]string{"a", atTop("b")}, true},
	})
}

// atTop is the absolute path of names below the top of the file system, on
// the drive that holds temporary files on Windows.
func atTop(names ...string) string {
	top := filepath.VolumeName(os.TempDir()) + string(filepath.Separator)
	return filepath.Join(append([]string{top}, names...)...)
}

// checkConstructors checks that the Parse and Convert constructors each
// accept what testCases say, and give the zero OSPath with an error.
func checkConstructors(t *testing.T, testCases []constructorCase) {
	t.Helper()
	for _, testCase := range testCases {
		for _, constructor := range []struct {
			name  string
			build func(text ...string) (pathx.OSPath, error)
		}{
			{"ParseOSPath", pathx.ParseOSPath},
			{"ConvertToOSPath", pathx.ConvertToOSPath},
		} {
			got, err := constructor.build(testCase.pieces...)
			if (err == nil) != testCase.valid || got.IsZero() == testCase.valid {
				t.Errorf("%s(%q) = %q, %v; want valid %v", constructor.name, testCase.pieces, got, err, testCase.valid)
			}
		}
	}
}

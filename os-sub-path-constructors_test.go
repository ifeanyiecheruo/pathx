package pathx_test

import (
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// No text names no path, and neither does an empty piece; where an OSSubPath
// starts is ".".
func TestOSSubPathConstructorsRefuseEmpty(t *testing.T) {
	for _, constructor := range []struct {
		name  string
		build func(text ...string) (pathx.OSSubPath, error)
	}{
		{"ParseOSSubPath", pathx.ParseOSSubPath},
		{"ConvertToOSSubPath", pathx.ConvertToOSSubPath},
	} {
		for _, pieces := range [][]string{nil, {""}, {"a", ""}} {
			if got, err := constructor.build(pieces...); err == nil {
				t.Errorf("%s(%q) = %q; want an error", constructor.name, pieces, got)
			}
		}
		if got, err := constructor.build("."); err != nil || got.String() != "." {
			t.Errorf("%s(.) = %q, %v; want .", constructor.name, got, err)
		}
	}
}

// ConvertToOSSubPath reads text written with "/", as a format such as a
// lockfile fixes it, on every system, and gives only what stays below where it
// starts.
func TestConvertToOSSubPathFromSlashes(t *testing.T) {
	for _, testCase := range []struct {
		text  string
		valid bool
	}{
		{"node_modules/@s/b", true},
		{"a/../b", true},
		{"..", false},
		{"../a", false},
		{"a/../..", false},
		{"/a", false},
		{"a\x00", false},
	} {
		got, err := pathx.ConvertToOSSubPath(testCase.text)
		if (err == nil) != testCase.valid {
			t.Errorf("ConvertToOSSubPath(%q) = %q, %v; want valid %v", testCase.text, got, err, testCase.valid)
		}
		if want := filepath.Clean(filepath.FromSlash(testCase.text)); testCase.valid && got.String() != want {
			t.Errorf("ConvertToOSSubPath(%q) = %q; want %q", testCase.text, got, want)
		}
	}
}

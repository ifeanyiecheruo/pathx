package pathx_test

import (
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// What Rel gives leads from one path to the other when joined back on,
// whatever the two roots, upward or not.
func TestRel(t *testing.T) {
	root := pathxtest.MustPath(atTop("project"))
	below := root.Join(pathxtest.MustSubPath("a/b"))
	for _, testCase := range []struct {
		base, path pathx.OSPath
		want       string
	}{
		{root, below, "a/b"},
		{root, root, "."},
		{below, root, "../.."},
		{below, root.Join(pathxtest.MustSubPath("a/c")), "../c"},
		{root, pathxtest.MustPath(atTop("project", "c")), "c"},
		{root, pathxtest.MustPath(atTop("projects")), "../projects"},
	} {
		got, err := testCase.base.Rel(testCase.path)
		if err != nil || got != filepath.FromSlash(testCase.want) {
			t.Errorf("%q relative to %q = %q, %v; want %q", testCase.path, testCase.base, got, err, testCase.want)
		}
		if back, err := pathx.ParseOSPath(testCase.base.String(), got); err != nil || back.String() != testCase.path.String() {
			t.Errorf("%q joined onto %q = %q, %v; want %q", got, testCase.base, back, err, testCase.path)
		}
	}
	for _, pair := range [][2]pathx.OSPath{{root, {}}, {{}, root}, {{}, {}}} {
		if got, err := pair[0].Rel(pair[1]); err == nil {
			t.Errorf("%q relative to %q = %q; want an error", pair[1], pair[0], got)
		}
	}
}

// ToSlash writes the same text on every system, and it reads back as the same
// path.
func TestToSlash(t *testing.T) {
	for _, text := range []string{"node_modules/@s/b", "a", "."} {
		sub := pathxtest.MustSubPath(text)
		if got := sub.ToSlash(); got != text {
			t.Errorf("%q written with / = %q; want %q", sub, got, text)
		}
		if back, err := pathx.ConvertToOSSubPath(sub.ToSlash()); err != nil || back != sub {
			t.Errorf("%q read back = %q, %v; want %q", text, back, err, sub)
		}
	}
}

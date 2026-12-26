package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// What counts is where the joined path ends up: anywhere in the root is fine,
// above the path joined onto included, and the root stays the same.
func TestConvertAndJoinStaysInRoot(t *testing.T) {
	root := pathxtest.MustPath(atTop("project"))
	below := root.Join(pathxtest.MustSubPath("a/b"))
	for _, testCase := range []struct {
		from   pathx.OSPath
		pieces []string
		want   string // below the root
	}{
		{below, []string{"c"}, "a/b/c"},
		{below, []string{"c", "d/e"}, "a/b/c/d/e"},
		{below, []string{"../c"}, "a/c"},
		{below, []string{"..", "..", "c"}, "c"},
		{below, []string{"../.."}, "."},
		{below, []string{"../../../project/c"}, "c"}, // out, and back in
		{below, []string{atTop("project", "c")}, "c"},
		{below, []string{atTop("project")}, "."},
		{below, []string{"..c"}, "a/b/..c"}, // a name that only starts with ".."
		{below, nil, "a/b"},
		{root, []string{"."}, "."},
	} {
		want := root.Join(pathxtest.MustSubPath(testCase.want))
		if got, err := testCase.from.ConvertAndJoin(testCase.pieces...); err != nil || got != want {
			t.Errorf("%q with %q joined on = %#v, %v; want %#v", testCase.from, testCase.pieces, got, err, want)
		}
	}
}

// A result outside the root is refused, as is text that is no path, and
// joining onto the zero OSPath, which has no root to stay in.
func TestConvertAndJoinRefuses(t *testing.T) {
	root := pathxtest.MustPath(atTop("project"))
	below := root.Join(pathxtest.MustSubPath("a/b"))
	for _, testCase := range []struct {
		from   pathx.OSPath
		pieces []string
	}{
		{root, []string{".."}},
		{root, []string{"../c"}},
		{below, []string{"../../../c"}},
		{below, []string{"..", "..", "..", "c"}},
		{below, []string{atTop("c")}},
		{below, []string{atTop("projects")}}, // the root's text starts it, but it is beside the root
		{below, []string{""}},
		{below, []string{"c", ""}},
		{below, []string{"c\x00"}},
		{pathx.OSPath{}, []string{"c"}},
		{pathx.OSPath{}, []string{atTop("c")}},
		{pathx.OSPath{}, nil},
	} {
		if got, err := testCase.from.ConvertAndJoin(testCase.pieces...); err == nil || !got.IsZero() {
			t.Errorf("%q with %q joined on = %q, %v; want an error", testCase.from, testCase.pieces, got, err)
		}
	}
}

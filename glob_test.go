package pathx_test

import (
	"errors"
	"path"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// globTree is a root with files in it, and a directory below it whose name
// would be a pattern if it were read as one.
func globTree(t *testing.T) (root, folder pathx.OSPath) {
	t.Helper()
	top := pathxtest.MustPath(t.TempDir())
	mustWrite(t, top.Join(pathxtest.MustSubPath("outside.json")), "")
	root = pathxtest.MustPath(top.String(), "root [1]")
	folder = root.Join(pathxtest.MustSubPath("my [app]"))
	for _, name := range []string{"my [app]/x.json", "my [app]/y.json", "my [app]/z.txt", "my [app]/deep/er/w.json", "top.json"} {
		file := root.Join(pathxtest.MustSubPath(name))
		above, err := file.ConvertAndJoin("..")
		mustSucceed(t, err)
		mustSucceed(t, above.MkdirAll(0o755))
		mustWrite(t, file, "")
	}
	return root, folder
}

// A pattern matches from the directory, upward too within the root, and each
// match keeps the root. Finding nothing is no error.
func TestGlob(t *testing.T) {
	root, folder := globTree(t)
	for _, testCase := range []struct {
		from    pathx.OSPath
		pattern string
		want    []string // below the root
	}{
		{folder, "*.json", []string{"my [app]/x.json", "my [app]/y.json"}},
		{folder, "[xz].*", []string{"my [app]/x.json", "my [app]/z.txt"}},
		{folder, "x.json", []string{"my [app]/x.json"}},
		{folder, "deep/*/w.json", []string{"my [app]/deep/er/w.json"}},
		{folder, filepath.Join("deep", "*", "w.json"), []string{"my [app]/deep/er/w.json"}},
		{folder, "../*.json", []string{"top.json"}},
		{folder, "../*/x.json", []string{"my [app]/x.json"}},
		{folder, "**/w.json", nil}, // ** is only *
		{folder, "*.md", nil},
		{folder, "missing/*", nil},
		{folder, "", nil},
		{root, "*/x.json", []string{"my [app]/x.json"}},
		{root, ".", []string{"."}},
		{root.Join(pathxtest.MustSubPath("missing")), "*", nil},
		{pathxtest.MustPath(root.String(), "missing"), "*", nil},
		{pathxtest.MustPath(root.String(), "top.json"), "*", nil}, // a file
	} {
		var want []pathx.OSPath
		for _, name := range testCase.want {
			want = append(want, root.Join(pathxtest.MustSubPath(name)))
		}
		if got, err := testCase.from.Glob(testCase.pattern); err != nil || !slices.Equal(got, want) {
			t.Errorf("%q in %q = %q, %v; want %q", testCase.pattern, testCase.from, got, err, want)
		}
	}
}

// Finding nothing because pathx does not look is an error, unlike finding
// nothing there.
func TestGlobRefuses(t *testing.T) {
	root, folder := globTree(t)
	for _, testCase := range []struct {
		from    pathx.OSPath
		pattern string
	}{
		{folder, "../../*.json"},
		{folder, "../.."},
		{root, "../*.json"},
		{root, "*/../../*.json"},
		{root, "/*.json"},
		{root, filepath.ToSlash(root.String()) + "/*.json"},
		{pathx.OSPath{}, "*"},
	} {
		if got, err := testCase.from.Glob(testCase.pattern); err == nil {
			t.Errorf("%q in %q = %q; want an error", testCase.pattern, testCase.from, got)
		}
	}
	for _, pattern := range []string{"[", "[/../*.json"} {
		if got, err := root.Glob(pattern); !errors.Is(err, path.ErrBadPattern) {
			t.Errorf("%q = %q, %v; want path.ErrBadPattern", pattern, got, err)
		}
	}
}

//go:build !windows

package pathx_test

import (
	"slices"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// On Unix a "\" in a pattern makes the next character match itself, and one in
// a directory's own name is only a character.
func TestUnixGlobBackslash(t *testing.T) {
	folder := pathxtest.MustPath(t.TempDir()).Join(pathxtest.MustSubPath(`a\*b`))
	mustSucceed(t, folder.MkdirAll(0o755))
	star := mustWrite(t, folder.Join(pathxtest.MustSubPath("*")), "")
	mustWrite(t, folder.Join(pathxtest.MustSubPath("x")), "")
	if got, err := folder.Glob(`\*`); err != nil || !slices.Equal(got, []pathx.OSPath{star}) {
		t.Errorf("Glob = %q, %v; want only %q", got, err, star)
	}
}

// Glob does not look through a symlink out of the root. (Windows needs a
// privilege to make one.)
func TestGlobRefusesSymlinksOut(t *testing.T) {
	outside, inside := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	mustWrite(t, outside.Join(pathxtest.MustSubPath("secret")), "token")
	link := inside.Join(pathxtest.MustSubPath("link"))
	mustSucceed(t, link.Symlink(outside.String()))
	for _, find := range []func() ([]pathx.OSPath, error){
		func() ([]pathx.OSPath, error) { return inside.Glob("*/*") },
		func() ([]pathx.OSPath, error) { return inside.Glob("link/secret") },
		func() ([]pathx.OSPath, error) { return link.Glob("*") },
	} {
		if got, err := find(); err != nil || got != nil {
			t.Errorf("found %q, %v outside the root", got, err)
		}
	}
}

// Rel gives what Symlink takes: a target that is followed below a root.
func TestRelAsSymlinkTarget(t *testing.T) {
	root := pathxtest.MustPath(t.TempDir())
	file := mustWrite(t, root.Join(pathxtest.MustSubPath("shared")), "hi")
	folder := root.Join(pathxtest.MustSubPath("a"))
	mustSucceed(t, folder.Mkdir(0o755))
	target, err := folder.Rel(file)
	mustSucceed(t, err)
	link := folder.Join(pathxtest.MustSubPath("link"))
	mustSucceed(t, link.Symlink(target))
	checkHolds(t, link, "hi")
}

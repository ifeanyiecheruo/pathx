//go:build !windows

package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Symlinks are followed below the root and in the root's own path. A result in
// the root stays confined to it; one outside is its own root. (Windows needs a
// privilege to make one.)
func TestEvalSymlinksFollows(t *testing.T) {
	top, err := pathxtest.MustPath(t.TempDir()).EvalSymlinks() // which may be reached through one
	mustSucceed(t, err)
	at := func(text string) pathx.OSPath { return pathxtest.MustPath(top.String(), text) }
	mustSucceed(t, at("real/a").MkdirAll(0o755))
	mustWrite(t, at("real/a/f"), "hi")
	mustWrite(t, at("outside"), "token")
	mustSucceed(t, at("linked").Symlink("real"))
	mustSucceed(t, at("real/relative").Symlink("a/f"))
	mustSucceed(t, at("real/absolute").Symlink(at("real/a").String()))
	mustSucceed(t, at("real/out").Symlink("../outside"))
	mustSucceed(t, at("real/up").Symlink(".."))
	mustSucceed(t, at("real/loop").Symlink("loop"))

	real := at("real")
	file := real.Join(pathxtest.MustSubPath("a/f"))
	for _, testCase := range []struct{ path, want pathx.OSPath }{
		{at("linked"), real},
		{at("linked").Join(pathxtest.MustSubPath("a/f")), file},
		{at("linked").Join(pathxtest.MustSubPath("relative")), file},
		{real.Join(pathxtest.MustSubPath("relative")), file},
		{real.Join(pathxtest.MustSubPath("absolute/f")), file}, // which os.Root would not follow
		{at("real/relative"), at("real/a/f")},                  // its own root
		{at("real/out"), at("outside")},                        // its own root
		{real.Join(pathxtest.MustSubPath("out")), at("outside")},
		{real.Join(pathxtest.MustSubPath("up/linked/a/f")), file}, // out, and back in
	} {
		got, err := testCase.path.EvalSymlinks()
		if err != nil || got != testCase.want {
			t.Errorf("%q is really %#v, %v; want %#v", testCase.path, got, err, testCase.want)
			continue
		}
		if again, err := got.EvalSymlinks(); err != nil || again != got {
			t.Errorf("%q is really %q, %v; want itself", got, again, err)
		}
	}
	for _, name := range []string{"loop", "missing"} {
		if got, err := real.Join(pathxtest.MustSubPath(name)).EvalSymlinks(); err == nil || !got.IsZero() {
			t.Errorf("%q is really %q, %v; want an error", name, got, err)
		}
	}
	// Only the result leads out: the path it came from is confined as before.
	out := real.Join(pathxtest.MustSubPath("out"))
	if data, err := out.ReadFile(); err == nil {
		t.Errorf("read %q through a symlink out of the root", data)
	}
	outside, err := out.EvalSymlinks()
	mustSucceed(t, err)
	checkHolds(t, outside, "token")
}

package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Every way to say where an OSSubPath starts gives the zero OSSubPath, so that
// OSSubPaths compare, and work as map keys, by what they say.
func TestOSSubPathStartIsZero(t *testing.T) {
	zero := pathx.OSSubPath{}
	for name, got := range map[string]pathx.OSSubPath{
		"ParseOSSubPath(.)":        pathx.MustParseOSSubPath("."),
		"ConvertToOSSubPath(a/..)": pathxtest.MustSubPath("a/.."),
		"ConvertToOSSubPath(., .)": pathxtest.MustSubPath(".", "."),
		"zero.Join()":              zero.Join(),
		"zero.Join(zero)":          zero.Join(zero),
		"parsed .Join(parsed .)":   pathx.MustParseOSSubPath(".").Join(pathx.MustParseOSSubPath(".")),
	} {
		if got != zero || got.String() != "." {
			t.Errorf("%s = %#v; want the zero OSSubPath", name, got)
		}
	}
	if got, want := zero.Join(pathxtest.MustSubPath("a")), pathxtest.MustSubPath("a"); got != want {
		t.Errorf("zero.Join(a) = %#v; want %#v", got, want)
	}
}

// A path that is its own root is the same OSPath however it was reached.
func TestOSPathAtRootIsEqual(t *testing.T) {
	root := pathxtest.MustPath(atTop("project"))
	for name, got := range map[string]pathx.OSPath{
		"Root":       root.Root(),
		"Join()":     root.Join(),
		"Join(zero)": root.Join(pathx.OSSubPath{}),
		"Join(.)":    root.Join(pathxtest.MustSubPath(".")),
	} {
		if got != root {
			t.Errorf("%s = %#v; want %#v", name, got, root)
		}
	}
}

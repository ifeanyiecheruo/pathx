package pathxtest_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

func TestMust(t *testing.T) {
	root := pathxtest.MustPath(t.TempDir())
	if got, want := pathxtest.MustJoin(root, "a", "../b"), root.Join(pathxtest.MustSubPath("b")); got != want {
		t.Errorf("MustJoin = %q; want %q", got, want)
	}
	for name, build := range map[string]func(){
		"MustPath":    func() { pathxtest.MustPath("relative") },
		"MustJoin":    func() { pathxtest.MustJoin(root, "../x") },
		"MustSubPath": func() { pathxtest.MustSubPath("../x") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			build()
		})
	}
}

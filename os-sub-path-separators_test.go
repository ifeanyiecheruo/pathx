package pathx_test

import (
	"path/filepath"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// An OSSubPath reads separators exactly as an OSPath does: the Parse
// constructors refuse the same ones, the Convert ones convert the same ones,
// and both types hold the system's own.
func TestSeparatorsAreReadAlike(t *testing.T) {
	for _, constructor := range []struct {
		name  string
		path  func(text ...string) (pathx.OSPath, error)
		sub   func(text ...string) (pathx.OSSubPath, error)
		fixes bool
	}{
		{"Parse", pathx.ParseOSPath, pathx.ParseOSSubPath, false},
		{"Convert", pathx.ConvertToOSPath, pathx.ConvertToOSSubPath, true},
	} {
		for _, text := range []string{"a", "a/b", `a\b`, "a/", `a\`, "a//b", `a\\b`, `a/b\c`, "a/./b", "a/../b"} {
			path, pathErr := constructor.path(atTop(), text)
			sub, subErr := constructor.sub(text)
			if (pathErr == nil) != (subErr == nil) {
				t.Errorf("%s of %q: an OSPath gives %v, an OSSubPath %v; want the same", constructor.name, text, pathErr, subErr)
				continue
			}
			if constructor.fixes && subErr != nil {
				t.Errorf("%s of %q: %v", constructor.name, text, subErr)
			}
			if subErr == nil && path.String() != atTop(sub.String()) {
				t.Errorf("%s of %q: an OSPath holds %q, an OSSubPath %q", constructor.name, text, path, sub)
			}
		}
		if got, err := constructor.sub(filepath.Join("a", "b")); err != nil || got.String() != filepath.Join("a", "b") {
			t.Errorf("%s of the system's own form = %q, %v", constructor.name, got, err)
		}
	}
}

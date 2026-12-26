package pathx

import (
	"path/filepath"
	"testing"
)

// joinSubPath is filepath.Join, for the paths it is given (a clean base and
// clean subpaths), in at most one allocation.
func TestJoinOSSubPathIsFilepathJoin(t *testing.T) {
	separator := string(filepath.Separator)
	bases := []string{"", ".", separator, "a", "a" + separator + "b", separator + "a", "C:", "C:" + separator, "C:" + separator + "a"}
	elements := []OSSubPath{here, {path: "x"}, {path: filepath.Join("x", "y")}, {}}
	for _, base := range bases {
		if base != "" && filepath.Clean(base) != base {
			continue // not clean on this system ("C:/" on Unix): never a base
		}
		for _, first := range elements {
			for _, second := range elements {
				for _, list := range [][]OSSubPath{nil, {first}, {first, second}} {
					texts := []string{base}
					for _, element := range list {
						texts = append(texts, element.String())
					}
					if got, want := joinSubPath(base, list), filepath.Join(texts...); got != want {
						t.Errorf("joinSubPath(%q, %q) = %q; filepath.Join gives %q", base, texts[1:], got, want)
					}
				}
			}
		}
	}
	base := filepath.Join("projects", "app")
	one, two := OSSubPath{path: "lib"}, OSSubPath{path: "index.js"}
	if allocations := testing.AllocsPerRun(100, func() { _ = joinSubPath(base, []OSSubPath{one, two}) }); allocations > 1 {
		t.Errorf("joinSubPath of two allocated %v times; want one", allocations)
	}
	if allocations := testing.AllocsPerRun(100, func() { _ = joinSubPath(base, []OSSubPath{here}) }); allocations != 0 {
		t.Errorf("joinSubPath of . allocated %v times; want none", allocations)
	}
}

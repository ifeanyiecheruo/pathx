package pathx_test

import (
	"encoding"
	"encoding/json"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// Paths are text in JSON, subpaths in the same form on every system.
func TestMarshalText(t *testing.T) {
	path := pathxtest.MustPath(atTop("a", "b"))
	sub := pathxtest.MustSubPath("a/b")
	data, err := json.Marshal([]any{path, pathx.OSPath{}, sub, pathx.OSSubPath{}, map[pathx.OSSubPath]int{sub: 1}})
	mustSucceed(t, err)
	quoted, err := json.Marshal(path.String())
	mustSucceed(t, err)
	if want := `[` + string(quoted) + `,"","a/b",".",{"a/b":1}]`; string(data) != want {
		t.Errorf("JSON is %s; want %s", data, want)
	}
}

// A subpath is checked as it is decoded, and one that is refused changes
// nothing.
func TestUnmarshalText(t *testing.T) {
	var sub pathx.OSSubPath
	mustSucceed(t, json.Unmarshal([]byte(`"a/b"`), &sub))
	if want := pathxtest.MustSubPath("a", "b"); sub != want {
		t.Errorf("decoded %q; want %q", sub, want)
	}
	for _, text := range []string{`"../x"`, `"/x"`, `""`, `"a\u0000"`} {
		if err := json.Unmarshal([]byte(text), &sub); err == nil || sub != pathxtest.MustSubPath("a/b") {
			t.Errorf("decoding %s: %v, and the subpath is %q; want an error, and it unchanged", text, err, sub)
		}
	}
}

// Whoever writes the text would choose the root, so an OSPath is not decoded.
func TestOSPathIsNotDecoded(t *testing.T) {
	if _, decodes := any(new(pathx.OSPath)).(encoding.TextUnmarshaler); decodes {
		t.Error("an OSPath can be decoded from text")
	}
}

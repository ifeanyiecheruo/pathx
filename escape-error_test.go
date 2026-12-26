package pathx_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// checkEscape checks that err is an EscapeError about path and root.
func checkEscape(t *testing.T, operation string, err error, path, root string) {
	t.Helper()
	var escape *pathx.EscapeError
	if !errors.As(err, &escape) {
		t.Errorf("%s: %v; want an EscapeError", operation, err)
		return
	}
	if escape.Path != path || escape.Root != root {
		t.Errorf("%s: an EscapeError for %q in %q; want %q in %q", operation, escape.Path, escape.Root, path, root)
	}
	if !strings.Contains(err.Error(), "leads out of") {
		t.Errorf("%s: %q does not say what happened", operation, err)
	}
}

// Text that leads out gives an EscapeError, wherever it is given.
func TestEscapeErrorForText(t *testing.T) {
	root := pathxtest.MustPath(atTop("a", "root"))
	outside := pathxtest.MustPath(atTop("a", "x")).String()
	_, err := root.ConvertAndJoin("../x")
	checkEscape(t, "ConvertAndJoin", err, outside, root.String())
	_, err = root.ConvertAndJoin(outside)
	checkEscape(t, "ConvertAndJoin", err, outside, root.String())
	_, err = root.Glob("../*")
	checkEscape(t, "Glob", err, "../*", root.String())
	_, err = root.Glob("/*")
	checkEscape(t, "Glob", err, "/*", root.String())
	for _, text := range []string{"..", atTop("x")} {
		_, err = pathx.ParseOSSubPath("a", text)
		checkEscape(t, "ParseOSSubPath", err, text, "")
	}
}

// What fails for another reason is no escape.
func TestNoEscapeError(t *testing.T) {
	root := pathxtest.MustPath(t.TempDir())
	_, empty := pathx.ConvertToOSSubPath("")
	_, invalid := pathx.ConvertToOSSubPath("a\x00")
	_, joined := root.ConvertAndJoin("")
	_, pattern := root.Glob("[")
	_, missing := root.Join(pathxtest.MustSubPath("missing")).Open()
	if !errors.Is(missing, fs.ErrNotExist) {
		t.Errorf("open what is missing: %v", missing)
	}
	for operation, err := range map[string]error{"empty": empty, "invalid": invalid, "joined": joined, "pattern": pattern, "missing": missing} {
		var escape *pathx.EscapeError
		if err == nil || errors.As(err, &escape) {
			t.Errorf("%s: %v; want an error that is no EscapeError", operation, err)
		}
	}
}

//go:build !windows

package pathx

import "testing"

// On Unix a path refuses only NUL, and converting changes nothing.
func TestUnixRules(t *testing.T) {
	if err := checkOS("path", `a/b\c`); err != nil {
		t.Errorf(`a name holding "\" was refused: %v`, err)
	}
	if err := checkOS("path", "a\x00b"); err == nil {
		t.Error("NUL was accepted")
	}
	if got := convertOS(`a\b`); got != `a\b` {
		t.Errorf(`Convert changed a Unix name: %q`, got)
	}
}

// On Unix an absolute piece replaces what came before it, even a relative one.
func TestUnixJoin(t *testing.T) {
	if got := mustDirectory(t, "a/b", "c", "/x", "y"); got.String() != "/x/y" {
		t.Errorf("a/b, c, /x, y joined = %q", got)
	}
	if got := mustDirectory(t, "/a/../b"); got.String() != "/b" {
		t.Errorf("ParseOSPath left %q uncleaned", got)
	}
}

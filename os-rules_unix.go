//go:build !windows

package pathx

import (
	"fmt"
	"strings"
)

// An OSPath's rules on Unix: only NUL cannot be in a path, and "/" is the only
// separator; "\" is an ordinary character in a name, so nothing is ever
// the wrong separator.

// convertOS is text unchanged: Unix has no wrong separator.
func convertOS(text string) string { return text }

// checkOS fails if text holds a NUL.
func checkOS(kind, text string) error {
	if i := strings.IndexByte(text, 0); i >= 0 {
		return fmt.Errorf("pathx: %s %q holds a NUL at %d, which it cannot", kind, text, i)
	}
	return nil
}

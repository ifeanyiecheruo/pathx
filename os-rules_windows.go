//go:build windows

package pathx

import (
	"fmt"
	"path/filepath"
	"strings"
)

// An OSPath's rules on Windows, as Go's own filepath reads them:
// a path starts with a volume when absolute (filepath.VolumeName: a drive
// "C:", a share "\\server\share", a device "\\?\C:" or "\\.\name"), "\"
// separates and "/" is the wrong separator, and each name must be one
// Windows can hold: filepath.Localize refuses a reserved name (CON, NUL,
// COM1, ...), ":" and NUL; it does not refuse the other characters Windows
// does not allow in a name (<>"|?* and control characters), which Go has no
// check for, so those are checked here. So are a "." or a space at the end of a
// name: Windows drops them, so "x.png." would be another way to write "x.png",
// and "..." the directory it is in, past any check of the name.

// convertOS is text with each "/" replaced by "\".
func convertOS(text string) string { return filepath.FromSlash(text) }

// checkOS fails if text is written with "/", or holds a name Windows cannot.
func checkOS(kind, text string) error {
	if i := strings.IndexByte(text, '/'); i >= 0 {
		return fmt.Errorf(`pathx: %s %q is written with "/", not "\"`, kind, text)
	}
	for _, name := range strings.Split(text[len(filepath.VolumeName(text)):], `\`) {
		if name == "" || name == "." || name == ".." {
			continue
		}
		if last := name[len(name)-1]; last == '.' || last == ' ' {
			return fmt.Errorf("pathx: %s %q: %q ends with %q, which Windows drops", kind, text, name, last)
		}
		if _, err := filepath.Localize(name); err != nil {
			return fmt.Errorf("pathx: %s %q: %q is not a name Windows can hold: %w", kind, text, name, err)
		}
		for i := range len(name) {
			if name[i] < 0x20 || strings.IndexByte(`<>"|?*`, name[i]) >= 0 {
				return fmt.Errorf("pathx: %s %q: %q holds %q, which Windows does not allow in a name", kind, text, name, name[i])
			}
		}
	}
	return nil
}

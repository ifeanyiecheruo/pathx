//go:build windows

package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// A drive-relative path means a different place as the drive's current
// directory changes, so it is refused; an absolute one on a drive, and one
// whose pieces join to one, are not.
func TestWindowsOSPathConstructorsRefuseDriveRelative(t *testing.T) {
	checkConstructors(t, []constructorCase{
		{[]string{`C:`}, false},
		{[]string{`C:.`}, false},
		{[]string{`C:foo`}, false},
		{[]string{`C:foo\bar`}, false},
		{[]string{`C:`, `foo`}, false},
		{[]string{`C:\`}, true},
		{[]string{`C:\foo`}, true},
		{[]string{`C:\foo`, `C:bar`}, true},
		{[]string{`\\server\share\foo`}, true},
	})
}

// A path that starts with a separator but no volume means a different place
// as the current drive changes, so it is refused, unless a piece before it
// gives the volume.
func TestWindowsOSPathConstructorsRefuseRooted(t *testing.T) {
	checkConstructors(t, []constructorCase{
		{[]string{`\`}, false},
		{[]string{`\foo`}, false},
		{[]string{`a`, `\foo`}, false},
		{[]string{`C:\a`, `\foo`}, true},
		{[]string{`C:`, `\foo`}, true},
	})
	if got, err := pathx.ConvertToOSPath("/etc/app"); err == nil {
		t.Errorf("/etc/app converted to %q; want an error", got)
	}
}

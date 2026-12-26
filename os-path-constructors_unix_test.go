//go:build !windows

package pathx_test

import "testing"

// On Unix a path that starts with "/" is absolute, so it says where it is.
func TestUnixOSPathConstructorsAcceptRooted(t *testing.T) {
	checkConstructors(t, []constructorCase{
		{[]string{"/"}, true},
		{[]string{"/foo"}, true},
		{[]string{"a", "/foo"}, true},
	})
}

//go:build windows

package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// On Windows text with a volume, or rooted on one, is in the root only if it
// says so, in either case of letters; a reserved name is never.
func TestWindowsConvertAndJoin(t *testing.T) {
	root := pathxtest.MustPath(`C:\project`)
	for _, testCase := range []struct {
		text string
		want string // "" for an error
	}{
		{`\project\c`, `C:\project\c`},
		{`c:\PROJECT\c`, `C:\project\c`},
		{`C:c`, `C:\project\c`},
		{`\c`, ""},
		{`D:\project\c`, ""},
		{`D:c`, ""},
		{`\\server\share\c`, ""},
		{`CON`, ""},
	} {
		got, err := root.ConvertAndJoin(testCase.text)
		if (err != nil) != (testCase.want == "") || got.String() != testCase.want || err == nil && got.Root() != root {
			t.Errorf("%q joined on = %q, %v; want %q", testCase.text, got, err, testCase.want)
		}
	}
}

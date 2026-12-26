//go:build windows

package pathx

import "testing"

// On Windows a path follows filepath's reading of volumes and reserved names,
// and refuses the characters Windows does not allow; text written with "/"
// becomes an OSSubPath only if it is still one when read as a Windows path.
func TestWindowsRules(t *testing.T) {
	for _, testCase := range []struct {
		text  string
		valid bool
	}{
		{`C:\a\b`, true},
		{`\\server\share\x`, true},
		{`\\?\C:\x`, true},
		{`a\b`, true},
		{`C:\a/b`, false},   // "/" is the wrong separator
		{`a\CON`, false},    // a reserved name
		{`a\b?`, false},     // a character Windows does not allow
		{`a\b:c`, false},    // ":" outside a volume
		{"a\\b\x01", false}, // a control character
		{`a\b.txt.`, false}, // Windows drops "." and " " at the end of a name
		{`a\b.txt `, false},
		{`a\...`, false}, // so this is a
		{`a \b`, false},
		{`.\a\..\.b c`, true},
	} {
		if err := checkOS("path", testCase.text); (err == nil) != testCase.valid {
			t.Errorf("Check(%q) = %v, want valid %v", testCase.text, err, testCase.valid)
		}
	}
	if got := convertOS("a/b"); got != `a\b` {
		t.Errorf("Convert = %q", got)
	}
	for _, testCase := range []struct{ text, want string }{
		{"a/b", `a\b`},
		{"/usr/lib", ""}, // rooted
		{"C:/x", ""},     // would read as a drive
		{"a/b?", ""},     // a character Windows does not allow
	} {
		got, err := ConvertToOSSubPath(testCase.text)
		if (testCase.want == "") != (err != nil) || err == nil && got.String() != testCase.want {
			t.Errorf("ConvertToOSSubPath(%q) = %q, %v; want %q", testCase.text, got, err, testCase.want)
		}
	}
}

// On Windows a piece with a volume replaces what came before it, unless it is
// drive-relative: that joins on if on the same drive, and is refused if on
// another, unless a later piece says where it is. A rooted one keeps the
// volume, and is refused if there is none.
func TestWindowsJoin(t *testing.T) {
	for _, testCase := range []struct {
		pieces []string
		want   string // "" for an error
	}{
		{[]string{`C:\a`, `b`}, `C:\a\b`},
		{[]string{`C:\a`, `\x`}, `C:\x`},
		{[]string{`C:\a`, `D:\x`}, `D:\x`},
		{[]string{`C:\a`, `D:`}, ""},
		{[]string{`C:\a`, `D:x`}, ""},
		{[]string{`C:\a`, `D:x`, `y`}, ""},
		{[]string{`C:\a`, `D:x`, `C:\y`}, `C:\y`},
		{[]string{`C:\a`, `C:x`}, `C:\a\x`},
		{[]string{`C:\a`, `c:x`}, `C:\a\x`}, // drive letters compare without case
		{[]string{`C:\a`, `\\server\share\x`}, `\\server\share\x`},
		{[]string{`\\server\share\a`, `\x`}, `\\server\share\x`},
		{[]string{`a`, `\x`}, ""},
	} {
		if got, err := ParseOSPath(testCase.pieces...); (testCase.want == "") != (err != nil) || got.String() != testCase.want {
			t.Errorf("%q joined = %q, %v; want %q", testCase.pieces, got, err, testCase.want)
		}
	}
}

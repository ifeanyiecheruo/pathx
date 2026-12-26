//go:build windows

package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// On Windows no relative path leads to another drive or share, so Rel gives the
// whole path, which still leads there when joined back on; and the case of
// letters does not matter.
func TestWindowsRel(t *testing.T) {
	base := pathxtest.MustPath(`C:\project`)
	for _, text := range []string{`D:\project\a`, `D:\`, `\\server\share\a`} {
		path := pathxtest.MustPath(text)
		got, err := base.Rel(path)
		if err != nil || got != text {
			t.Errorf("%q relative to %q = %q, %v; want it whole", path, base, got, err)
		}
		if back, err := pathx.ParseOSPath(base.String(), got); err != nil || back != path {
			t.Errorf("%q joined onto %q = %q, %v; want %q", got, base, back, err, path)
		}
		if joined, err := base.ConvertAndJoin(got); err == nil {
			t.Errorf("%q joined in the root of %q = %q; want an error", got, base, joined)
		}
	}
	if got, err := base.Rel(pathxtest.MustPath(`c:\PROJECT\a`)); err != nil || got != "a" {
		t.Errorf("Rel = %q, %v; want a", got, err)
	}
}

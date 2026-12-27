//go:build !windows

package pathx_test

import (
	"testing"

	"github.com/ifeanyiecheruo/pathx"
)

// A relative directory for temporary files is refused. (Windows makes it
// absolute itself.)
func TestMkdirTempRefusesRelative(t *testing.T) {
	setTempDir(t, "relative")
	if got, err := pathx.MkdirTemp("x-*"); err == nil || !got.IsZero() {
		t.Errorf("MkdirTemp = %q, %v; want an error", got, err)
	}
}

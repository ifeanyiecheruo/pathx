//go:build !windows

package pathx

import (
	"os"
	"path/filepath"
	"testing"
)

// A symlink inside the root that points outside it is refused: reading
// through it fails and it does not exist, though the
// link's own text still leads to the file it points to. (Windows needs a privilege to make one.)
func TestOSPathRefusesSymlinksOut(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("token"), 0o600); err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(directory, ".npmrc")); err != nil {
		t.Fatal(err)
	}
	link := mustDirectory(t, directory).Join(MustParseOSSubPath(".npmrc"))
	if data, err := link.ReadFile(); err == nil {
		t.Errorf("read %q through a symlink out of the root", data)
	}
	if exists(link) {
		t.Error("a symlink out of the root exists")
	}
	if data, err := os.ReadFile(link.String()); err != nil || string(data) != "token" {
		t.Errorf("os.ReadFile read %q, %v; want the file", data, err)
	}
}

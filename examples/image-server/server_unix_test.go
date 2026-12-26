//go:build !windows

package main

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// A symlink in the uploads that leads out of them is no way out, though the
// text of the names is harmless. (Windows needs a privilege to make one.)
func TestSymlinksOutAreRefused(t *testing.T) {
	site := newSite(t)
	uploads := site.uploads.String()
	for link, target := range map[string]string{"pets": filepath.Join(site.top, "uploads-private"), "cat.png": filepath.Join(site.top, "secret.png")} {
		if err := os.Symlink(target, filepath.Join(uploads, link)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"pets/secret.png", "cat.png"} {
		if data, err := os.ReadFile(filepath.Join(uploads, name)); err != nil || string(data) != "secret" {
			t.Errorf("package os reads %q, %v at %q; the comments say it follows the symlink", data, err, name)
		}
		if resp := site.do(http.MethodGet, name, nil); resp.Code != http.StatusNotFound {
			t.Errorf("download %q: %d %s", name, resp.Code, resp.Body)
		}
	}
	for _, name := range []string{"pets/secret.png", "pets/new.png", "pets/new/new.png"} {
		if resp := site.do(http.MethodPut, name, pngImage(t, 1)); resp.Code != http.StatusInternalServerError {
			t.Errorf("upload %q: %d %s", name, resp.Code, resp.Body)
		}
	}
	// A symlink in place of an image is replaced, not written through.
	want := pngImage(t, 1)
	if resp := site.do(http.MethodPut, "cat.png", want); resp.Code != http.StatusCreated {
		t.Errorf("upload over a symlink: %d %s", resp.Code, resp.Body)
	}
	if resp := site.do(http.MethodGet, "cat.png", nil); !bytes.Equal(resp.Body.Bytes(), want) {
		t.Errorf("after the upload: %d %s", resp.Code, resp.Body)
	}
	site.checkSecrets(t)
	site.checkNoLeftovers(t)
	if entries, err := os.ReadDir(filepath.Join(site.top, "uploads-private")); err != nil || len(entries) != 1 {
		t.Errorf("outside the uploads there is now %v, %v", entries, err)
	}
}

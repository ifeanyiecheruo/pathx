package main

import (
	"bytes"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Without the right credentials nothing is served or stored, and the answer
// does not tell which images there are.
func TestCredentialsAreNeeded(t *testing.T) {
	site := newSite(t)
	if resp := site.do(http.MethodPut, "cat.png", pngImage(t, 1)); resp.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", resp.Code, resp.Body)
	}
	right := site.accepted
	for name, given := range map[string]*credentials{
		"none":           nil,
		"empty":          {},
		"wrong username": {"someone", right.password},
		"wrong password": {right.username, "guess"},
		"no password":    {right.username, ""},
		"part of it":     {right.username, right.password[:5]},
		"swapped":        {right.password, right.username},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete} {
			for _, path := range []string{"/", "/images/cat.png", "/images/missing.png", "/images/new.png", "/images/..%2Fsecret.png", "/images/../x"} {
				req := httptest.NewRequest(method, path, bytes.NewReader(pngImage(t, 2)))
				if given != nil {
					req.SetBasicAuth(given.username, given.password)
				}
				resp := httptest.NewRecorder()
				site.handler.ServeHTTP(resp, req)
				if resp.Code != http.StatusUnauthorized || resp.Header().Get("WWW-Authenticate") == "" {
					t.Errorf("%s %s with credentials %q: %d; want 401 and a request for credentials", method, path, name, resp.Code)
				}
			}
		}
	}
	if resp := site.do(http.MethodGet, "cat.png", nil); !bytes.Equal(resp.Body.Bytes(), pngImage(t, 1)) {
		t.Errorf("the image was replaced: %d", resp.Code)
	}
	if resp := site.do(http.MethodGet, "new.png", nil); resp.Code != http.StatusNotFound {
		t.Errorf("an image was stored: %d", resp.Code)
	}
}

// The server does not start open: it needs both, before it touches the disk.
func TestCredentialsAreRequired(t *testing.T) {
	for _, arguments := range [][]string{
		nil,
		{"-username", "someone"},
		{"-password", "secret"},
		{"-username", "", "-password", "secret"},
		{"-username", "someone", "-password", ""},
		{"-username", "some:one", "-password", "secret"},
	} {
		uploads := filepath.Join(t.TempDir(), "uploads")
		// Should it get as far as listening, this address makes it fail there.
		arguments = append([]string{"-address", "localhost:-1", "-directory", uploads}, arguments...)
		err := run(arguments, slog.New(slog.DiscardHandler))
		if err == nil || !strings.Contains(err.Error(), "-username") {
			t.Errorf("%q: %v; want an error about the credentials", arguments, err)
		}
		if _, err := os.Lstat(uploads); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q made the uploads: %v", arguments, err)
		}
	}
}

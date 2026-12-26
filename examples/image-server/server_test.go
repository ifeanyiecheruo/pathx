package main

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// traversals are names that lead from the uploads to secret.png beside it, or
// to the one in a directory whose name starts as theirs does.
func traversals() []string {
	names := []string{
		"../secret.png",
		"pets/../../secret.png",
		"../uploads-private/secret.png",
	}
	if runtime.GOOS == "windows" {
		names = append(names, `..\secret.png`, `pets\..\..\secret.png`)
	}
	return names
}

// site is a server with an empty directory of uploads, and secrets beside it.
type site struct {
	handler  http.Handler
	accepted credentials
	top      string
	uploads  pathx.OSPath
}

func newSite(t *testing.T) site {
	t.Helper()
	top := t.TempDir()
	uploads := pathxtest.MustPath(top, "uploads")
	for _, directory := range []string{uploads.String(), filepath.Join(top, "uploads-private")} {
		if err := os.Mkdir(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"secret.png", "uploads-private/secret.png"} {
		if err := os.WriteFile(filepath.Join(top, name), []byte("secret"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	accepted := credentials{username: "uploader", password: "correct horse"}
	handler := newImageServer(uploads, 1<<10, accepted, slog.New(slog.DiscardHandler))
	return site{handler: handler, accepted: accepted, top: top, uploads: uploads}
}

// do sends a request for the image name, escaped so that the router leaves it
// alone, as an attacker would who has the credentials.
func (site site) do(method, name string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/images/"+url.PathEscape(name), bytes.NewReader(body))
	req.SetBasicAuth(site.accepted.username, site.accepted.password)
	resp := httptest.NewRecorder()
	site.handler.ServeHTTP(resp, req)
	return resp
}

// checkSecrets checks that nothing outside the uploads changed or was added.
func (site site) checkSecrets(t *testing.T) {
	t.Helper()
	for _, name := range []string{"secret.png", "uploads-private/secret.png"} {
		if data, err := os.ReadFile(filepath.Join(site.top, name)); err != nil || string(data) != "secret" {
			t.Errorf("%s now holds %q, %v", name, data, err)
		}
	}
	if entries, err := os.ReadDir(site.top); err != nil || len(entries) != 3 {
		t.Errorf("beside the uploads there is now %v, %v", entries, err)
	}
}

// checkNoLeftovers checks that no temporary file is left in the uploads.
func (site site) checkNoLeftovers(t *testing.T) {
	t.Helper()
	if left, err := site.uploads.Glob("*.tmp"); err != nil || left != nil {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

func pngImage(t *testing.T, width int) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewGray(image.Rect(0, 0, width, 1))); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func TestUploadAndDownload(t *testing.T) {
	site := newSite(t)
	for _, name := range []string{"cat.png", "pets/dogs/rex.PNG", "a/../b.png", "..cat.png", "my cat.png"} {
		for width := 1; width <= 2; width++ { // the second replaces the first
			want := pngImage(t, width)
			if resp := site.do(http.MethodPut, name, want); resp.Code != http.StatusCreated {
				t.Fatalf("upload %q: %d %s", name, resp.Code, resp.Body)
			}
			resp := site.do(http.MethodGet, name, nil)
			if resp.Code != http.StatusOK || !bytes.Equal(resp.Body.Bytes(), want) || resp.Header().Get("Content-Type") != "image/png" {
				t.Errorf("download %q: %d, %d bytes of %q", name, resp.Code, resp.Body.Len(), resp.Header().Get("Content-Type"))
			}
		}
	}
	site.checkSecrets(t)
	site.checkNoLeftovers(t)
}

func TestTraversalIsRefused(t *testing.T) {
	site := newSite(t)
	names := append(traversals(), filepath.Join(site.top, "secret.png"), "/secret.png", "", "pets/..", "a\x00.png")
	for _, name := range names {
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			resp := site.do(method, name, pngImage(t, 1))
			if resp.Code != http.StatusBadRequest || strings.Contains(resp.Body.String(), site.top) {
				t.Errorf("%s %q: %d %s; want it refused, without saying where the uploads are", method, name, resp.Code, resp.Body)
			}
		}
	}
	site.checkSecrets(t)
	site.checkNoLeftovers(t)
}

// The bugs that the comments describe are real: the code they show lets the
// same names through.
func TestClassicBugsAreReal(t *testing.T) {
	site := newSite(t)
	for _, name := range traversals() {
		if data, err := os.ReadFile(filepath.Join(site.uploads.String(), name)); err != nil || string(data) != "secret" {
			t.Errorf("filepath.Join with %q reads %q, %v; the comment says it leaves the uploads", name, data, err)
		}
	}
	if joined := filepath.Join(site.uploads.String(), "../uploads-private/secret.png"); !strings.HasPrefix(joined, site.uploads.String()) {
		t.Errorf("%q does not start with %q; the comment says it does", joined, site.uploads)
	}
}

func TestUploadRefusesWhatIsNoImage(t *testing.T) {
	site := newSite(t)
	for _, testCase := range []struct {
		name string
		body []byte
		want int
	}{
		{"page.html", []byte("<script>"), http.StatusBadRequest},
		{"page.png", []byte("<script>"), http.StatusUnsupportedMediaType},
		{"cat.gif", pngImage(t, 1), http.StatusUnsupportedMediaType},
		{"large.png", append(pngImage(t, 1), make([]byte, 1<<10)...), http.StatusRequestEntityTooLarge},
	} {
		if resp := site.do(http.MethodPut, testCase.name, testCase.body); resp.Code != testCase.want {
			t.Errorf("upload %q: %d %s; want %d", testCase.name, resp.Code, resp.Body, testCase.want)
		}
	}
	if entries, err := fs.ReadDir(site.uploads.DirFS(), "."); err != nil || len(entries) != 0 {
		t.Errorf("refused uploads left %v, %v", entries, err)
	}
}

func TestDownloadOfWhatIsMissing(t *testing.T) {
	site := newSite(t)
	if err := os.Mkdir(filepath.Join(site.uploads.String(), "folder.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"missing.png", "missing/cat.png", "folder.png"} {
		if resp := site.do(http.MethodGet, name, nil); resp.Code != http.StatusNotFound {
			t.Errorf("download %q: %d; want 404", name, resp.Code)
		}
	}
}

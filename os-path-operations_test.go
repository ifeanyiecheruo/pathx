package pathx_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

// atBoth runs check with a path in a new directory twice: below a root, and as
// its own root, since the two reach the disk differently.
func atBoth(t *testing.T, check func(t *testing.T, path pathx.OSPath)) {
	t.Helper()
	t.Run("below a root", func(t *testing.T) {
		check(t, pathxtest.MustPath(t.TempDir()).Join(pathxtest.MustSubPath("x")))
	})
	t.Run("its own root", func(t *testing.T) { check(t, pathxtest.MustPath(t.TempDir(), "x")) })
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func checkHolds(t *testing.T, file pathx.OSPath, want string) {
	t.Helper()
	if data, err := file.ReadFile(); err != nil || string(data) != want {
		t.Errorf("%q holds %q, %v; want %q", file, data, err, want)
	}
}

func TestOpenFiles(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		if _, err := path.Open(); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("open a missing file: %v", err)
		}
		file, err := path.Create()
		mustSucceed(t, err)
		_, err = file.WriteString("hello")
		mustSucceed(t, errors.Join(err, file.Close()))

		file, err = path.OpenFile(os.O_APPEND|os.O_WRONLY, 0)
		mustSucceed(t, err)
		_, err = file.WriteString("!")
		mustSucceed(t, errors.Join(err, file.Close()))
		checkHolds(t, path, "hello!")

		file, err = path.Open()
		mustSucceed(t, err)
		start := make([]byte, 4)
		_, err = file.Read(start)
		if err := errors.Join(err, file.Close()); err != nil || string(start) != "hell" {
			t.Errorf("read %q, %v from the open file", start, err)
		}

		mustSucceed(t, path.Truncate(2))
		checkHolds(t, path, "he")
	})
}

func TestMakeAndRemove(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		inner := path.Join(pathxtest.MustSubPath("inner"))
		remove := pathx.RemoveAllOptions{RemoveRoot: true}
		mustSucceed(t, path.RemoveAll(remove)) // nothing there, no error
		mustSucceed(t, inner.RemoveAll())
		if err := path.Remove(); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("remove what is missing: %v", err)
		}
		mustSucceed(t, path.Mkdir(0o755))
		if err := path.Mkdir(0o755); !errors.Is(err, fs.ErrExist) {
			t.Errorf("make a directory twice: %v", err)
		}
		mustWrite(t, inner, "hi")
		if err := path.Remove(); err == nil {
			t.Error("removed a directory that is not empty")
		}
		mustSucceed(t, inner.Remove())
		mustSucceed(t, path.Remove())
		mustSucceed(t, inner.MkdirAll(0o755))
		mustSucceed(t, path.RemoveAll(remove))
		if exists(path) {
			t.Error("RemoveAll left the directory")
		}
	})
}

func TestTemporary(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		mustSucceed(t, path.Mkdir(0o755))
		seen := map[pathx.OSPath]bool{}
		for range 3 {
			file, made, err := path.CreateTemp("a*.txt")
			mustSucceed(t, err)
			_, err = file.WriteString("hi")
			mustSucceed(t, errors.Join(err, file.Close()))
			checkHolds(t, made, "hi")
			if name := made.Name(); !strings.HasPrefix(name, "a") || made.Ext() != ".txt" || made.Root() != path.Root() {
				t.Errorf("made %q with the root %q", made, made.Root())
			}
			directory, err := path.MkdirTemp("b")
			mustSucceed(t, err)
			if !isDirectory(directory) || !strings.HasPrefix(directory.Name(), "b") || directory.Root() != path.Root() {
				t.Errorf("made %q with the root %q", directory, directory.Root())
			}
			seen[made], seen[directory] = true, true
		}
		if entries, err := fs.ReadDir(path.DirFS(), "."); err != nil || len(entries) != 6 || len(seen) != 6 {
			t.Errorf("%d entries, %d paths, %v; want 6 of each", len(entries), len(seen), err)
		}
		for _, pattern := range []string{"a/*", "../a", string(filepath.Separator) + "a", "a" + string(filepath.Separator) + "*", "a\x00"} {
			if file, made, err := path.CreateTemp(pattern); err == nil || file != nil || !made.IsZero() {
				t.Errorf("CreateTemp(%q) made %q", pattern, made)
			}
		}
	})
}

func TestChtimesAndLstat(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		mustWrite(t, path, "hi")
		want := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
		mustSucceed(t, path.Chtimes(time.Time{}, want))
		if info, err := path.Lstat(); err != nil || !info.ModTime().Equal(want) || info.Name() != "x" {
			t.Errorf("Lstat = %v, %v; want x, modified %v", info, err, want)
		}
	})
}

// A hard link is another name of the same file, whatever the two roots.
func TestLink(t *testing.T) {
	folder := pathxtest.MustPath(t.TempDir())
	below := func(name string) pathx.OSPath { return folder.Join(pathxtest.MustSubPath(name)) }
	own := func(name string) pathx.OSPath { return pathxtest.MustPath(folder.String(), name) }
	file := mustWrite(t, below("f"), "old")
	for _, pair := range [][2]pathx.OSPath{
		{file, below("a")}, {file, own("b")}, {own("f"), below("c")}, {own("f"), own("d")},
	} {
		if err := pair[0].Link(pair[1]); err != nil {
			t.Errorf("link %q to %q: %v", pair[1], pair[0], err)
		}
	}
	mustWrite(t, file, "new")
	for _, name := range []string{"a", "b", "c", "d"} {
		checkHolds(t, below(name), "new")
	}
	if err := file.Link(below("a")); err == nil {
		t.Error("a link replaced a file")
	}
}

func TestChdir(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		t.Chdir(t.TempDir()) // restores the current directory after the test
		mustSucceed(t, path.Mkdir(0o755))
		mustSucceed(t, path.Chdir())
		mustSucceed(t, os.WriteFile("f", []byte("hi"), 0o644))
		checkHolds(t, path.Join(pathxtest.MustSubPath("f")), "hi")
		current, err := pathx.Getwd()
		mustSucceed(t, err)
		checkHolds(t, current.Join(pathxtest.MustSubPath("f")), "hi")
	})
}

func TestOpenRoot(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		mustSucceed(t, path.Mkdir(0o755))
		mustWrite(t, path.Join(pathxtest.MustSubPath("f")), "hi")
		root, err := path.OpenRoot()
		mustSucceed(t, err)
		data, err := root.ReadFile("f")
		if err := errors.Join(err, root.Close()); err != nil || string(data) != "hi" {
			t.Errorf("read %q, %v", data, err)
		}
	})
}

// With no symlink of its own, a path is where the system says it is (whose
// temporary directory may itself be reached through one), and must exist.
func TestEvalSymlinks(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		if got, err := path.EvalSymlinks(); !errors.Is(err, fs.ErrNotExist) || !got.IsZero() {
			t.Errorf("a missing file is really %q, %v; want an error", got, err)
		}
		mustWrite(t, path, "hi")
		want, err := filepath.EvalSymlinks(path.String())
		mustSucceed(t, err)
		wantRoot, err := filepath.EvalSymlinks(path.Root().String())
		mustSucceed(t, err)
		got, err := path.EvalSymlinks()
		if err != nil || got.String() != want || got.Root().String() != wantRoot {
			t.Errorf("%q is really %q with the root %q, %v; want %q with %q", path, got, got.Root(), err, want, wantRoot)
		}
		checkHolds(t, got, "hi")
	})
}

// CopyFS and DirFS are each other's opposite, and DirFS is a proper fs.FS.
func TestFileSystems(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		source := fstest.MapFS{"a/b.txt": {Data: []byte("b"), Mode: 0o644}, "c.txt": {Data: []byte("c"), Mode: 0o644}}
		mustSucceed(t, path.CopyFS(source))
		checkHolds(t, path.Join(pathxtest.MustSubPath("a/b.txt")), "b")
		if err := fstest.TestFS(path.DirFS(), "a/b.txt", "c.txt"); err != nil {
			t.Error(err)
		}
		mustWrite(t, path.Join(pathxtest.MustSubPath("c.txt")), "mine")
		if err := path.CopyFS(source); !errors.Is(err, fs.ErrExist) {
			t.Errorf("copy over a file: %v", err)
		}
		checkHolds(t, path.Join(pathxtest.MustSubPath("c.txt")), "mine")
		again := path.Join(pathxtest.MustSubPath("again"))
		mustSucceed(t, again.CopyFS(source))
		checkHolds(t, again.Join(pathxtest.MustSubPath("a/b.txt")), "b")
	})
}

// The zero OSPath is no path: nothing is done with it, least of all to the
// current directory.
func TestOperationsRefuseZeroOSPath(t *testing.T) {
	t.Chdir(t.TempDir())
	zero, now := pathx.OSPath{}, time.Now()
	real := mustWrite(t, pathxtest.MustPath(t.TempDir(), "f"), "hi")
	only := func(_ any, err error) error { return err }
	_, _, createTempError := zero.CreateTemp("a")
	_, openInFSError := zero.DirFS().Open(".")
	for name, err := range map[string]error{
		"Open": only(zero.Open()), "Create": only(zero.Create()), "OpenFile": only(zero.OpenFile(os.O_CREATE, 0o600)),
		"OpenRoot": only(zero.OpenRoot()), "CopyFS": zero.CopyFS(fstest.MapFS{}), "CreateTemp": createTempError,
		"MkdirTemp": only(zero.MkdirTemp("a")), "Mkdir": zero.Mkdir(0o700), "Remove": zero.Remove(),
		"RemoveAll": zero.RemoveAll(), "Truncate": zero.Truncate(0), "Lstat": only(zero.Lstat()),
		"Readlink": only(zero.Readlink()), "EvalSymlinks": only(zero.EvalSymlinks()), "Symlink": zero.Symlink("a"), "Link": zero.Link(real),
		"Link to it": real.Link(zero), "Chown": zero.Chown(-1, -1), "Lchown": zero.Lchown(-1, -1),
		"Chtimes": zero.Chtimes(now, now), "Chdir": zero.Chdir(), "DirFS": openInFSError,
	} {
		if err == nil {
			t.Errorf("%s did something with the zero OSPath", name)
		}
	}
}

// exists reports whether something is at path; false on any error.
func exists(path pathx.OSPath) bool {
	_, err := path.Stat()
	return err == nil
}

// isDirectory reports whether a directory is at path; false on any error.
func isDirectory(path pathx.OSPath) bool {
	info, err := path.Stat()
	return err == nil && info.IsDir()
}

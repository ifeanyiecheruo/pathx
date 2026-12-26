package pathx_test

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"testing"
	"testing/fstest"

	"github.com/ifeanyiecheruo/pathx"
	"github.com/ifeanyiecheruo/pathx/pathxtest"
)

var errBroken = errors.New("broken")

// brokenFS is files, but each operation on the name it holds fails.
type brokenFS struct {
	fs.FS
	open, stat, list string
}

func (files brokenFS) Open(name string) (fs.File, error) {
	if name == files.open {
		return nil, errBroken
	}
	file, err := files.FS.Open(name)
	if err == nil && name == files.stat {
		return brokenFile{file}, nil
	}
	return file, err
}

func (files brokenFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == files.list {
		return nil, errBroken
	}
	return fs.ReadDir(files.FS, name)
}

type brokenFile struct{ fs.File }

func (brokenFile) Stat() (fs.FileInfo, error) { return nil, errBroken }

// CopyFS copies symlinks as they are, and stops at what it cannot copy.
func TestCopyFS(t *testing.T) {
	files := fstest.MapFS{"a/f": {Data: []byte("hi")}}
	for name, testCase := range map[string]struct {
		source fs.FS
		want   error
	}{
		"open":     {brokenFS{FS: files, open: "a/f"}, errBroken},
		"stat":     {brokenFS{FS: files, stat: "a/f"}, errBroken},
		"list":     {brokenFS{FS: files, list: "a"}, errBroken},
		"readlink": {brokenFS{FS: fstest.MapFS{"link": {Data: []byte("a"), Mode: fs.ModeSymlink}}}, fs.ErrInvalid},
		"pipe":     {fstest.MapFS{"pipe": {Mode: fs.ModeNamedPipe}}, fs.ErrInvalid},
	} {
		if err := pathxtest.MustPath(t.TempDir()).CopyFS(testCase.source); !errors.Is(err, testCase.want) {
			t.Errorf("%s: %v; want %v", name, err, testCase.want)
		}
	}
}

// What fails for one of two roots, or for a directory that is missing, says so.
func TestMissing(t *testing.T) {
	root, other := pathxtest.MustPath(t.TempDir()), pathxtest.MustPath(t.TempDir())
	missing, file := root.Join(pathxtest.MustSubPath("missing")), other.Join(pathxtest.MustSubPath("f"))
	_, makeErr := missing.MkdirTemp("x-*")
	for operation, err := range map[string]error{"Link": missing.Link(file), "MkdirTemp": makeErr} {
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v; want that it does not exist", operation, err)
		}
	}
}

func TestMkdirTempRefusesSeparators(t *testing.T) {
	if made, err := pathxtest.MustPath(t.TempDir()).MkdirTemp("a/*"); err == nil {
		t.Errorf("MkdirTemp made %q", made)
	}
}

// A pattern may be malformed only once ".." in it is resolved.
func TestGlobMalformedOnceClean(t *testing.T) {
	if found, err := pathxtest.MustPath(t.TempDir()).Glob("[/]/.."); !errors.Is(err, path.ErrBadPattern) {
		t.Errorf("Glob = %v, %v; want a bad pattern", found, err)
	}
}

func TestChmod(t *testing.T) {
	atBoth(t, func(t *testing.T, path pathx.OSPath) {
		mustSucceed(t, path.WriteFile(nil, 0o600))
		mustSucceed(t, path.Chmod(0o400))
		if info, err := path.Stat(); err != nil || info.Mode().Perm()&0o200 != 0 {
			t.Errorf("after Chmod: %v, %v; want it read-only", info, err)
		}
		mustSucceed(t, path.Chmod(0o600)) // so that Windows lets it be removed
	})
}

// DirFS refuses names that an fs.FS does not have.
func TestDirFSNames(t *testing.T) {
	root := pathxtest.MustPath(t.TempDir())
	mustSucceed(t, os.WriteFile(root.Join(pathxtest.MustSubPath("f")).String(), []byte("hi"), 0o600))
	files, ok := root.DirFS().(fs.ReadLinkFS)
	if !ok {
		t.Fatal("DirFS is no fs.ReadLinkFS")
	}
	if info, err := files.Lstat("f"); err != nil || info.Size() != 2 {
		t.Errorf("Lstat = %v, %v", info, err)
	}
	if target, err := files.ReadLink("f"); err == nil {
		t.Errorf("ReadLink of a file = %q; want an error", target)
	}
	for _, name := range []string{"../f", "/f", ""} {
		_, open := files.Open(name)
		_, lstat := files.Lstat(name)
		_, readLink := files.ReadLink(name)
		for operation, err := range map[string]error{"Open": open, "Lstat": lstat, "ReadLink": readLink} {
			if !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("%s(%q): %v; want it invalid", operation, name, err)
			}
		}
	}
}

func TestMustParseOSSubPathPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	pathx.MustParseOSSubPath("../x")
}

package pathx

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Package os's operations on a path, confined to the path's root (see OSPath).
// Each does what its namesake there does, unless its comment says otherwise.
//
// Why they go through os.Root: checking a path's text cannot confine it, since
// any name in it may be a symlink on disk that leads out of the root. Looking
// for symlinks first and then calling package os does not either: package os
// takes the path as text, and the system looks up each name again, so another
// program can put a symlink there in between. os.Root has no such gap. It
// opens one directory at a time, each from the one before, and does the
// operation in the last one it opened, so that the check and the use are one
// step. Doing that ourselves would take each system's own calls, which is to
// write os.Root again.
//
// A path that is its own root is trusted, and may be a file, which os.Root
// cannot open, so for it package os is called directly (see access).
//
// Why some are written out here: os.Root lacks some of package os's operations
// (Truncate, Chdir, CreateTemp, MkdirTemp, CopyFS), and calling package os's
// own with p.String() would lose the confinement. They are built from what
// os.Root does have: a file or directory opened or created through it. An
// operation added here is to do the same.
//
// The exception is an operation on two paths that are not below the same root
// (Rename, Link), which os.Root cannot do at all. That one does check first
// and then call package os, gap included (see accessBoth).

// All of them give an EscapeError if a symlink leads out of the root.

// Open opens the file or directory at p for reading.
func (p OSPath) Open() (*os.File, error) {
	return accessFor(p, os.Open, (*os.Root).Open)
}

// Create creates the file at p, or truncates it if it exists, and opens it for
// reading and writing.
func (p OSPath) Create() (*os.File, error) {
	return accessFor(p, os.Create, (*os.Root).Create)
}

// OpenFile opens the file at p as flag (os.O_RDONLY, ...) says, with
// permissions perm if that creates it.
func (p OSPath) OpenFile(flag int, perm os.FileMode) (*os.File, error) {
	return accessFor(p,
		func(path string) (*os.File, error) { return os.OpenFile(path, flag, perm) },
		func(root *os.Root, name string) (*os.File, error) { return root.OpenFile(name, flag, perm) },
	)
}

// ReadFile is the file at p.
func (p OSPath) ReadFile() ([]byte, error) {
	var data []byte
	err := p.access(func(path string) error {
		var err error
		data, err = os.ReadFile(path)
		return err
	}, func(root *os.Root, name string) error {
		var err error
		data, err = root.ReadFile(name)
		return err
	})
	return data, err
}

// WriteFile writes data to the file at p, creating or truncating it.
func (p OSPath) WriteFile(data []byte, perm os.FileMode) error {
	return p.access(
		func(path string) error { return os.WriteFile(path, data, perm) },
		func(root *os.Root, name string) error { return root.WriteFile(name, data, perm) },
	)
}

// OpenRoot opens the directory at p as an os.Root, for many operations below
// it without opening it for each. The caller closes it.
func (p OSPath) OpenRoot() (*os.Root, error) {
	return accessFor(p, os.OpenRoot, (*os.Root).OpenRoot)
}

// WalkDir calls visit for p and, if p is a directory, for everything under it,
// in lexical order, as fs.WalkDir does over the root's files: visit may
// return fs.SkipDir or fs.SkipAll. Each entry carries its path in the same
// root. A name the system does not allow in a path ends the walk with an
// error.
//
// As for filepath.WalkDir, visit is told what fails, and decides whether the
// walk goes on. If that is p itself, such as when nothing is there, the entry
// has only its Path, and its other methods panic: check err first.
func (p OSPath) WalkDir(visit func(entry DirEntry, err error) error) error {
	if p.IsZero() {
		return errors.New("pathx: the zero OSPath is no path")
	}
	// visitOnly is for when p is all there is to visit.
	visitOnly := func(entry fs.DirEntry, err error) error {
		err = visit(DirEntry{DirEntry: entry, Path: p}, err)
		if errors.Is(err, fs.SkipDir) || errors.Is(err, fs.SkipAll) {
			return nil
		}
		return err
	}
	if p.sub == here {
		info, err := p.Stat()
		if err != nil {
			return visitOnly(nil, err)
		}
		if !info.IsDir() { // os.Root opens only directories
			return visitOnly(fs.FileInfoToDirEntry(info), nil)
		}
	}
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return visitOnly(nil, err)
	}
	name := p.sub.String()
	err = fs.WalkDir(root.FS(), filepath.ToSlash(name), func(walked string, entry fs.DirEntry, err error) error {
		sub := filepath.FromSlash(walked)
		if err == nil && sub != name {
			if err := checkOS("directory entry", entry.Name()); err != nil {
				return err
			}
		}
		path := OSPath{root: p.root, sub: subPathOf(sub)}
		return visit(DirEntry{DirEntry: entry, Path: path}, path.asEscape(root, err))
	})
	return closeAfter(err, root)
}

// Glob is the paths that match pattern, each in the same root, or none if
// nothing does. The pattern is relative to the directory at p, whose own name
// is not part of it, so that a "[" there matches itself. It is written as for
// filepath.Glob, with "/" as a separator on every system, and "\" too on
// Windows. As there, "**" is no more than "*", and what cannot be read is
// passed over.
//
// The pattern may lead above p with "..", which is resolved from the text
// alone, but it is an EscapeError if that leaves the root or if the pattern is
// absolute, and path.ErrBadPattern if it is malformed.
func (p OSPath) Glob(pattern string) ([]OSPath, error) {
	if p.IsZero() {
		return nil, errors.New("pathx: the zero OSPath is no path")
	}
	slashed := filepath.ToSlash(pattern)
	if _, err := path.Match(slashed, ""); err != nil {
		return nil, fmt.Errorf("pathx: the pattern %q: %w", pattern, err)
	}
	if strings.HasPrefix(slashed, "/") || filepath.VolumeName(pattern) != "" {
		return nil, &EscapeError{Path: pattern, Root: p.root}
	}
	if pattern == "" {
		return nil, nil // it matches nothing, not p, as for filepath.Glob
	}
	literal := strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(p.sub.ToSlash())
	fromRoot := path.Join(literal, slashed)
	if fromRoot == ".." || strings.HasPrefix(fromRoot, "../") {
		return nil, &EscapeError{Path: pattern, Root: p.root}
	}
	matches, err := fs.Glob(p.Root().DirFS(), fromRoot)
	if err != nil {
		return nil, err
	}
	var found []OSPath
	for _, match := range matches {
		sub, err := ConvertToOSSubPath(match)
		if err != nil {
			return nil, err
		}
		found = append(found, OSPath{root: p.root, sub: sub})
	}
	return found, nil
}

// DirFS is the files below the directory at p, for what takes an fs.FS. Unlike
// os.DirFS, it does not follow a symlink out of p's root.
func (p OSPath) DirFS() fs.FS { return directoryFS{directory: p} }

// CopyFS copies the files of source into the directory at p, creating it if
// need be. As os.CopyFS does, it fails rather than overwrite a file.
func (p OSPath) CopyFS(source fs.FS) error {
	if err := p.MkdirAll(0o777); err != nil {
		return err
	}
	return p.inRoot(func(root *os.Root, name string) error {
		return fs.WalkDir(source, ".", func(from string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			local, err := filepath.Localize(from)
			if err != nil {
				return fmt.Errorf("pathx: copy %q: %w", from, err)
			}
			to := filepath.Join(name, local)
			switch entry.Type() {
			case fs.ModeDir:
				return root.MkdirAll(to, 0o777)
			case fs.ModeSymlink:
				target, err := fs.ReadLink(source, from)
				if err != nil {
					return err
				}
				return root.Symlink(target, to)
			case 0:
				return copyFile(root, to, source, from)
			default:
				return &fs.PathError{Op: "CopyFS", Path: from, Err: fs.ErrInvalid}
			}
		})
	})
}

// CreateTemp creates a new file in the directory at p, opened for reading and
// writing, and gives its path, in the same root. Its name is pattern with
// random text in place of the last "*", or at the end if there is none. The
// caller closes and removes it.
func (p OSPath) CreateTemp(pattern string) (*os.File, OSPath, error) {
	path, err := p.tempPath(pattern)
	if err != nil {
		return nil, OSPath{}, err
	}
	file, err := path.OpenFile(os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, OSPath{}, err
	}
	return file, path, nil
}

// MkdirTemp creates a new directory in the directory at p, named as CreateTemp
// names a file, and gives its path, in the same root. The caller removes it.
// The top level function MkdirTemp is a helper to create
// temporary directories in the system's temporary folder.
func (p OSPath) MkdirTemp(pattern string) (OSPath, error) {
	path, err := p.tempPath(pattern)
	if err != nil {
		return OSPath{}, err
	}
	if err := path.Mkdir(0o700); err != nil {
		return OSPath{}, err
	}
	return path, nil
}

// Mkdir creates the directory at p; the one it is in must exist.
func (p OSPath) Mkdir(perm os.FileMode) error {
	return p.access(
		func(path string) error { return os.Mkdir(path, perm) },
		func(root *os.Root, name string) error { return root.Mkdir(name, perm) },
	)
}

// MkdirAll creates the directory at p and any parents it needs, the root
// itself included: the root is the directory the path was made for, so a
// destination that does not exist yet can be made through it.
func (p OSPath) MkdirAll(perm os.FileMode) error {
	if p.IsZero() {
		return errors.New("pathx: the zero OSPath is no path")
	}
	if err := os.MkdirAll(p.root, perm); err != nil || p.sub == here {
		return err
	}
	return p.inRoot(func(root *os.Root, name string) error { return root.MkdirAll(name, perm) })
}

// Remove removes the file or empty directory at p; a symlink is itself removed,
// not what it points to.
func (p OSPath) Remove() error {
	return p.access(os.Remove, (*os.Root).Remove)
}

// RemoveAll removes what is at p and everything below it, without following
// symlinks. It is no error if nothing is there.
//
// It refuses a p that is its own root, unless options say RemoveRoot: a name
// such as "a/.." leads to the root it is joined onto, and would otherwise take
// everything with it.
func (p OSPath) RemoveAll(options ...RemoveAllOptions) error {
	removeRoot := slices.ContainsFunc(options, func(option RemoveAllOptions) bool { return option.RemoveRoot })
	if p.sub == here && !p.IsZero() && !removeRoot {
		return fmt.Errorf("pathx: %q is a root: to remove all of it, pass RemoveAllOptions{RemoveRoot: true}", p)
	}
	err := p.access(os.RemoveAll, (*os.Root).RemoveAll)
	if errors.Is(err, fs.ErrNotExist) { // the root itself does not exist
		return nil
	}
	return err
}

// Rename moves the file or directory at p to to, replacing what is there as
// os.Rename does; a symlink is itself moved or replaced, not what it points
// to. What is below a root is reached without leaving it. The roots may
// differ, but as for os.Rename, a move to another disk may fail.
//
// Unless both paths are below the same root, the confinement is checked just
// before the rename, not during it, so it does not hold against a program that
// replaces a directory by a symlink in between.
func (p OSPath) Rename(to OSPath) error {
	return p.accessBoth(to, "rename", os.Rename, (*os.Root).Rename)
}

// Truncate changes the size of the file at p.
func (p OSPath) Truncate(size int64) error {
	return p.access(
		func(path string) error { return os.Truncate(path, size) },
		func(root *os.Root, name string) error {
			file, err := root.OpenFile(name, os.O_WRONLY, 0) // os.Root has no Truncate
			if err != nil {
				return err
			}
			return closeAfter(file.Truncate(size), file)
		},
	)
}

// Stat describes the file or directory at p, following a symlink below the
// root only within it.
func (p OSPath) Stat() (fs.FileInfo, error) {
	var info fs.FileInfo
	err := p.access(func(path string) error {
		var err error
		info, err = os.Stat(path)
		return err
	}, func(root *os.Root, name string) error {
		var err error
		info, err = root.Stat(name)
		return err
	})
	return info, err
}

// Lstat describes what is at p; a symlink is itself described, not what it
// points to.
func (p OSPath) Lstat() (fs.FileInfo, error) {
	return accessFor(p, os.Lstat, (*os.Root).Lstat)
}

// Readlink is the target of the symlink at p, as it was written: it may be
// relative to the directory p is in, or lead out of p's root.
func (p OSPath) Readlink() (string, error) {
	return accessFor(p, os.Readlink, (*os.Root).Readlink)
}

// EvalSymlinks is where p really is, with every symlink on the way followed,
// those in its root's own path too. It is an error if nothing is there.
//
// The root of the result is p's real root, which may differ from p's though it
// is the same directory. If p leads out of its root, the result is its own root
// instead: to call this is to ask where the symlinks lead, so unlike in every
// other operation they are followed out. To stay in the root, use p itself.
//
// To tell whether two paths are the same file, compare what Stat gives with
// os.SameFile.
func (p OSPath) EvalSymlinks() (OSPath, error) {
	if p.IsZero() {
		return OSPath{}, errors.New("pathx: the zero OSPath is no path")
	}
	rootText, err := filepath.EvalSymlinks(p.root)
	if err != nil {
		return OSPath{}, err
	}
	root, err := ParseOSPath(rootText)
	if err != nil || p.sub == here {
		return root, err
	}
	text, err := filepath.EvalSymlinks(p.String())
	if err != nil {
		return OSPath{}, err
	}
	if inside, err := root.ConvertAndJoin(text); err == nil {
		return inside, nil
	}
	return ParseOSPath(text) // outside
}

// Symlink makes p a symlink to target, which is kept as written, unchecked:
// the root confines where a symlink leads when it is followed, not when it is
// made. Below a root, only a relative target that stays in it is followed.
func (p OSPath) Symlink(target string) error {
	return p.access(
		func(path string) error { return os.Symlink(target, path) },
		func(root *os.Root, name string) error { return root.Symlink(target, name) },
	)
}

// Link makes link another name of the file at p, a hard link. What is below a
// root is reached without leaving it, checked as Rename does.
func (p OSPath) Link(link OSPath) error {
	return p.accessBoth(link, "link", func(path, linkPath string) error {
		if p.sub != here {
			// Some systems link to what a symlink points to, which may be outside.
			info, err := p.Lstat()
			if err != nil {
				return err
			}
			if info.Mode()&fs.ModeSymlink != 0 {
				return fmt.Errorf("pathx: link %q to %q: the first is a symlink, and may lead out of its root", p, link)
			}
		}
		return os.Link(path, linkPath)
	}, (*os.Root).Link)
}

// Chmod sets the permissions of the file or directory at p.
func (p OSPath) Chmod(perm os.FileMode) error {
	return p.access(
		func(path string) error { return os.Chmod(path, perm) },
		func(root *os.Root, name string) error { return root.Chmod(name, perm) },
	)
}

// Chown sets the numeric user and group that own what is at p; -1 leaves one
// as it is. It fails on Windows.
func (p OSPath) Chown(user, group int) error {
	return p.access(
		func(path string) error { return os.Chown(path, user, group) },
		func(root *os.Root, name string) error { return root.Chown(name, user, group) },
	)
}

// Lchown is Chown, but of a symlink itself, not of what it points to.
func (p OSPath) Lchown(user, group int) error {
	return p.access(
		func(path string) error { return os.Lchown(path, user, group) },
		func(root *os.Root, name string) error { return root.Lchown(name, user, group) },
	)
}

// Chtimes sets when what is at p was last accessed and modified; a zero time
// leaves one as it is.
func (p OSPath) Chtimes(accessed, modified time.Time) error {
	return p.access(
		func(path string) error { return os.Chtimes(path, accessed, modified) },
		func(root *os.Root, name string) error { return root.Chtimes(name, accessed, modified) },
	)
}

// Chdir makes the directory at p the current directory of the whole program.
func (p OSPath) Chdir() error {
	return p.access(os.Chdir, func(root *os.Root, name string) error {
		directory, err := root.Open(name) // os.Root has no Chdir
		if err != nil {
			return err
		}
		return closeAfter(directory.Chdir(), directory)
	})
}

// tempPath is a path in the directory at p for a new file or directory, named
// from pattern as CreateTemp says. The random text is long enough that no two
// are the same, so unlike os.CreateTemp there is no need to try again; what
// creates it must still fail if something is there.
func (p OSPath) tempPath(pattern string) (OSPath, error) {
	if strings.ContainsAny(pattern, "/"+string(filepath.Separator)) {
		return OSPath{}, fmt.Errorf("pathx: the pattern %q holds a separator, so it is not a name", pattern)
	}
	prefix, suffix := pattern, ""
	if star := strings.LastIndexByte(pattern, '*'); star >= 0 {
		prefix, suffix = pattern[:star], pattern[star+1:]
	}
	name, err := ParseOSSubPath(prefix + rand.Text() + suffix)
	if err != nil {
		return OSPath{}, err
	}
	return p.Join(name), nil
}

// closeAfter closes files after an operation that gave err, and is err itself
// unless closing fails too. errors.Join alone would wrap err even then, and
// os.IsNotExist does not look into what it gives.
func closeAfter(err error, files ...io.Closer) error {
	for _, file := range files {
		if closeErr := file.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}
	return err
}

// copyFile copies the file from of source to the new file to below root.
func copyFile(root *os.Root, to string, source fs.FS, from string) error {
	reader, err := source.Open(from)
	if err != nil {
		return err
	}
	info, err := reader.Stat()
	if err != nil {
		return closeAfter(err, reader)
	}
	writer, err := root.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o666|info.Mode()&0o777)
	if err != nil {
		return closeAfter(err, reader)
	}
	_, err = io.Copy(writer, reader)
	return closeAfter(err, writer, reader)
}

// checkFolder fails unless the directory p is in is reached without leaving
// p's root, and is the one p's text leads to. A root itself is trusted.
func (p OSPath) checkFolder() error {
	return p.access(func(string) error { return nil }, func(root *os.Root, name string) error {
		folder := filepath.Dir(name)
		confined, err := root.Stat(folder)
		if err != nil {
			return err
		}
		return checkIs(confined, filepath.Join(p.root, folder))
	})
}

// checkIs fails unless expected describes the directory that package os finds
// at path.
func checkIs(expected fs.FileInfo, path string) error {
	found, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(expected, found) {
		return fmt.Errorf("pathx: the directory %q changed while it was checked", path)
	}
	return nil
}

// access runs itself with p's whole path if p is its own root, which is
// trusted and may be a file, or below as inRoot does if p is below its root.
func (p OSPath) access(itself func(path string) error, below func(root *os.Root, name string) error) error {
	if p.sub == here && !p.IsZero() {
		return itself(p.root)
	}
	return p.inRoot(below)
}

// accessFor is p.access for an operation that gives a value.
func accessFor[Value any](p OSPath, itself func(path string) (Value, error), below func(root *os.Root, name string) (Value, error)) (Value, error) {
	var value Value
	err := p.access(func(path string) error {
		var err error
		value, err = itself(path)
		return err
	}, func(root *os.Root, name string) error {
		var err error
		value, err = below(root, name)
		return err
	})
	return value, err
}

// accessBoth is access for an operation on two paths, p and to, which operation
// names in an error. It runs below if both are below the same root. Otherwise
// it runs apart with their whole paths, since os.Root reaches neither another
// root nor a root itself, after checking that the directory each is in is
// reached without leaving its root. The check comes before apart, not during
// it, and does not cover what is at the paths themselves: apart must not
// follow a symlink there.
func (p OSPath) accessBoth(to OSPath, operation string, apart func(path, toPath string) error, below func(root *os.Root, name, toName string) error) error {
	if to.root == p.root && p.sub != here && to.sub != here {
		return p.inRoot(func(root *os.Root, name string) error { return below(root, name, to.sub.String()) })
	}
	if err := errors.Join(p.checkFolder(), to.checkFolder()); err != nil {
		return fmt.Errorf("pathx: %s %q to %q: %w", operation, p, to, err)
	}
	return apart(p.String(), to.String())
}

// inRoot opens p's root, a directory, and runs do with it and p's path below
// it, closing the root after.
func (p OSPath) inRoot(do func(root *os.Root, name string) error) error {
	if p.IsZero() {
		return errors.New("pathx: the zero OSPath is no path")
	}
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return err
	}
	return closeAfter(p.asEscape(root, do(root, p.sub.String())), root)
}

// asEscape is err, from an operation on p in root, as an EscapeError if it is
// os.Root's refusal to leave root. Package os does not export that error, so
// err is compared with what asking for ".." gives, which is always it.
func (p OSPath) asEscape(root *os.Root, err error) error {
	var escape *EscapeError
	if err == nil || errors.As(err, &escape) {
		return err
	}
	_, refusal := root.Lstat("..")
	var cause *fs.PathError
	if !errors.As(refusal, &cause) || !errors.Is(err, cause.Err) {
		return err
	}
	return &EscapeError{Path: p.String(), Root: p.root, Err: err}
}

// directoryFS is the files below directory. It opens the root for each file,
// so that, like os.DirFS, there is nothing to close.
type directoryFS struct{ directory OSPath }

func (files directoryFS) Open(name string) (fs.File, error) {
	path, err := files.at("open", name)
	if err != nil {
		return nil, err
	}
	file, err := path.Open()
	if err != nil {
		return nil, err // not file, which would be a non-nil fs.File
	}
	return file, nil
}

// Lstat and ReadLink make files an fs.ReadLinkFS, as os.DirFS is, so that
// CopyFS can copy the symlinks in it.
func (files directoryFS) Lstat(name string) (fs.FileInfo, error) {
	path, err := files.at("lstat", name)
	if err != nil {
		return nil, err
	}
	return path.Lstat()
}

func (files directoryFS) ReadLink(name string) (string, error) {
	path, err := files.at("readlink", name)
	if err != nil {
		return "", err
	}
	return path.Readlink()
}

// at is the path of the file that an fs.FS calls name, for operation.
func (files directoryFS) at(operation, name string) (OSPath, error) {
	local, err := filepath.Localize(name)
	if err != nil {
		return OSPath{}, &fs.PathError{Op: operation, Path: name, Err: fs.ErrInvalid}
	}
	return files.directory.Join(subPathOf(local)), nil
}

package pathx

import "os"

// Package os's functions that give a path, each as an OSPath that is its own
// root. The system or the environment says where these are, so they are
// converted, and fail if what they say is not an absolute path.
//
// Those that give a directory take what to join onto it. The root is then what
// was joined, not the directory: other programs keep their files there too, so
// a program rarely wants to be confined to all of it rather than to its own
// part.

// Executable is the file this program was started from.
func Executable() (OSPath, error) { return systemPath(os.Executable, nil) }

// Getwd is the current directory with elem joined on, as its own root.
func Getwd(elem ...OSSubPath) (OSPath, error) { return systemPath(os.Getwd, elem) }

// TempDir is the directory for temporary files with elem joined on, as its own
// root. Unlike os.TempDir it can fail, since the environment may name one that
// is not absolute.
func TempDir(elem ...OSSubPath) (OSPath, error) {
	return systemPath(func() (string, error) { return os.TempDir(), nil }, elem)
}

// MkdirTemp creates a new directory, with the permissions 0o700, in the one for
// temporary files, and gives its path, as its own root. Its name is made from
// pattern as OSPath.CreateTemp makes one. The caller removes it, which takes
// RemoveAllOptions.RemoveRoot.
//
// For one in another directory, and in its root, use OSPath.MkdirTemp.
func MkdirTemp(pattern string) (OSPath, error) {
	temp, err := TempDir()
	if err != nil {
		return OSPath{}, err
	}
	directory, err := temp.MkdirTemp(pattern)
	if err != nil {
		return OSPath{}, err
	}
	return OSPath{root: directory.String()}, nil
}

// UserCacheDir is the directory for the current user's cached data with elem
// joined on, as its own root: a program names its own part of it.
func UserCacheDir(elem ...OSSubPath) (OSPath, error) { return systemPath(os.UserCacheDir, elem) }

// UserConfigDir is the directory for the current user's configuration with elem
// joined on, as its own root: a program names its own part of it.
func UserConfigDir(elem ...OSSubPath) (OSPath, error) { return systemPath(os.UserConfigDir, elem) }

// UserHomeDir is the current user's home directory with elem joined on, as its
// own root.
func UserHomeDir(elem ...OSSubPath) (OSPath, error) { return systemPath(os.UserHomeDir, elem) }

// systemPath is what find, a function of package os, gives with elem joined on,
// as its own root.
func systemPath(find func() (string, error), elem []OSSubPath) (OSPath, error) {
	text, err := find()
	if err != nil {
		return OSPath{}, err
	}
	directory, err := ConvertToOSPath(text)
	if err != nil {
		return OSPath{}, err
	}
	return OSPath{root: directory.Join(elem...).String()}, nil
}

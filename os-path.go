package pathx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// OSPath is an absolute path in the operating system's own form, confined to a
// root, the file or directory it was made for (see ParseOSPath). The root
// itself is trusted: file operations on it are those of package os, except
// that RemoveAll has to be told to remove it. No join leaves the root, and
// file operations on what is below it go through os.Root, so that a symlink
// pointing outside the root, or a reserved name on Windows, fails instead of
// reaching beyond it. Each operation opens the root afresh, so nothing is held
// between calls (and a root replaced between two calls is the new one for the
// second). String gives the whole path without the confinement, for what needs
// one (another program's working directory), and to build a path outside the
// root.
//
// The zero OSPath is no path: its operations fail.
type OSPath struct {
	root string    // what it is confined to, an absolute path
	sub  OSSubPath // where below it
}

// ConvertFromWorkingDir is ConvertToOSPath, but resolves text that is not
// absolute from the current directory: for text from whoever runs the program,
// such as an argument, which may lead anywhere. Absolute text is taken as it
// is, even if there is no current directory. As for ConvertToOSPath, no text
// and an empty piece are errors; "." is the current directory.
//
// The result does not change with the current directory, so call this once,
// where the text comes in.
func ConvertFromWorkingDir(text ...string) (OSPath, error) {
	converted, err := convertAll("OS path", text)
	if err != nil {
		return OSPath{}, err
	}
	if path, err := osPath(converted); err == nil || len(converted) == 0 {
		return path, err
	}
	current, err := Getwd()
	if err != nil {
		return OSPath{}, err
	}
	return osPath(append([]string{current.String()}, converted...))
}

// ConvertToOSPath is ParseOSPath with each piece's separators converted first
// ("/" to "\" on Windows), as ConvertToOSSubPath does.
func ConvertToOSPath(text ...string) (OSPath, error) {
	converted, err := convertAll("OS path", text)
	if err != nil {
		return OSPath{}, err
	}
	return osPath(converted)
}

// ParseOSPath is the file or directory text names, as the root of an OSPath.
// The text is trusted to say where that is, so if it names a symlink, the
// symlink is followed; what is joined onto the path is confined below it. A
// root made from another OSPath's text may so lie outside that OSPath's root,
// even if the text is below it: to keep a file confined to a directory, join
// its name onto the directory's path.
//
// The pieces of text are joined, then cleaned: ".." is resolved from the text
// alone, not through symlinks. An absolute piece replaces what came before
// it, as does one with another volume; on Windows a piece on the same drive
// ("C:x" onto "C:\a") joins on, and a rooted one ("\x") keeps the volume
// before it.
//
// It is an error if there are no pieces, or if one is empty (as the zero
// OSPath's text is), or holds a character the system does not allow in a
// path, or a separator it does not use, or if the result is not absolute. On
// Windows that includes a path that depends on the current drive ("\x") or on
// a drive's current directory ("C:", "C:x").
func ParseOSPath(text ...string) (OSPath, error) {
	if err := checkAll("OS path", text); err != nil {
		return OSPath{}, err
	}
	return osPath(text)
}

// String is p's whole path in the system's form.
func (p OSPath) String() string {
	if p.IsZero() {
		return ""
	}
	return joinSubPath(p.root, []OSSubPath{p.sub})
}

// IsZero reports whether p is no path.
func (p OSPath) IsZero() bool { return p.root == "" }

// Join is p with elem joined on, below it, in the same root.
func (p OSPath) Join(elem ...OSSubPath) OSPath {
	return OSPath{root: p.root, sub: p.sub.Join(elem...)}
}

// ConvertAndJoin is p with text joined on as ConvertToOSPath joins it, in the
// same root, or an EscapeError if that is outside the root. What counts is where the
// result is: ".." may climb above p, and absolute text replaces p, as long as
// the result is in the root. It is also an error if text is not valid in a
// path or has an empty piece (see ParseOSPath), or if p is the zero OSPath.
func (p OSPath) ConvertAndJoin(text ...string) (OSPath, error) {
	joined, err := ConvertToOSPath(append([]string{p.String()}, text...)...)
	if err != nil {
		return OSPath{}, err
	}
	sub, err := filepath.Rel(p.root, joined.root)
	if err != nil || !filepath.IsLocal(sub) {
		return OSPath{}, &EscapeError{Path: joined.root, Root: p.root}
	}
	return OSPath{root: p.root, sub: subPathOf(sub)}, nil
}

// MarshalText is p's whole path, as String gives it, for encoding/json and
// others. The zero OSPath's text is empty.
//
// There is no UnmarshalText on purpose: decoding a request would let whoever
// sent it choose the root. Decode a string, or an OSSubPath to join onto a root
// of your own, or make the OSPath yourself if you trust the text.
func (p OSPath) MarshalText() ([]byte, error) { return []byte(p.String()), nil }

// Rel is path relative to p, as text in the system's form: joined onto p, it
// gives path. It starts with ".." if path is not below p, and is path's whole
// text if no relative path leads there, as between two drives on Windows;
// ConvertAndJoin accepts either within a root. Like filepath.Rel it compares
// only the text. It is an error if either is the zero OSPath.
func (p OSPath) Rel(path OSPath) (string, error) {
	if p.IsZero() || path.IsZero() {
		return "", errors.New("pathx: the zero OSPath is no path, so nothing is relative to it")
	}
	relative, err := filepath.Rel(p.String(), path.String())
	if err != nil {
		// Both are absolute, so all that can differ is the volume.
		return path.String(), nil
	}
	return relative, nil
}

// Root is what p is confined to: the path it was made from, by joins or by
// walking a directory, or p itself if it was made from text. The zero OSPath's
// root is the zero OSPath.
func (p OSPath) Root() OSPath { return OSPath{root: p.root} }

// Ext is p's file extension, the dot included.
func (p OSPath) Ext() string { return filepath.Ext(p.Name()) }

// Name is p's last element.
func (p OSPath) Name() string {
	if sub := p.sub.String(); sub != "." {
		return filepath.Base(sub)
	}
	return filepath.Base(p.root)
}

// osPath is pieces, each already checked against the system's rules, joined
// into one clean absolute path, as the root of an OSPath. It fails if there
// are none or one is empty, since skipping it would hide that the caller's
// path is missing. It also fails if the result is not absolute, since it would
// then mean another place as the current directory changes. filepath.IsAbs
// refuses the Windows paths that only read like absolute ones: "C:x" is
// relative to the current directory of its drive, and "\x" to the current
// drive.
func osPath(pieces []string) (OSPath, error) {
	if len(pieces) == 0 {
		return OSPath{}, errors.New("pathx: no text names no path")
	}
	if slices.Contains(pieces, "") {
		return OSPath{}, fmt.Errorf("pathx: %q has an empty piece, which names nothing", pieces)
	}
	joined := joinOS(pieces)
	if !filepath.IsAbs(joined) {
		return OSPath{}, fmt.Errorf("pathx: %q is not an absolute path: put the directory it is relative to before it", joined)
	}
	return OSPath{root: joined}, nil
}

// joinOS is elements, none of them empty, joined. It works around the limitation that
// filepath.Join concatenates without honoring semantics where
// a join of a relative path and an absolute path results in an absolute path
// e.g filepath.Join("a", "C:\x") gives "a\C:\x" instead of "C:\x"
func joinOS(elements []string) string {
	joined := ""
	for _, element := range elements {
		volume := filepath.VolumeName(element)
		switch {
		case volume != "" && !filepath.IsAbs(element) && len(volume) == 2 && strings.EqualFold(volume, filepath.VolumeName(joined)):
			// Element contains a relative path with a volume prefix, the volume prefix should be ignored
			// We do this to prevent joining ("C:\a", "C:x") from producing "C:\a\C:x" instead of "C:\a\x"
			joined = filepath.Join(joined, element[len(volume):])

		case volume != "" || filepath.IsAbs(element):
			// Element is an absolute path make it the result of the join.
			// We do this to prevent...
			// joining ("C:\a", "D:\x") from producing "C:\a\D:\x" instead of "D:\x"
			// joining ("a", "\\server\share") from producing "a\server\share" instead of "\\server\share"
			// joining ("/a", "/x") from producing "/a/x" instead of "/x"
			joined = filepath.Clean(element)

		case os.IsPathSeparator(element[0]):
			// Element starts with a path separator and should be treated as an absolute path
			// even though it does not have a volume prefix.
			// We do this to prevent joining ("C:\a", "\x") from producing "C:\a\x" instead of "C:\x"
			joined = filepath.Clean(filepath.VolumeName(joined) + element)

		default:
			// Append relative path as normal
			joined = filepath.Join(joined, element)
		}
	}
	return joined
}

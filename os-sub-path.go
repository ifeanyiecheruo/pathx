package pathx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// here is the OSSubPath of where it starts: ".", the zero OSSubPath.
var here = OSSubPath{}

// ConvertToOSSubPath is ParseOSSubPath with each piece's separators converted
// first ("/" to "\" on Windows; none on Unix, where "\" is an ordinary
// character), as ConvertToOSPath does.
func ConvertToOSSubPath(text ...string) (OSSubPath, error) {
	converted, err := convertAll("subpath", text)
	if err != nil {
		return OSSubPath{}, err
	}
	return osSubPath(converted)
}

// MustParseOSSubPath is ParseOSSubPath(text...), or a panic: for a name
// fixed in the source ("package.json"), where an error is a bug.
func MustParseOSSubPath(text ...string) OSSubPath {
	parsed, err := ParseOSSubPath(text...)
	if err != nil {
		panic(err)
	}
	return parsed
}

// ParseOSSubPath cleans and constructs an OSSubPath from one or more pieces
// of text, joined, or an error if there are none, or if a piece holds a
// character the system does not allow in a path or a separator it does not
// use, or is not a subpath (see OSSubPath). The error is an EscapeError if a
// piece would lead out of what it is joined onto.
func ParseOSSubPath(text ...string) (OSSubPath, error) {
	if err := checkAll("subpath", text); err != nil {
		return OSSubPath{}, err
	}
	return osSubPath(text)
}

// OSSubPath is a relative path in the operating system's own form, like an
// OSPath, that stays below whatever it is joined onto: not empty, not absolute,
// with no volume and no ".." that reaches above where it starts, and on Windows
// not a reserved name (filepath.IsLocal). Joining one onto a path cannot leave
// that path, so OSPath.Join takes OSSubPaths and cannot fail.
//
// It may be ".", also from text such as "a/..", which joined onto a path gives
// that path itself. Where that is not wanted, as for the name of a file, compare
// the two.
//
// The zero OSSubPath is "."; only this package makes one without checking
// it.
type OSSubPath struct {
	path string // empty for "."
}

// Join is p with elem joined on: a subpath still.
func (p OSSubPath) Join(elem ...OSSubPath) OSSubPath {
	return subPathOf(joinSubPath(p.String(), elem))
}

// MarshalText is p as ToSlash writes it, for encoding/json and others, so that
// what one system writes another can read.
func (p OSSubPath) MarshalText() ([]byte, error) { return []byte(p.ToSlash()), nil }

// Name is p's last element.
func (p OSSubPath) Name() string { return filepath.Base(p.String()) }

// String is p in the system's form; "." for where it starts.
func (p OSSubPath) String() string {
	if p.path == "" {
		return "."
	}
	return p.path
}

// osSubPath is pieces, each already checked against the system's rules, which
// leave no reserved names, as an OSSubPath, or an error if there are none or one
// is not a subpath.
func osSubPath(pieces []string) (OSSubPath, error) {
	if len(pieces) == 0 {
		return OSSubPath{}, errors.New("pathx: no text names no path")
	}
	for _, piece := range pieces {
		if piece == "" {
			return OSSubPath{}, fmt.Errorf("pathx: %q has an empty piece, which names nothing", pieces)
		}
		if !filepath.IsLocal(piece) {
			return OSSubPath{}, &EscapeError{Path: piece}
		}
	}
	return subPathOf(filepath.Join(pieces...)), nil
}

// subPathOf is text as an OSSubPath, unchecked: only for clean text this
// package already knows is a subpath. Every OSSubPath is made here, so that "."
// is always the zero OSSubPath, and OSSubPaths that say the same are equal.
func subPathOf(text string) OSSubPath {
	if text == "." {
		return here
	}
	return OSSubPath{path: text}
}

// ToSlash is p written with "/" on every system, for a format that fixes it,
// such as a lockfile's keys or a URL. ConvertToOSSubPath reads it back. On Unix
// a "\" in a name stays as it is, which Windows would read as a separator.
func (p OSSubPath) ToSlash() string { return filepath.ToSlash(p.String()) }

// UnmarshalText sets p to ConvertToOSSubPath(text), or fails as it does and
// leaves p as it was: a decoded OSSubPath is checked like any other.
func (p *OSSubPath) UnmarshalText(text []byte) error {
	converted, err := ConvertToOSSubPath(string(text))
	if err != nil {
		return err
	}
	*p = converted
	return nil
}

// joinSubPath is base, a clean path, with elements, clean subpaths, joined
// on: what filepath.Join gives, built in at most one allocation. Clean parts
// joined by one separator are clean already, so the parts are copied in
// once, a "." part (which joins nothing) skipped; a base left as it was is
// returned without copying. Only a bare volume ("C:", which filepath.Join
// joins on without a separator, "C:x") takes filepath.Join itself.
func joinSubPath(base string, elements []OSSubPath) string {
	if base != "" && base != "." && filepath.VolumeName(base) == base {
		parts := make([]string, 0, len(elements)+1)
		parts = append(parts, base)
		for _, element := range elements {
			parts = append(parts, element.String())
		}
		return filepath.Join(parts...)
	}
	start := base
	if start == "." {
		start = ""
	}
	size := len(start)
	for _, element := range elements {
		if text := element.path; text != "" && text != "." {
			size += len(text) + 1
		}
	}
	if size == len(start) {
		if base == "" && len(elements) > 0 {
			return "." // as filepath.Join("", ".") is
		}
		return base
	}
	var joined strings.Builder
	joined.Grow(size)
	joined.WriteString(start)
	for _, element := range elements {
		text := element.path
		if text == "" || text == "." {
			continue
		}
		if joined.Len() > 0 && !os.IsPathSeparator(joined.String()[joined.Len()-1]) {
			joined.WriteByte(filepath.Separator)
		}
		joined.WriteString(text)
	}
	return joined.String()
}

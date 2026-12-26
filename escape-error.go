package pathx

import "fmt"

// EscapeError is the error for a path that would lead out of where it is to
// stay: by its text, such as "../x" or an absolute path, or by a symlink on
// disk. Code that handles names from others can tell such an attempt from an
// ordinary failure, such as a file that is missing:
//
//	var escape *pathx.EscapeError
//	if errors.As(err, &escape) { ... }
type EscapeError struct {
	// Path is what leads out: the text that was given, in the system's form, or,
	// for a symlink, the whole path of the operation that met it.
	Path string
	// Root is what Path is to stay in, or empty for an OSSubPath, which is not
	// joined onto anything yet.
	Root string
	// Err is what the file operation failed with, or nil if the text alone
	// leads out.
	Err error
}

// Error says what leads out of where. It holds whole paths, so it is for the
// program's own log, not for a client.
func (e *EscapeError) Error() string {
	where := "where it starts"
	if e.Root != "" {
		where = fmt.Sprintf("its root %q", e.Root)
	}
	if e.Err != nil {
		return fmt.Sprintf("pathx: %q leads out of %s: %v", e.Path, where, e.Err)
	}
	return fmt.Sprintf("pathx: %q leads out of %s", e.Path, where)
}

// Unwrap is e.Err.
func (e *EscapeError) Unwrap() error { return e.Err }

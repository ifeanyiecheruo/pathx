// Package pathx is file paths as values, in the operating system's own form:
// OSPath, absolute and confined to a root directory, for files on disk; and
// OSSubPath, a relative path that stays below what it is joined onto. Each is a
// struct, so only this package makes one without checking it; everything that
// builds one from text checks it, and fails on what the path cannot hold,
// since a path has no escaping to fall back on.
//
// The aim is that no file operation lands somewhere its author did not expect,
// through a subtlety of joining paths or of symlinks: a ".." in joined text, an
// absolute piece that replaces what came before it, a symlink on the way. So
// what is joined onto an OSPath, and what is done with it, stays in its root,
// or fails.
//
// Leaving a root on purpose is another matter: where the code says so, it is
// trusted. EvalSymlinks follows symlinks wherever they lead, String gives the
// path as text for anything else to use, and a new OSPath, with its own root,
// can be built from that text:
//
//	config, err := pathx.ConvertToOSPath(directory.String(), "../shared/config.json")
//
// Text that is not absolute is refused, rather than quietly resolved from the
// current directory. Where that is what is meant, as for a command's argument,
// say so:
//
//	source, err := pathx.ConvertFromWorkingDir(argument)
package pathx

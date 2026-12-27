// Package pathx is a path handling library to prevent path traversal attacks.
//
// A program that builds file paths can be tricked into reading or writing files it never meant to touch.
// With pathx you choose a safe root directory once, and pathx operations cannot escape it silently.
//
//	uploads, err := pathx.ConvertToOSPath("/srv/uploads") // the folder to stay in
//	image, err := uploads.ConvertAndJoin(name)            // fails for "../../etc/passwd"
//	content, err := image.ReadFile()                      // fails for a symlink that leads out
//
// Any attempt to escape the safe root gives an [EscapeError].
//
// # Types
//
//   - [OSPath] is an absolute path with a safe root, and the file operations we can safely perform on that path
//   - [OSSubPath] is a relative path that never climbs above where it starts, so it is safe to join onto any OSPath.
package pathx

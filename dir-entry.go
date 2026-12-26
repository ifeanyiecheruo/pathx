package pathx

import "io/fs"

// DirEntry is an entry OSPath.WalkDir found: the
// fs.DirEntry, and its path, confined to the same root.
type DirEntry struct {
	fs.DirEntry
	// Path is the entry's path: where it was found, joined with its name.
	Path OSPath
}

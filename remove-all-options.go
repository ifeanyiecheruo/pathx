package pathx

// RemoveAllOptions changes what OSPath.RemoveAll does. The zero value is what
// it does by default.
type RemoveAllOptions struct {
	// RemoveRoot lets RemoveAll remove a path that is its own root. Do not set it
	// for a path that a name from someone else was joined onto: ".", or "a/..",
	// makes that the root.
	RemoveRoot bool
}

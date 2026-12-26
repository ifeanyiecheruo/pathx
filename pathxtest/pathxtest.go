// Package pathxtest builds paths for tests, from text the test controls:
// each helper panics where pathx would return an error, so a test that gets
// its own paths wrong fails at once.
package pathxtest

import "github.com/ifeanyiecheruo/pathx"

// MustPath is pathx.ConvertToOSPath(elem...): the file or directory elem
// names, as the root of an OSPath; or a panic.
func MustPath(elem ...string) pathx.OSPath {
	built, err := pathx.ConvertToOSPath(elem...)
	if err != nil {
		panic(err)
	}
	return built
}

// MustJoin is base.ConvertAndJoin(elem...), or a panic.
func MustJoin(base pathx.OSPath, elem ...string) pathx.OSPath {
	joined, err := base.ConvertAndJoin(elem...)
	if err != nil {
		panic(err)
	}
	return joined
}

// MustSubPath is pathx.ConvertToOSSubPath(elem...), or a panic.
func MustSubPath(elem ...string) pathx.OSSubPath {
	built, err := pathx.ConvertToOSSubPath(elem...)
	if err != nil {
		panic(err)
	}
	return built
}

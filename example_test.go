package pathx_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/ifeanyiecheruo/pathx"
)

// Store a file under a name from someone else, such as the client of a server.
func Example() {
	directory, err := os.MkdirTemp("", "uploads")
	if err != nil {
		panic(err)
	}
	uploads, err := pathx.ConvertToOSPath(directory) // the root
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := uploads.RemoveAll(pathx.RemoveAllOptions{RemoveRoot: true}); err != nil {
			panic(err)
		}
	}()

	for _, name := range []string{"cat.txt", "../../etc/passwd"} {
		sub, err := pathx.ConvertToOSSubPath(name)
		if err != nil {
			fmt.Println("refused:", name)
			continue
		}
		file := uploads.Join(sub) // cannot leave the uploads
		if err := file.WriteFile([]byte("meow"), 0o600); err != nil {
			panic(err)
		}
		data, err := file.ReadFile()
		if err != nil {
			panic(err)
		}
		fmt.Printf("stored: %s holds %q\n", name, data)
	}
	// Output:
	// stored: cat.txt holds "meow"
	// refused: ../../etc/passwd
}

func ExampleConvertToOSSubPath() {
	for _, name := range []string{"pets/cat.png", "pets/../cat.png", "../cat.png", "/etc/passwd"} {
		sub, err := pathx.ConvertToOSSubPath(name)
		if err != nil {
			fmt.Println(name, "is refused")
			continue
		}
		fmt.Println(name, "is", sub.ToSlash())
	}
	// Output:
	// pets/cat.png is pets/cat.png
	// pets/../cat.png is cat.png
	// ../cat.png is refused
	// /etc/passwd is refused
}

// Text that is not absolute is refused, rather than quietly resolved from the
// current directory.
func ExampleConvertToOSPath() {
	_, err := pathx.ConvertToOSPath("uploads")
	fmt.Println(err != nil)
	// Output: true
}

// An argument may be relative to where the program was started.
func ExampleConvertFromWorkingDir() {
	current, err := pathx.Getwd()
	if err != nil {
		panic(err)
	}
	uploads, err := pathx.ConvertFromWorkingDir("uploads")
	if err != nil {
		panic(err)
	}
	relative, err := current.Rel(uploads)
	fmt.Println(relative, err)
	// Output: uploads <nil>
}

// The joined directory is the root: nothing below it leads to the files of
// other programs.
func ExampleUserConfigDir() {
	config, err := pathx.UserConfigDir(pathx.MustParseOSSubPath("my-program"))
	if err != nil {
		fmt.Println("the system names no directory for configuration:", err)
		return
	}
	settings := config.Join(pathx.MustParseOSSubPath("settings.json"))
	fmt.Println(settings) // such as /home/me/.config/my-program/settings.json
}

// Convert and join in one step, with one error to check. ".." may climb, but
// not out of the root.
func ExampleOSPath_ConvertAndJoin() {
	uploads, err := pathx.TempDir(pathx.MustParseOSSubPath("uploads"))
	if err != nil {
		panic(err)
	}
	for _, name := range []string{"pets/cat.png", "../../etc/passwd"} {
		_, err := uploads.ConvertAndJoin(name)
		fmt.Println(name, err == nil)
	}
	// Output:
	// pets/cat.png true
	// ../../etc/passwd false
}

func ExampleOSPath_Join() {
	uploads, err := pathx.TempDir(pathx.MustParseOSSubPath("uploads"))
	if err != nil {
		panic(err)
	}
	image := uploads.Join(pathx.MustParseOSSubPath("pets"), pathx.MustParseOSSubPath("cat.png"))
	fmt.Println(image.Name(), image.Ext(), image.Root() == uploads)
	// Output: cat.png .png true
}

func ExampleOSPath_WalkDir() {
	directory, err := os.MkdirTemp("", "uploads")
	if err != nil {
		panic(err)
	}
	uploads, err := pathx.ConvertToOSPath(directory)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := uploads.RemoveAll(pathx.RemoveAllOptions{RemoveRoot: true}); err != nil {
			panic(err)
		}
	}()
	pets := uploads.Join(pathx.MustParseOSSubPath("pets"))
	if err := pets.Mkdir(0o755); err != nil {
		panic(err)
	}
	if err := pets.Join(pathx.MustParseOSSubPath("cat.txt")).WriteFile(nil, 0o600); err != nil {
		panic(err)
	}

	err = uploads.WalkDir(func(entry pathx.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			fmt.Println(entry.Path.Name()) // entry.Path is in the uploads too
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	// Output: cat.txt
}

// Tell an attempt to get out from an ordinary failure.
func ExampleEscapeError() {
	for _, name := range []string{"../../etc/passwd", ""} {
		_, err := pathx.ConvertToOSSubPath(name)
		var escape *pathx.EscapeError
		if errors.As(err, &escape) {
			fmt.Println(name, "tried to get out")
			continue
		}
		fmt.Println(err)
	}
	// Output:
	// ../../etc/passwd tried to get out
	// pathx: [""] has an empty piece, which names nothing
}

// An OSSubPath in decoded JSON is checked like any other.
func ExampleOSSubPath_UnmarshalText() {
	var request struct{ Image pathx.OSSubPath }
	fmt.Println(json.Unmarshal([]byte(`{"image": "pets/cat.png"}`), &request), request.Image.Name())
	fmt.Println(json.Unmarshal([]byte(`{"image": "../secret.png"}`), &request) != nil)
	// Output:
	// <nil> cat.png
	// true
}

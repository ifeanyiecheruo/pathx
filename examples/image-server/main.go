// Command image-server is an example of pathx, described in README.md.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/ifeanyiecheruo/pathx"
)

const largestImage = 10 << 20

var defaultTempSubDir = pathx.MustParseOSSubPath("image-server")

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(os.Args[1:], logger); err != nil {
		logger.Error("image-server stopped", "error", err)
		os.Exit(1)
	}
}

func run(arguments []string, logger *slog.Logger) error {
	flags := flag.NewFlagSet("image-server", flag.ContinueOnError)
	address := flags.String("address", "localhost:8080", "where to listen")
	directory := flags.String("directory", "", "where to store images (default: image-server in the temporary directory)")
	username := flags.String("username", "", "the username that clients must give (required)")
	password := flags.String("password", "", "the password that clients must give (required)")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	accepted, err := newCredentials(*username, *password)
	if err != nil {
		return err
	}
	uploads, err := uploadsDirectory(*directory)
	if err != nil {
		return err
	}
	if err := uploads.MkdirAll(0o755); err != nil {
		return err
	}
	logger.Info("listening", "address", *address, "directory", uploads)
	server := &http.Server{
		Addr:              *address,
		Handler:           newImageServer(uploads, largestImage, accepted, logger),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return server.ListenAndServe()
}

// uploadsDirectory is the directory to store images in, as the root nothing
// below leaves.
//
// CLASSIC BUG: keeping the argument as it is.
//
//	uploads := *directory // "uploads"
//
// A relative path means any change to the current directory results in uploads going to an unexpected directory.
// An empty path quietly means the current directory.
//
// WITH PATHX: an OSPath is absolute, so relative text cannot become an OSPath without
// saying what it is relative to.
func uploadsDirectory(argument string) (pathx.OSPath, error) {
	var uploads pathx.OSPath
	var err error

	if argument == "" {
		uploads, err = pathx.TempDir(defaultTempSubDir)
	} else {
		uploads, err = pathx.ConvertFromWorkingDir(argument)
	}

	if err != nil {
		return pathx.OSPath{}, fmt.Errorf("-directory: %w", err)
	}

	return uploads, err
}

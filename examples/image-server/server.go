package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/gif" // so that image.DecodeConfig knows the formats
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ifeanyiecheruo/pathx"
)

var (
	errBadName  = errors.New("not a name for an image")
	errNotImage = errors.New("not an image of the kind its name says")
)

// imageServer stores and serves the images below uploads.
type imageServer struct {
	uploads pathx.OSPath
	largest int64 // in bytes
	logger  *slog.Logger
}

// newImageServer serves the images below uploads to clients that have the
// accepted credentials, and takes images of up to largest bytes from them.
func newImageServer(uploads pathx.OSPath, largest int64, accepted credentials, logger *slog.Logger) http.Handler {
	server := &imageServer{uploads: uploads, largest: largest, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /images/{name...}", server.upload)
	mux.HandleFunc("GET /images/{name...}", server.download)
	return accepted.protect(mux) // all of it, so that no route is forgotten
}

func (server *imageServer) upload(resp http.ResponseWriter, req *http.Request) {
	target, err := server.imageAt(req.PathValue("name"))
	if err == nil {
		err = server.store(target, http.MaxBytesReader(resp, req.Body, server.largest))
	}
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		resp.WriteHeader(http.StatusCreated)
	case errors.Is(err, errBadName):
		http.Error(resp, errBadName.Error(), http.StatusBadRequest)
	case errors.Is(err, errNotImage):
		http.Error(resp, errNotImage.Error(), http.StatusUnsupportedMediaType)
	case errors.As(err, &tooLarge):
		http.Error(resp, "the image is too large", http.StatusRequestEntityTooLarge)
	default:
		// The error names paths on the server, which is sensitive information, not intended for the client.
		server.logger.Error("upload", "image", target, "error", err)
		http.Error(resp, "the image could not be stored", http.StatusInternalServerError)
	}
}

func (server *imageServer) download(resp http.ResponseWriter, req *http.Request) {
	target, err := server.imageAt(req.PathValue("name"))
	if err != nil {
		http.Error(resp, errBadName.Error(), http.StatusBadRequest)
		return
	}
	// CLASSIC BUG: opening the path as text.
	//
	//	file, err := os.Open(filepath.Join(uploads, name))
	//
	// Even with a name that was checked, this follows symlinks. If "pets" in the
	// uploads is a symlink to /home/me, put there by a backup, an unpacked
	// archive or another program, then /images/pets/private.png is
	// /home/me/private.png.
	//
	// WITH PATHX: Open fails if a symlink on the way, or the file itself, leads
	// out of the uploads.
	file, err := target.Open()
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			server.logger.Warn("download", "image", target, "error", err)
		}
		http.NotFound(resp, req) // whatever the reason, as it tells the client least
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			server.logger.Error("download", "image", target, "error", err)
		}
	}()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(resp, req)
		return
	}
	// Say what it is, so that no browser guesses that an upload is a web page.
	resp.Header().Set("Content-Type", "image/"+formatOf(target))
	resp.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(resp, req, target.Name(), info.ModTime(), file)
}

// imageAt is where the image a client calls name is, or errBadName if there can
// be none.
//
// CLASSIC BUG: joining the name onto the directory.
//
//	target := filepath.Join(uploads, name)
//
// Join resolves "..", so "../../etc/cron.d/job" is a path outside the uploads.
// The router does not prevent it: it cleans "/images/../x", but not
// "/images/..%2Fx", which is decoded only after the route is chosen.
//
// CLASSIC BUG: checking the result as text.
//
//	if !strings.HasPrefix(target, uploads) { ... }
//
// "../uploads-private/x.png" passes, since "/srv/uploads-private" starts with
// "/srv/uploads". On Windows there is more to forget: "..\x.png", "C:x.png",
// and device names such as "NUL".
//
// WITH PATHX: an OSSubPath cannot be made from a name that is absolute, climbs
// out or names a device, so having one is proof of the check. Join takes
// nothing else, which leaves no way to forget it.
func (server *imageServer) imageAt(name string) (pathx.OSPath, error) {
	sub, err := pathx.ConvertToOSSubPath(name)
	if err != nil {
		return pathx.OSPath{}, fmt.Errorf("%w: %w", errBadName, err)
	}
	target := server.uploads.Join(sub)
	// The uploads themselves (".") are in the uploads, but are no image.
	if target == server.uploads || formatOf(target) == "" {
		return pathx.OSPath{}, errBadName
	}
	return target, nil
}

// store writes content to target, or fails and leaves what was there.
//
// CLASSIC BUG: writing to the path as text.
//
//	os.MkdirAll(filepath.Dir(target), 0o755)
//	os.WriteFile(target, content, 0o644)
//
// As when reading, a symlink below the uploads sends the write anywhere the
// server may write. Looking for symlinks first is not enough, since one can be
// put there between the check and the write.
//
// WITH PATHX: each step is confined to the uploads as it is done. If target
// itself is a symlink, Rename replaces it, not the file it leads to.
func (server *imageServer) store(target pathx.OSPath, content io.Reader) (err error) {
	received, err := server.receive(formatOf(target), content)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, received.Remove())
		}
	}()
	// ".." is fine here: it is ours, not the client's, and still cannot leave the
	// uploads.
	folder, err := target.ConvertAndJoin("..")
	if err != nil {
		return err
	}
	if err := folder.MkdirAll(0o755); err != nil {
		return err
	}
	return received.Rename(target)
}

// receive writes content to a new temporary file and gives its path, or fails
// and leaves nothing, with errNotImage if content is not an image in format.
// The file is in the uploads so that it can be renamed into place, and has a
// name that imageAt refuses, so that no client reads it before it is checked.
func (server *imageServer) receive(format string, content io.Reader) (path pathx.OSPath, err error) {
	file, path, err := server.uploads.CreateTemp("upload-*.tmp")
	if err != nil {
		return pathx.OSPath{}, err
	}
	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			err = errors.Join(err, path.Remove())
		}
	}()
	if _, err := io.Copy(file, content); err != nil {
		return path, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return path, err
	}
	if _, found, err := image.DecodeConfig(file); err != nil || found != format {
		return path, errNotImage
	}
	return path, nil
}

// formatOf is the image format target's name says it has, or "" if none.
func formatOf(target pathx.OSPath) string {
	switch strings.ToLower(target.Ext()) {
	case ".gif":
		return "gif"
	case ".jpg", ".jpeg":
		return "jpeg"
	case ".png":
		return "png"
	default:
		return ""
	}
}

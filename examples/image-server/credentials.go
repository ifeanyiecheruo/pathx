package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
)

// credentials are the only username and password that the server accepts.
type credentials struct {
	username string
	password string
}

// newCredentials fails if either is missing, so that the server never runs open
// or with a default that everybody knows.
func newCredentials(username, password string) (credentials, error) {
	if username == "" || password == "" {
		return credentials{}, errors.New("-username and -password are both needed")
	}
	if strings.Contains(username, ":") { // it ends the username in a request
		return credentials{}, errors.New("-username cannot contain a colon")
	}
	return credentials{username: username, password: password}, nil
}

// protect is handler for the requests that carry the credentials, by HTTP basic
// authentication. Others get 401 and never reach it.
func (wanted credentials) protect(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		username, password, _ := req.BasicAuth() // both empty if there are none
		// Check both, always, so that the time it takes does not tell which is wrong.
		matches := sameText(username, wanted.username) & sameText(password, wanted.password)
		if matches != 1 {
			resp.Header().Set("WWW-Authenticate", `Basic realm="image-server", charset="UTF-8"`)
			http.Error(resp, "a username and password are needed", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(resp, req)
	})
}

// sameText is 1 if given is wanted, and otherwise 0. The time it takes does not
// tell how much of it is right, nor, thanks to the hashes, how long wanted is.
func sameText(given, wanted string) int {
	givenHash, wantedHash := sha256.Sum256([]byte(given)), sha256.Sum256([]byte(wanted))
	return subtle.ConstantTimeCompare(givenHash[:], wantedHash[:])
}

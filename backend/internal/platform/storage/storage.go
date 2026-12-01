// Package storage holds the types file storage is described with.
// Browsers upload straight to a storage: the API hands out a short-lived URL,
// then checks what arrived before publishing it.
package storage

import "errors"

var (
	// ErrNotFound means there's no file under that key.
	ErrNotFound = errors.New("storage: file not found")
	// ErrChanged means the file is no longer the version that was asked for.
	ErrChanged = errors.New("storage: file changed")
)

// Upload is where a browser sends one file: PUT the bytes to URL with Headers.
type Upload struct {
	URL     string
	Headers map[string]string
}

// Object describes a stored file. Version changes whenever its bytes do.
type Object struct {
	Size    int64
	Version string
}

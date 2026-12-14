//go:build !unix

package file

import "io/fs"

// On non-Unix systems (e.g. Windows) file modes and ownership do not describe
// access, which is governed by ACLs: the per-user cache directory used by
// default is already private to the user.

func checkOwnership(string, fs.FileInfo) error { return nil }

func checkNotWritableByOthers(string, fs.FileInfo) error { return nil }

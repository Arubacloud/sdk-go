//go:build unix

package file

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

// checkOwnership verifies that path is owned by the current user.
func checkOwnership(path string, info fs.FileInfo) error {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	if uid := os.Getuid(); int(st.Uid) != uid {
		return fmt.Errorf("%q is owned by uid %d, not by the current user (uid %d)", path, st.Uid, uid)
	}
	return nil
}

// checkNotWritableByOthers verifies that group and others cannot write to dir.
func checkNotWritableByOthers(dir string, info fs.FileInfo) error {
	if info.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("token directory %q is writable by group or others (mode %v): use a directory private to the current user", dir, info.Mode().Perm())
	}
	return nil
}

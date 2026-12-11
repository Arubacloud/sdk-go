//go:build unix

package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Arubacloud/sdk-go/internal/ports/auth"
)

func TestTokenFileName_StaysInsideBaseDir(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"../../etc/evil", "a/b", `a\b`, "..", ".hidden", "", strings.Repeat("x", 200)} {
		repo := NewFileTokenRepository(id, dir)
		require.Equal(t, dir, filepath.Dir(repo.path), "client ID %q", id)
		require.True(t, strings.HasSuffix(repo.path, ".token.json"))
	}
	require.Equal(t, filepath.Join(dir, "my-client_1.token.json"), NewFileTokenRepository("my-client_1", dir).path)
}

func TestSaveToken_ReplacesSymlinkWithoutFollowingIt(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(t.TempDir(), "victim.txt")
	require.NoError(t, os.WriteFile(victim, []byte("original"), 0o600))

	repo := NewFileTokenRepository("user-123", dir)
	require.NoError(t, os.Symlink(victim, repo.path))

	require.NoError(t, repo.SaveToken(t.Context(), &auth.Token{AccessToken: accessToken, Expiry: expiry}))

	data, err := os.ReadFile(victim)
	require.NoError(t, err)
	require.Equal(t, "original", string(data), "the symlink target must not be overwritten")

	info, err := os.Lstat(repo.path)
	require.NoError(t, err)
	require.True(t, info.Mode().IsRegular())
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1, "no temporary file must be left behind")
}

func TestFetchToken_RejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	planted := filepath.Join(t.TempDir(), "planted.json")
	require.NoError(t, os.WriteFile(planted, []byte(`{"access_token":"attacker"}`), 0o600))

	repo := NewFileTokenRepository("user-123", dir)
	require.NoError(t, os.Symlink(planted, repo.path))

	token, err := repo.FetchToken(t.Context())
	require.Error(t, err)
	require.Nil(t, token)
}

func TestRejectsDirectoryWritableByOthers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "shared")
	require.NoError(t, os.Mkdir(dir, 0o700))
	require.NoError(t, os.Chmod(dir, 0o777))

	repo := NewFileTokenRepository("user-123", dir)
	err := repo.SaveToken(t.Context(), &auth.Token{AccessToken: accessToken, Expiry: expiry})
	require.ErrorContains(t, err, "writable by group or others")

	_, err = repo.FetchToken(t.Context())
	require.ErrorContains(t, err, "writable by group or others")
}

func TestSaveToken_CreatesPrivateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	repo := NewFileTokenRepository("user-123", dir)
	require.NoError(t, repo.SaveToken(t.Context(), &auth.Token{AccessToken: accessToken, Expiry: expiry}))

	info, err := os.Stat(dir)
	require.NoError(t, err)
	require.Zero(t, info.Mode().Perm()&0o077)
}

func TestFetchToken_MissingDirectoryIsNotFound(t *testing.T) {
	repo := NewFileTokenRepository("user-123", filepath.Join(t.TempDir(), "missing"))
	_, err := repo.FetchToken(t.Context())
	require.ErrorIs(t, err, auth.ErrTokenNotFound)
}

func TestRejectsDirectoryOwnedByAnotherUser(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("cannot test ownership as root")
	}
	// "/" is owned by root and not writable by others.
	err := checkOwnership("/", mustStat(t, "/"))
	require.ErrorContains(t, err, "not by the current user")
}

func mustStat(t *testing.T, p string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(p)
	require.NoError(t, err)
	return info
}

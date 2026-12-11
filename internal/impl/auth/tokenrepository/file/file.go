package file

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/Arubacloud/sdk-go/internal/ports/auth"
)

// TokenRepository is a struct that implements the auth.TokenRepository interface
// using the local file system for token persistence.
//
// The base directory must be private to the current user: on Unix systems it
// must be owned by the user and not writable by group or others, otherwise
// tokens are neither read nor written. Token files are written atomically
// (temporary file and rename) with mode 0600, and a token path that is not a
// regular file owned by the user (e.g. a symbolic link) is rejected.
type TokenRepository struct {
	baseDir string // The root directory where token files are stored.
	path    string // The full, absolute path to the specific token file.
}

var _ auth.TokenRepository = (*TokenRepository)(nil)

// safeName matches client IDs that can be used as a file name as they are.
var safeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// NewFileTokenRepository is the constructor for TokenRepository.
// It constructs the full file path where the token will be stored.
//
// The file name is "<clientID>.token.json" when the client ID only contains
// letters, digits, '.', '_' and '-'; otherwise it is derived from a SHA-256 of
// the client ID, so the file always stays inside baseDir.
func NewFileTokenRepository(clientID, baseDir string) *TokenRepository {
	return &TokenRepository{
		baseDir: baseDir,
		path:    filepath.Join(baseDir, tokenFileName(clientID)),
	}
}

func tokenFileName(clientID string) string {
	if safeName.MatchString(clientID) {
		return clientID + ".token.json"
	}
	sum := sha256.Sum256([]byte(clientID))
	return hex.EncodeToString(sum[:]) + ".token.json"
}

// FetchToken retrieves the token from the file system.
// It reads the file, decodes the JSON content into an *auth.Token, and returns it.
func (tr *TokenRepository) FetchToken(ctx context.Context) (*auth.Token, error) {
	if err := checkPrivateDir(tr.baseDir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, auth.ErrTokenNotFound
		}
		return nil, err
	}

	info, err := os.Lstat(tr.path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, auth.ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}
	if err := checkPrivateFile(tr.path, info); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(tr.path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, auth.ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	var token auth.Token
	if err := json.Unmarshal(data, &token); err != nil {
		// Return an error if JSON unmarshalling fails (file corruption).
		return nil, err
	}

	return &token, nil
}

// SaveToken serializes and persists the given *auth.Token to the file system.
// It creates the base directory (mode 0700) if needed, checks that it is
// private to the current user, and replaces the token file atomically.
func (tr *TokenRepository) SaveToken(ctx context.Context, token *auth.Token) error {
	// Basic validation: ensure the input token is not nil.
	if token == nil {
		return fmt.Errorf("token cannot be nil")
	}
	// Marshal the token struct into a JSON byte array.
	tokenJSON, err := json.Marshal(token)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(tr.baseDir, 0o700); err != nil {
		return err
	}
	if err := checkPrivateDir(tr.baseDir); err != nil {
		return err
	}

	// os.CreateTemp creates the file with mode 0600, and never reuses an
	// existing path. Rename then replaces the token path itself: an existing
	// symbolic link there is replaced, never followed.
	tmp, err := os.CreateTemp(tr.baseDir, ".token-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create token file: %w", err)
	}
	tmpName := tmp.Name()

	_, err = tmp.Write(tokenJSON)
	err = errors.Join(err, tmp.Close())
	if err == nil {
		err = os.Rename(tmpName, tr.path)
	}
	if err != nil {
		if rmErr := os.Remove(tmpName); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
			err = errors.Join(err, rmErr)
		}
		return fmt.Errorf("failed to write token file: %w", err)
	}
	return nil
}

// checkPrivateDir verifies that dir is a directory that only the current user
// can write to (the checks are platform-specific, see owner_unix.go).
func checkPrivateDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("token directory %q is not a directory", dir)
	}
	if err := checkNotWritableByOthers(dir, info); err != nil {
		return err
	}
	return checkOwnership(dir, info)
}

// checkPrivateFile verifies that the token path is a regular file (not a
// symbolic link, device, ...) owned by the current user.
func checkPrivateFile(path string, info fs.FileInfo) error {
	if !info.Mode().IsRegular() {
		return fmt.Errorf("token file %q is not a regular file", path)
	}
	return checkOwnership(path, info)
}

package restclient

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrInvalidPath is returned when a request path contains an empty, "." or
// ".." segment: typically an empty or malformed resource ID.
var ErrInvalidPath = errors.New("invalid request path")

// BuildPath formats an API path template (e.g. "/projects/%s/vpcs/%s"),
// escaping each parameter as a single path segment, so that a resource ID can
// never add segments, query parameters or a fragment to the request.
func BuildPath(format string, params ...string) string {
	args := make([]any, len(params))
	for i, p := range params {
		args[i] = url.PathEscape(p)
	}
	return fmt.Sprintf(format, args...)
}

// validatePath rejects paths with empty, "." or ".." segments: an empty ID
// would address the parent collection, and dot segments another resource.
func validatePath(path string) error {
	segments := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for _, s := range segments {
		if s == "" || s == "." || s == ".." {
			return fmt.Errorf("%w %q: empty, \".\" or \"..\" segment (check the resource IDs)", ErrInvalidPath, path)
		}
	}
	return nil
}

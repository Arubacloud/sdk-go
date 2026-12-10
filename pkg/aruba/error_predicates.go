package aruba

import (
	"errors"
	"net/http"
)

// StatusCode returns the HTTP status code of the first *HTTPError in err's chain, or 0 when
// err is nil or does not wrap an *HTTPError (e.g. a transport or validation error).
func StatusCode(err error) int {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.StatusCode
	}
	return 0
}

// IsNotFound reports whether err is an API error with status 404 Not Found, e.g. the
// resource passed to Get or Delete does not exist (anymore). Wrapped errors are supported.
func IsNotFound(err error) bool {
	return StatusCode(err) == http.StatusNotFound
}

// IsConflict reports whether err is an API error rejecting the request because of the
// current state of the resource: 409 Conflict, 412 Precondition Failed or 423 Locked.
// Such requests may succeed when retried later. Wrapped errors are supported.
func IsConflict(err error) bool {
	switch StatusCode(err) {
	case http.StatusConflict, http.StatusPreconditionFailed, http.StatusLocked:
		return true
	}
	return false
}

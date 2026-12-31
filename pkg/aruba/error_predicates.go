package aruba

import (
	"errors"
	"net/http"
	"strings"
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

// HasErrorLabel reports whether err is an API error whose body carries a validation error with
// the given label, or a label ending with "."+label (e.g. "MULTIPLE_CHANGES" matches
// "COMPUTE.CLOUD_SERVER.MULTIPLE_CHANGES"). Wrapped errors are supported.
func HasErrorLabel(err error, label string) bool {
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || httpErr.ErrResp == nil {
		return false
	}
	for _, e := range httpErr.ErrResp.Errors {
		if e.Label == label || strings.HasSuffix(e.Label, "."+label) {
			return true
		}
	}
	return false
}

// IsMultipleChanges reports whether err is the 400 the Compute API returns when one update of a
// Cloud Server changes more than one property (label MULTIPLE_CHANGES). UpdateCloudServerV2InSteps
// avoids it by sending one change per request.
func IsMultipleChanges(err error) bool {
	return StatusCode(err) == http.StatusBadRequest && HasErrorLabel(err, "MULTIPLE_CHANGES")
}

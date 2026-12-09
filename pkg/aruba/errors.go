package aruba

import (
	"fmt"
	"strings"

	"github.com/Arubacloud/sdk-go/pkg/types"
)

// maxErrorBodyExcerpt is the maximum number of bytes of an unparsed error body included in
// HTTPError.Error().
const maxErrorBodyExcerpt = 512

// HTTPError is returned by Delete methods when the server responds with a non-2xx status.
// Callers can inspect StatusCode, Body, and ErrResp without unwrapping a resource wrapper.
type HTTPError struct {
	StatusCode int
	Body       []byte
	ErrResp    *types.ErrorResponse
}

// Error returns "HTTP <status>", followed by the title and detail of the error body when
// present, the field-level validation errors ("[Field: message; ...]") and the trace id
// ("(traceId ...)"). When the body could not be parsed, a truncated excerpt of it is
// included instead, so that the cause of the error is never lost.
func (e *HTTPError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "HTTP %d", e.StatusCode)
	if e.ErrResp == nil {
		if body := strings.TrimSpace(string(e.Body)); body != "" {
			if len(body) > maxErrorBodyExcerpt {
				body = body[:maxErrorBodyExcerpt] + "..."
			}
			b.WriteString(": ")
			b.WriteString(body)
		}
		return b.String()
	}

	title := ""
	if e.ErrResp.Title != nil {
		title = *e.ErrResp.Title
	}
	detail := ""
	if e.ErrResp.Detail != nil {
		detail = *e.ErrResp.Detail
	}
	switch {
	case detail != "":
		fmt.Fprintf(&b, ": %s — %s", title, detail)
	case title != "":
		fmt.Fprintf(&b, ": %s", title)
	}

	if len(e.ErrResp.Errors) > 0 {
		parts := make([]string, 0, len(e.ErrResp.Errors))
		for _, fe := range e.ErrResp.Errors {
			switch {
			case fe.Field != "" && fe.Message != "":
				parts = append(parts, fe.Field+": "+fe.Message)
			case fe.Message != "":
				parts = append(parts, fe.Message)
			case fe.Field != "":
				parts = append(parts, fe.Field)
			}
		}
		if len(parts) > 0 {
			b.WriteString(" [")
			b.WriteString(strings.Join(parts, "; "))
			b.WriteString("]")
		}
	}
	if e.ErrResp.TraceID != nil && *e.ErrResp.TraceID != "" {
		fmt.Fprintf(&b, " (traceId %s)", *e.ErrResp.TraceID)
	}
	return b.String()
}

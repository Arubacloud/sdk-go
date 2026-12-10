package aruba

import (
	"strings"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/types"
)

func pstr(s string) *string { return &s }

func TestHTTPError_NoErrResp(t *testing.T) {
	e := &HTTPError{StatusCode: 500}
	if e.Error() != "HTTP 500" {
		t.Errorf("Error() = %q", e.Error())
	}
}

func TestHTTPError_TitleOnly(t *testing.T) {
	e := &HTTPError{
		StatusCode: 404,
		ErrResp:    &types.ErrorResponse{Title: pstr("Not Found")},
	}
	got := e.Error()
	if !strings.Contains(got, "404") || !strings.Contains(got, "Not Found") {
		t.Errorf("Error() = %q", got)
	}
}

func TestHTTPError_TitleAndDetail(t *testing.T) {
	e := &HTTPError{
		StatusCode: 422,
		ErrResp: &types.ErrorResponse{
			Title:  pstr("Unprocessable Entity"),
			Detail: pstr("name already taken"),
		},
	}
	got := e.Error()
	if !strings.Contains(got, "422") || !strings.Contains(got, "Unprocessable Entity") || !strings.Contains(got, "name already taken") {
		t.Errorf("Error() = %q", got)
	}
}

func TestHTTPError_NilTitle(t *testing.T) {
	e := &HTTPError{
		StatusCode: 403,
		ErrResp:    &types.ErrorResponse{},
	}
	if e.Error() != "HTTP 403" {
		t.Errorf("Error() = %q", e.Error())
	}
}

func TestHTTPError_FieldErrorsAndTraceID(t *testing.T) {
	e := &HTTPError{
		StatusCode: 400,
		ErrResp: &types.ErrorResponse{
			Title: pstr("Bad Request"),
			Errors: []types.ValidationError{
				{Field: "Name", Message: "length must be maximum 50"},
				{Message: "invalid request"},
			},
			TraceID: pstr("00-abc-01"),
		},
	}
	want := "HTTP 400: Bad Request [Name: length must be maximum 50; invalid request] (traceId 00-abc-01)"
	if got := e.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestHTTPError_TraceIDOnly(t *testing.T) {
	e := &HTTPError{
		StatusCode: 404,
		ErrResp:    &types.ErrorResponse{Title: pstr("Not Found"), TraceID: pstr("00-def-01")},
	}
	if got, want := e.Error(), "HTTP 404: Not Found (traceId 00-def-01)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestHTTPError_UnparsedBodyExcerpt(t *testing.T) {
	e := &HTTPError{StatusCode: 502, Body: []byte("  <html>Bad Gateway</html>\n")}
	if got, want := e.Error(), "HTTP 502: <html>Bad Gateway</html>"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}

	long := &HTTPError{StatusCode: 500, Body: []byte(strings.Repeat("x", maxErrorBodyExcerpt+100))}
	got := long.Error()
	if !strings.HasSuffix(got, "...") || len(got) != len("HTTP 500: ")+maxErrorBodyExcerpt+len("...") {
		t.Errorf("long body not truncated: len=%d", len(got))
	}
}

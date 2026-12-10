package aruba

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestErrorPredicates(t *testing.T) {
	notFound := &HTTPError{StatusCode: http.StatusNotFound}
	tests := []struct {
		name         string
		err          error
		wantStatus   int
		wantNotFound bool
		wantConflict bool
	}{
		{"nil", nil, 0, false, false},
		{"non-HTTP error", errors.New("dial tcp: connection refused"), 0, false, false},
		{"404", notFound, 404, true, false},
		{"wrapped 404", fmt.Errorf("getting server: %w", notFound), 404, true, false},
		{"doubly wrapped 404", fmt.Errorf("reconcile: %w", fmt.Errorf("get: %w", notFound)), 404, true, false},
		{"400", &HTTPError{StatusCode: http.StatusBadRequest}, 400, false, false},
		{"409", &HTTPError{StatusCode: http.StatusConflict}, 409, false, true},
		{"412", &HTTPError{StatusCode: http.StatusPreconditionFailed}, 412, false, true},
		{"wrapped 423", fmt.Errorf("delete: %w", &HTTPError{StatusCode: http.StatusLocked}), 423, false, true},
		{"500", &HTTPError{StatusCode: http.StatusInternalServerError}, 500, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StatusCode(tt.err); got != tt.wantStatus {
				t.Errorf("StatusCode = %d, want %d", got, tt.wantStatus)
			}
			if got := IsNotFound(tt.err); got != tt.wantNotFound {
				t.Errorf("IsNotFound = %v, want %v", got, tt.wantNotFound)
			}
			if got := IsConflict(tt.err); got != tt.wantConflict {
				t.Errorf("IsConflict = %v, want %v", got, tt.wantConflict)
			}
		})
	}
}

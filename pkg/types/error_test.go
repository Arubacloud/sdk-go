package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestErrorResponse_UnmarshalValidationErrorShapes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []ValidationError
	}{
		{
			name: "list of field/message",
			body: `{"title":"Bad Request","errors":[{"field":"Tag","message":"length must be at least 4"}]}`,
			want: []ValidationError{{Field: "Tag", Message: "length must be at least 4"}},
		},
		{
			name: "list of fieldName/errorMessage",
			body: `{"title":"Bad Request","errors":[{"fieldName":"Name","errorMessage":"length must be maximum 50"}]}`,
			want: []ValidationError{{Field: "Name", Message: "length must be maximum 50"}},
		},
		{
			name: "map of field to messages",
			body: `{"title":"One or more validation errors occurred.","errors":{"Zone":["is required"],"Name":["is required","is too long"]}}`,
			want: []ValidationError{
				{Field: "Name", Message: "is required"},
				{Field: "Name", Message: "is too long"},
				{Field: "Zone", Message: "is required"},
			},
		},
		{
			name: "no errors",
			body: `{"title":"Not Found"}`,
			want: nil,
		},
		{
			name: "null errors",
			body: `{"title":"Not Found","errors":null}`,
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var e ErrorResponse
			if err := json.Unmarshal([]byte(tt.body), &e); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if !reflect.DeepEqual(e.Errors, tt.want) {
				t.Errorf("Errors = %#v, want %#v", e.Errors, tt.want)
			}
			if e.Title == nil || *e.Title == "" {
				t.Errorf("Title not decoded: %#v", e.Title)
			}
			if _, ok := e.Extensions["errors"]; ok {
				t.Errorf("recognised errors must not be copied to Extensions")
			}
		})
	}
}

// A map-shaped "errors" member used to make the whole body fail to unmarshal, losing the
// title, detail and trace id too.
func TestErrorResponse_MapErrorsKeepsOtherFields(t *testing.T) {
	body := `{"title":"Bad Request","detail":"validation failed","traceId":"00-abc-01","errors":{"Name":["is required"]}}`
	var e ErrorResponse
	if err := json.Unmarshal([]byte(body), &e); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if e.Detail == nil || *e.Detail != "validation failed" {
		t.Errorf("Detail = %v", e.Detail)
	}
	if e.TraceID == nil || *e.TraceID != "00-abc-01" {
		t.Errorf("TraceID = %v", e.TraceID)
	}
}

func TestErrorResponse_UnknownErrorsShapeGoesToExtensions(t *testing.T) {
	body := `{"title":"Bad Request","errors":"something went wrong"}`
	var e ErrorResponse
	if err := json.Unmarshal([]byte(body), &e); err != nil {
		t.Fatalf("Unmarshal must not fail on an unknown errors shape: %v", err)
	}
	if e.Errors != nil {
		t.Errorf("Errors = %#v, want nil", e.Errors)
	}
	if got := e.Extensions["errors"]; got != "something went wrong" {
		t.Errorf(`Extensions["errors"] = %#v`, got)
	}
	if e.Title == nil || *e.Title != "Bad Request" {
		t.Errorf("Title = %v", e.Title)
	}
}

func TestValidationError_MarshalUsesFieldMessage(t *testing.T) {
	out, err := json.Marshal(ValidationError{Field: "Name", Message: "is required"})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"field":"Name","message":"is required"}` {
		t.Errorf("Marshal = %s", out)
	}
}

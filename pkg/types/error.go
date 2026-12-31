package types

import (
	"encoding/json"
	"sort"
)

// ValidationError is one field-level validation error (e.g. 400 payloads with an "errors" array).
//
// Depending on the API service, an element of the "errors" array uses either the
// {"field", "message"} or the {"fieldName", "errorMessage"} keys; both are accepted when
// unmarshalling. Marshalling always uses {"field", "message"}. Some services add a machine-readable
// code in "errorLabel" (e.g. "COMPUTE.FLAVOR.NOT_FOUND"), kept in Label.
type ValidationError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message,omitempty"`
	Label   string `json:"errorLabel,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler, accepting both the {"field", "message"} and the
// {"fieldName", "errorMessage"} key sets.
func (v *ValidationError) UnmarshalJSON(data []byte) error {
	var aux struct {
		Field        string `json:"field"`
		FieldName    string `json:"fieldName"`
		Message      string `json:"message"`
		ErrorMessage string `json:"errorMessage"`
		ErrorLabel   string `json:"errorLabel"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	v.Label = aux.ErrorLabel
	v.Field = aux.Field
	if v.Field == "" {
		v.Field = aux.FieldName
	}
	v.Message = aux.Message
	if v.Message == "" {
		v.Message = aux.ErrorMessage
	}
	return nil
}

// parseValidationErrors decodes the "errors" member of an error body, which the API returns
// either as a list of objects (see ValidationError) or, from some endpoints, as an
// ASP.NET-style map of field name to messages ({"Name": ["msg", ...]}). Map entries are
// returned sorted by field name. ok is false when the shape is not recognised.
func parseValidationErrors(raw json.RawMessage) (errs []ValidationError, ok bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, true
	}
	if err := json.Unmarshal(raw, &errs); err == nil {
		return errs, true
	}
	var byField map[string][]string
	if err := json.Unmarshal(raw, &byField); err != nil {
		return nil, false
	}
	fields := make([]string, 0, len(byField))
	for f := range byField {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	errs = make([]ValidationError, 0, len(byField))
	for _, f := range fields {
		for _, m := range byField[f] {
			errs = append(errs, ValidationError{Field: f, Message: m})
		}
	}
	return errs, true
}

// ErrorResponse represents API error bodies: RFC 7807-style fields, optional validation errors, trace id,
// and Extensions for any additional JSON properties.
//
// Examples:
//
//	// 400 validation
//	{
//	  "title": "One or more validation error occurred.",
//	  "status": 400,
//	  "errors": [{"field": "Tag", "message": "length must be at least 4"}]
//	}
//
//	// 404 Not Found
//	{
//	  "type": "https://tools.ietf.org/html/rfc9110#section-15.5.5",
//	  "title": "Not Found",
//	  "status": 404,
//	  "traceId": "00-86dd2c3651e19162ea8007a9c961c43a-a89dcb232bcfacd4-00"
//	}
type ErrorResponse struct {
	// Type A URI reference that identifies the problem type (nullable)
	Type *string `json:"type,omitempty"`

	// Title A short, human-readable summary of the problem type (nullable)
	Title *string `json:"title,omitempty"`

	// Status The HTTP status code (nullable)
	Status *int32 `json:"status,omitempty"`

	// Detail A human-readable explanation specific to this occurrence of the problem (nullable)
	Detail *string `json:"detail,omitempty"`

	// Instance A URI reference that identifies the specific occurrence of the problem (nullable)
	Instance *string `json:"instance,omitempty"`

	// Errors Field-level validation errors. The API returns them as a list of
	// {"field","message"} or {"fieldName","errorMessage"} objects, or as a map of field name to
	// messages; all shapes are normalised to this list (map entries sorted by field name).
	Errors []ValidationError `json:"errors,omitempty"`

	// TraceID Correlation id for support / logging (e.g. W3C trace context), JSON key "traceId"
	TraceID *string `json:"traceId,omitempty"`

	// Extensions holds JSON properties not mapped to the fields above (forward compatibility).
	Extensions map[string]interface{} `json:"-"`
}

// UnmarshalJSON implements json.Unmarshaler: typed fields plus unknown keys in Extensions.
func (e *ErrorResponse) UnmarshalJSON(data []byte) error {
	type Alias ErrorResponse
	// Errors is decoded separately: its shape varies between API services (see
	// parseValidationErrors) and an unexpected shape must not discard the whole body.
	aux := &struct {
		*Alias
		Errors json.RawMessage `json:"errors,omitempty"`
	}{
		Alias: (*Alias)(e),
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	errs, errsOK := parseValidationErrors(aux.Errors)
	e.Errors = errs

	e.Extensions = make(map[string]interface{})
	knownFields := map[string]bool{
		"type":     true,
		"title":    true,
		"status":   true,
		"detail":   true,
		"instance": true,
		"errors":   true,
		"traceId":  true,
	}

	for key, value := range raw {
		if !knownFields[key] {
			e.Extensions[key] = value
		}
	}
	if !errsOK {
		// Unrecognised "errors" shape: keep it available to callers instead of dropping it.
		e.Extensions["errors"] = raw["errors"]
	}

	return nil
}

// MarshalJSON implements json.Marshaler: merges Extensions into the output object.
func (e *ErrorResponse) MarshalJSON() ([]byte, error) {
	type Alias ErrorResponse
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(e),
	}

	data, err := json.Marshal(aux)
	if err != nil {
		return nil, err
	}

	if len(e.Extensions) == 0 {
		return data, nil
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	for key, value := range e.Extensions {
		result[key] = value
	}

	return json.Marshal(result)
}

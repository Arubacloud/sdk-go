package restclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

const redacted = "[REDACTED]"

// sensitiveKeyParts marks a JSON field as sensitive when its normalized name
// (lowercase, without '_' and '-') contains one of these parts.
var sensitiveKeyParts = []string{"password", "secret", "token", "passphrase", "privatekey", "apikey"}

// sensitiveKeys marks a JSON field as sensitive when its normalized name is
// exactly one of these: generic names the API uses for secret material
// (VPN pre-shared key, KMIP private key, kubeconfig content, cloud-init data).
var sensitiveKeys = map[string]bool{
	"psk":         true,
	"key":         true,
	"content":     true,
	"userdata":    true,
	"credentials": true,
}

// sensitiveHeaders are always redacted in logs (canonical header names).
var sensitiveHeaders = map[string]bool{
	"Authorization":       true,
	"Proxy-Authorization": true,
	"Cookie":              true,
	"Set-Cookie":          true,
	"X-Api-Key":           true,
	"X-Auth-Token":        true,
}

func normalizeKey(k string) string {
	k = strings.ToLower(k)
	k = strings.ReplaceAll(k, "_", "")
	return strings.ReplaceAll(k, "-", "")
}

func isSensitiveKey(k string) bool {
	n := normalizeKey(k)
	if sensitiveKeys[n] {
		return true
	}
	for _, part := range sensitiveKeyParts {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

func isSensitiveHeader(name string) bool {
	if sensitiveHeaders[http.CanonicalHeaderKey(name)] {
		return true
	}
	n := normalizeKey(name)
	return strings.Contains(n, "token") || strings.Contains(n, "secret") || strings.Contains(n, "apikey")
}

// redactBody returns a representation of a request or response body that is
// safe to log: string values of sensitive JSON fields are replaced with
// [REDACTED]. A body that is not valid JSON is not logged, only its size.
func redactBody(body []byte) string {
	if len(bytes.TrimSpace(body)) == 0 {
		return ""
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil || dec.More() {
		return fmt.Sprintf("<%d bytes, not JSON, omitted>", len(body))
	}
	out, err := json.Marshal(redactValue(v))
	if err != nil {
		return fmt.Sprintf("<%d bytes, omitted>", len(body))
	}
	return string(out)
}

func redactValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, isString := val.(string); isString && isSensitiveKey(k) {
				t[k] = redacted
				continue
			}
			t[k] = redactValue(val)
		}
		return t
	case []any:
		for i := range t {
			t[i] = redactValue(t[i])
		}
		return t
	default:
		return v
	}
}

// redactHeaders returns the headers in a deterministic, log-safe form.
func redactHeaders(h http.Header) string {
	names := make([]string, 0, len(h))
	for k := range h {
		names = append(names, k)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("map[")
	for i, k := range names {
		if i > 0 {
			b.WriteByte(' ')
		}
		v := strings.Join(h[k], ", ")
		if isSensitiveHeader(k) {
			v = redacted
		}
		fmt.Fprintf(&b, "%s:%s", k, v)
	}
	b.WriteByte(']')
	return b.String()
}

// redactHeaderMap is redactHeaders for caller-supplied header maps.
func redactHeaderMap(m map[string]string) string {
	h := make(http.Header, len(m))
	for k, v := range m {
		h[k] = []string{v}
	}
	return redactHeaders(h)
}

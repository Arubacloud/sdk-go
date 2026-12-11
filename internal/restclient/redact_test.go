package restclient

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Arubacloud/sdk-go/internal/impl/interceptor/standard"
)

func TestRedactBody(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		hidden   []string
		visible  []string
		expected string
	}{
		{
			name:    "cloud server password and user data",
			body:    `{"metadata":{"name":"cs-1"},"properties":{"password":"S3cr3t!","userData":"#cloud-config\npassword: x","flavorName":"CSO4A8"}}`,
			hidden:  []string{"S3cr3t!", "cloud-config"},
			visible: []string{`"name":"cs-1"`, `"flavorName":"CSO4A8"`, `"password":"[REDACTED]"`},
		},
		{
			name:    "vpn pre-shared key in nested object",
			body:    `{"properties":{"psk":{"secret":"my-psk"},"ikeSettings":{"lifetime":3600}}}`,
			hidden:  []string{"my-psk"},
			visible: []string{`"lifetime":3600`},
		},
		{
			name:   "arrays, snake case and token fields",
			body:   `{"values":[{"client_secret":"a"},{"access_token":"b"},{"privateKey":"c"},{"key":"d"},{"content":"e"}]}`,
			hidden: []string{`"a"`, `"b"`, `"c"`, `"d"`, `"e"`},
		},
		{
			name:    "non-string values of sensitive-looking keys are kept",
			body:    `{"passwordSet":true}`,
			visible: []string{`"passwordSet":true`},
		},
		{
			name:     "not JSON",
			body:     `password=hunter2`,
			hidden:   []string{"hunter2"},
			expected: "<16 bytes, not JSON, omitted>",
		},
		{
			name:     "empty",
			body:     "  ",
			expected: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := redactBody([]byte(tt.body))
			for _, h := range tt.hidden {
				if strings.Contains(got, h) {
					t.Errorf("redactBody() = %s, must not contain %q", got, h)
				}
			}
			for _, v := range tt.visible {
				if !strings.Contains(got, v) {
					t.Errorf("redactBody() = %s, want to contain %q", got, v)
				}
			}
			if tt.expected != "" || tt.body == "  " {
				if got != tt.expected {
					t.Errorf("redactBody() = %q, want %q", got, tt.expected)
				}
			}
		})
	}
}

func TestRedactHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("Authorization", "Bearer abc.def")
	h.Set("Cookie", "session=xyz")
	h.Set("X-Custom-Token", "tok")
	h.Set("Content-Type", "application/json")
	got := redactHeaders(h)
	for _, s := range []string{"abc.def", "xyz", "tok"} {
		if strings.Contains(got, s) {
			t.Errorf("redactHeaders() = %s, must not contain %q", got, s)
		}
	}
	if !strings.Contains(got, "Content-Type:application/json") {
		t.Errorf("redactHeaders() = %s, want Content-Type kept", got)
	}
}

type captureLogger struct {
	mu    sync.Mutex
	lines []string
}

func (l *captureLogger) add(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}
func (l *captureLogger) Debugf(format string, args ...interface{}) { l.add(format, args...) }
func (l *captureLogger) Infof(format string, args ...interface{})  { l.add(format, args...) }
func (l *captureLogger) Warnf(format string, args ...interface{})  { l.add(format, args...) }
func (l *captureLogger) Errorf(format string, args ...interface{}) { l.add(format, args...) }

func TestDoRequest_DoesNotLogSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "session=server-cookie")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"kubeconfig","content":"client-key-data: server-secret"}`))
	}))
	t.Cleanup(server.Close)

	log := &captureLogger{}
	c := NewClient(server.URL, http.DefaultClient, standard.NewInterceptor(), log)
	for _, call := range []func() (*http.Response, error){
		func() (*http.Response, error) {
			return c.DoRequest(context.Background(), http.MethodPost, "/x", strings.NewReader(`{"password":"request-secret"}`), nil, map[string]string{"X-Api-Key": "header-secret"})
		},
		func() (*http.Response, error) {
			return c.DoRequestAbs(context.Background(), http.MethodPost, server.URL+"/x", strings.NewReader(`{"password":"request-secret"}`), nil, nil)
		},
	} {
		resp, err := call()
		if err != nil {
			t.Fatalf("request error = %v", err)
		}
		_ = resp.Body.Close()
	}

	all := strings.Join(log.lines, "\n")
	for _, s := range []string{"request-secret", "header-secret", "server-secret", "server-cookie"} {
		if strings.Contains(all, s) {
			t.Errorf("logs contain %q:\n%s", s, all)
		}
	}
	if !strings.Contains(all, `"name":"kubeconfig"`) {
		t.Errorf("logs should keep non-sensitive fields:\n%s", all)
	}
}

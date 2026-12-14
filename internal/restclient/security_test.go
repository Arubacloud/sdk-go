package restclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Arubacloud/sdk-go/internal/impl/interceptor/standard"
	"github.com/Arubacloud/sdk-go/internal/impl/logger/noop"
)

func TestBuildPath_EscapesEachParameter(t *testing.T) {
	const tmpl = "/projects/%s/providers/Aruba.Compute/cloudServers/%s"
	tests := map[string]string{
		"cs-1":                       "/projects/p-1/providers/Aruba.Compute/cloudServers/cs-1",
		"cs-1?api-version=0.1&x=":    "/projects/p-1/providers/Aruba.Compute/cloudServers/cs-1%3Fapi-version=0.1&x=",
		"cs-1#frag":                  "/projects/p-1/providers/Aruba.Compute/cloudServers/cs-1%23frag",
		"other/providers/X/things/1": "/projects/p-1/providers/Aruba.Compute/cloudServers/other%2Fproviders%2FX%2Fthings%2F1",
	}
	for id, want := range tests {
		if got := BuildPath(tmpl, "p-1", id); got != want {
			t.Errorf("BuildPath(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestDoRequest_IDsCannotChangeTheRequest(t *testing.T) {
	var gotPath, gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.EscapedPath(), r.URL.RawQuery
	}))
	t.Cleanup(server.Close)
	c := NewClient(server.URL, http.DefaultClient, standard.NewInterceptor(), &noop.NoOpLogger{})

	path := BuildPath("/projects/%s/cloudServers/%s", "p-1", "cs-1?api-version=0.1&x=")
	resp, err := c.DoRequest(context.Background(), http.MethodGet, path, nil, map[string]string{"api-version": "1.0"}, nil)
	if err != nil {
		t.Fatalf("DoRequest() error = %v", err)
	}
	_ = resp.Body.Close()
	if gotQuery != "api-version=1.0" {
		t.Errorf("query = %q, want only the SDK api-version", gotQuery)
	}
	if gotPath != "/projects/p-1/cloudServers/cs-1%3Fapi-version=0.1&x=" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestDoRequest_RejectsEmptyAndDotSegments(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	t.Cleanup(server.Close)
	c := NewClient(server.URL, http.DefaultClient, standard.NewInterceptor(), &noop.NoOpLogger{})

	for _, id := range []string{"", ".", ".."} {
		path := BuildPath("/projects/%s/cloudServers/%s", "p-1", id)
		_, err := c.DoRequest(context.Background(), http.MethodDelete, path, nil, nil, nil)
		if !errors.Is(err, ErrInvalidPath) {
			t.Errorf("ID %q: error = %v, want ErrInvalidPath", id, err)
		}
	}
	_, err := c.DoRequest(context.Background(), http.MethodGet, BuildPath("/projects/%s/x/../../y", "p-1"), nil, nil, nil)
	if !errors.Is(err, ErrInvalidPath) {
		t.Errorf("dot segments: error = %v, want ErrInvalidPath", err)
	}
	if called {
		t.Error("no request must reach the server")
	}
}

func TestDoRequestAbs_RefusesForeignHosts(t *testing.T) {
	foreignCalled := false
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { foreignCalled = true }))
	t.Cleanup(foreign.Close)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(api.Close)
	c := NewClient(api.URL, http.DefaultClient, standard.NewInterceptor(), &noop.NoOpLogger{})

	for _, link := range []string{
		foreign.URL + "/projects?page=2",
		"//" + strings.TrimPrefix(foreign.URL, "http://") + "/projects?page=2",
		"https://" + strings.TrimPrefix(api.URL, "http://") + "/projects?page=2",
	} {
		_, err := c.DoRequestAbs(context.Background(), http.MethodGet, link, nil, nil, nil)
		if !errors.Is(err, ErrForeignURL) {
			t.Errorf("link %q: error = %v, want ErrForeignURL", link, err)
		}
	}
	if foreignCalled {
		t.Error("the foreign host must not be called")
	}

	for _, link := range []string{api.URL + "/projects?page=2", "/projects?page=2"} {
		resp, err := c.DoRequestAbs(context.Background(), http.MethodGet, link, nil, nil, nil)
		if err != nil {
			t.Fatalf("link %q: error = %v", link, err)
		}
		_ = resp.Body.Close()
	}
}

func TestDoRequest_RefusesOversizedResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chunk := make([]byte, 1<<20)
		for i := 0; i <= MaxResponseBodyBytes>>20; i++ {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	c := NewClient(server.URL, http.DefaultClient, standard.NewInterceptor(), &noop.NoOpLogger{})

	_, err := c.DoRequest(context.Background(), http.MethodGet, "/big", nil, nil, nil)
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Errorf("error = %v, want ErrResponseTooLarge", err)
	}
}

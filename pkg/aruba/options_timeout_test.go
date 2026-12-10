package aruba

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBuildHTTPClient_Timeout(t *testing.T) {
	t.Run("no timeout keeps the default client", func(t *testing.T) {
		c, err := buildHTTPClient(NewOptions())
		if err != nil {
			t.Fatal(err)
		}
		if c != http.DefaultClient {
			t.Errorf("expected http.DefaultClient")
		}
	})

	t.Run("timeout on the default client does not mutate it", func(t *testing.T) {
		c, err := buildHTTPClient(NewOptions().WithTimeout(30 * time.Second))
		if err != nil {
			t.Fatal(err)
		}
		if c == http.DefaultClient {
			t.Fatal("http.DefaultClient must not be returned when a timeout is set")
		}
		if c.Timeout != 30*time.Second {
			t.Errorf("Timeout = %s, want 30s", c.Timeout)
		}
		if http.DefaultClient.Timeout != 0 {
			t.Errorf("http.DefaultClient.Timeout was modified: %s", http.DefaultClient.Timeout)
		}
	})

	t.Run("timeout on a custom client applies to a copy", func(t *testing.T) {
		transport := &http.Transport{}
		custom := &http.Client{Transport: transport, Timeout: 5 * time.Second}
		c, err := buildHTTPClient(NewOptions().WithCustomHTTPClient(custom).WithTimeout(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if c == custom {
			t.Fatal("the caller's client must not be returned when a timeout is set")
		}
		if c.Timeout != time.Minute {
			t.Errorf("Timeout = %s, want 1m", c.Timeout)
		}
		if c.Transport != transport {
			t.Errorf("Transport of the custom client was not kept")
		}
		if custom.Timeout != 5*time.Second {
			t.Errorf("caller's client was modified: Timeout = %s", custom.Timeout)
		}
	})

	t.Run("custom client without timeout is used as is", func(t *testing.T) {
		custom := &http.Client{}
		c, err := buildHTTPClient(NewOptions().WithCustomHTTPClient(custom))
		if err != nil {
			t.Fatal(err)
		}
		if c != custom {
			t.Errorf("expected the caller's client")
		}
	})
}

func TestOptions_WithTimeout_DeepCopyAndValidate(t *testing.T) {
	o := DefaultOptions("id", "secret").WithTimeout(45 * time.Second)
	if cp := o.DeepCopy(); cp.requestTimeout != 45*time.Second {
		t.Errorf("DeepCopy().requestTimeout = %s, want 45s", cp.requestTimeout)
	}
	if err := o.validate(); err != nil {
		t.Errorf("validate() = %v, want nil", err)
	}

	err := DefaultOptions("id", "secret").WithTimeout(-time.Second).validate()
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Errorf("validate() = %v, want a timeout error", err)
	}
}

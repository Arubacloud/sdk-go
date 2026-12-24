package networkv2

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/Arubacloud/sdk-go/internal/testutil"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

type rec struct {
	method, path, version string
	body                  map[string]any
}

func recordingServer(t *testing.T, status int, resp string, got *rec) string {
	t.Helper()
	srv := testutil.NewMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.version = r.Method, r.URL.Path, r.URL.Query().Get("api-version")
		if b, _ := io.ReadAll(r.Body); len(b) > 0 {
			_ = json.Unmarshal(b, &got.body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, resp)
	})
	return srv.URL
}

func TestResourceClient_Paths(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		segments []string
		parent   []string
		wantColl string
	}{
		{"vpc", VPCSegments, []string{"p"}, "/projects/p/providers/Aruba.Network/vpcs"},
		{"subnet", SubnetSegments, []string{"p", "v"}, "/projects/p/providers/Aruba.Network/vpcs/v/subnets"},
		{"router", RouterSegments, []string{"p", "v"}, "/projects/p/providers/Aruba.Network/vpcs/v/routers"},
		{"igw", InternetGatewaySegments, []string{"p", "v", "r"}, "/projects/p/providers/Aruba.Network/vpcs/v/routers/r/internetGateways"},
		{"nic", NetworkInterfaceSegments, []string{"p"}, "/projects/p/providers/Aruba.Network/networkInterfaces"},
		{"sg", SecurityGroupSegments, []string{"p"}, "/projects/p/providers/Aruba.Network/securityGroups"},
		{"rule", SecurityRuleSegments, []string{"p", "g"}, "/projects/p/providers/Aruba.Network/securityGroups/g/securityRules"},
		{"eip", ElasticIPSegments, []string{"p"}, "/projects/p/providers/Aruba.Network/elasticIps"},
		{"peering", VPCPeeringSegments, []string{"p"}, "/projects/p/providers/Aruba.Network/vpcPeerings"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got rec
			url := recordingServer(t, http.StatusAccepted, `{"metadata":{"id":"x"}}`, &got)
			c := NewResourceClient[map[string]any, types.VPCV2Response, types.VPCV2ListResponse](testutil.NewClient(t, url), tc.name, tc.segments)

			if _, err := c.Create(ctx, tc.parent, map[string]any{"metadata": map[string]any{"name": "n"}}, nil); err != nil {
				t.Fatal(err)
			}
			if got.method != http.MethodPost || got.path != tc.wantColl || got.version != "2.0" {
				t.Errorf("Create: %s %s v=%s", got.method, got.path, got.version)
			}
			ids := append(append([]string{}, tc.parent...), "id1")
			if _, err := c.Get(ctx, ids, nil); err != nil {
				t.Fatal(err)
			}
			if got.method != http.MethodGet || got.path != tc.wantColl+"/id1" {
				t.Errorf("Get: %s %s", got.method, got.path)
			}
			if _, err := c.Update(ctx, ids, map[string]any{}, nil); err != nil {
				t.Fatal(err)
			}
			if got.method != http.MethodPut || got.path != tc.wantColl+"/id1" {
				t.Errorf("Update: %s %s", got.method, got.path)
			}
			if _, err := c.Delete(ctx, ids, nil); err != nil {
				t.Fatal(err)
			}
			if got.method != http.MethodDelete || got.path != tc.wantColl+"/id1" {
				t.Errorf("Delete: %s %s", got.method, got.path)
			}
		})
	}
}

func TestResourceClient_Validation(t *testing.T) {
	c := NewResourceClient[any, types.SubnetV2Response, types.SubnetV2ListResponse](testutil.NewClient(t, "http://unused.invalid"), "Subnet", SubnetSegments)
	ctx := context.Background()
	if _, err := c.List(ctx, []string{"p"}, nil); err == nil {
		t.Error("expected error for missing VPC ID")
	}
	if _, err := c.List(ctx, []string{"p", ""}, nil); err == nil {
		t.Error("expected error for empty VPC ID")
	}
	if _, err := c.Get(ctx, []string{"p", "v", ""}, nil); err == nil {
		t.Error("expected error for empty subnet ID")
	}
}

func TestResourceClient_APIVersionOverride(t *testing.T) {
	var got rec
	url := recordingServer(t, http.StatusOK, `{"total":0,"values":[]}`, &got)
	c := NewResourceClient[any, types.VPCV2Response, types.VPCV2ListResponse](testutil.NewClient(t, url), "VPC", VPCSegments)
	v := "2.1"
	resp, err := c.List(context.Background(), []string{"p"}, &types.RequestParameters{APIVersion: &v})
	if err != nil {
		t.Fatal(err)
	}
	if got.version != "2.1" || !resp.IsSuccess() {
		t.Errorf("version=%s status=%d", got.version, resp.StatusCode)
	}
}

func TestResourceClient_ErrorBody(t *testing.T) {
	var got rec
	url := recordingServer(t, http.StatusConflict, testutil.ErrorBodyJSON("Conflict", "router exists", 409), &got)
	c := NewResourceClient[any, types.RouterV2Response, types.RouterV2ListResponse](testutil.NewClient(t, url), "Router", RouterSegments)
	resp, err := c.Create(context.Background(), []string{"p", "v"}, map[string]any{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusConflict || resp.Error == nil {
		t.Errorf("status=%d error=%v", resp.StatusCode, resp.Error)
	}
}

func TestResourceClient_EscapesIDs(t *testing.T) {
	ctx := context.Background()
	var escapedPath, rawQuery string
	srv := testutil.NewMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		escapedPath, rawQuery = r.URL.EscapedPath(), r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"metadata":{"id":"x"}}`)
	})
	c := NewResourceClient[any, types.SubnetV2Response, types.SubnetV2ListResponse](testutil.NewClient(t, srv.URL), "Subnet", SubnetSegments)

	if _, err := c.Get(ctx, []string{"p/x", "v?y=1", "s#f"}, nil); err != nil {
		t.Fatal(err)
	}
	want := "/projects/p%2Fx/providers/Aruba.Network/vpcs/v%3Fy=1/subnets/s%23f"
	if escapedPath != want {
		t.Errorf("path = %q, want %q", escapedPath, want)
	}
	if rawQuery != "api-version=2.0" {
		t.Errorf("query = %q, want only api-version", rawQuery)
	}

	for _, id := range []string{".", ".."} {
		if _, err := c.Get(ctx, []string{"p", "v", id}, nil); err == nil {
			t.Errorf("expected error for subnet ID %q", id)
		}
	}
}

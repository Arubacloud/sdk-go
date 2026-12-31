package aruba

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/types"
)

const stepsNet = "/projects/p1/providers/Aruba.Network/networkInterfaces/"

func stepsServer(flavor string, nics ...string) *CloudServerV2 {
	cs := NewCloudServerV2().Named("web-01").Tagged("a").OfFlavor(CloudServerFlavor(flavor))
	for _, n := range nics {
		cs.WithNetworkInterfaces(URI(stepsNet + n))
	}
	return cs
}

func stepNICs(s *CloudServerV2) []string {
	var out []string
	for _, u := range s.NetworkInterfaceURIs() {
		out = append(out, u[len(stepsNet):])
	}
	return out
}

func TestCloudServerV2Steps(t *testing.T) {
	type step struct {
		flavor string
		nics   []string
	}
	cases := []struct {
		name             string
		current, desired *CloudServerV2
		want             []step
	}{
		{"nothing", stepsServer("CSO4A8", "a"), stepsServer("CSO4A8", "a"), nil},
		{"metadata only", stepsServer("CSO4A8", "a"), stepsServer("CSO4A8", "a").Named("web-02").Tagged("b"),
			[]step{{"CSO4A8", []string{"a"}}}},
		{"interface and flavor", stepsServer("CSO4A8", "a"), stepsServer("CSO8A16", "a", "b"),
			[]step{{"CSO4A8", []string{"a", "b"}}, {"CSO8A16", []string{"a", "b"}}}},
		{"two interfaces added", stepsServer("CSO4A8", "a"), stepsServer("CSO4A8", "a", "b", "c"),
			[]step{{"CSO4A8", []string{"a", "b"}}, {"CSO4A8", []string{"a", "b", "c"}}}},
		{"two interfaces removed", stepsServer("CSO4A8", "a", "b", "c"), stepsServer("CSO4A8", "b"),
			[]step{{"CSO4A8", []string{"b", "c"}}, {"CSO4A8", []string{"b"}}}},
		{"last interface replaced", stepsServer("CSO4A8", "a"), stepsServer("CSO4A8", "b"),
			[]step{{"CSO4A8", []string{"a", "b"}}, {"CSO4A8", []string{"b"}}}},
		{"inserted in position", stepsServer("CSO4A8", "b"), stepsServer("CSO4A8", "a", "b"),
			[]step{{"CSO4A8", []string{"a", "b"}}}},
		{"reordered", stepsServer("CSO4A8", "a", "b"), stepsServer("CSO4A8", "b", "a"),
			[]step{{"CSO4A8", []string{"b", "a"}}}},
		{"flavor not set keeps current", stepsServer("CSO4A8", "a"), NewCloudServerV2().Named("web-01").Tagged("a").
			WithNetworkInterfaces(URI(stepsNet+"a"), URI(stepsNet+"b")), []step{{"CSO4A8", []string{"a", "b"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got []step
			for _, s := range CloudServerV2Steps(tc.current, tc.desired) {
				got = append(got, step{string(s.Flavor()), stepNICs(s)})
				if s.Name() != tc.desired.Name() || !slices.Equal(s.Tags(), tc.desired.Tags()) {
					t.Errorf("step metadata %q %v, want the desired one", s.Name(), s.Tags())
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("steps = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i].flavor != tc.want[i].flavor || !slices.Equal(got[i].nics, tc.want[i].nics) {
					t.Fatalf("steps = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestCloudServerV2Steps_BillingPeriod(t *testing.T) {
	steps := CloudServerV2Steps(stepsServer("CSO4A8", "a").BilledBy("Hour"), stepsServer("CSO8A16", "a").BilledBy("Month"))
	if len(steps) != 2 || steps[0].Flavor() != "CSO8A16" || steps[0].BillingPeriod() != "Hour" ||
		steps[1].BillingPeriod() != "Month" {
		t.Fatalf("steps: %+v", steps)
	}
}

// With the one-change rule of the Compute API, a single Update with two changes fails and the
// step-by-step update applies them one per request.
func TestUpdateCloudServerV2InSteps(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	f.oneChange = true
	servers := c.FromComputeV2().CloudServers()
	cs := NewCloudServerV2().Named("web-01").InProject(URI("/projects/p1")).InRegion(RegionITBGBergamo).
		InZone(ZoneITBG1).OfFlavor("CSO4A8").BootingFrom(URI("/projects/p1/providers/Aruba.Storage/blockStorages/boot")).
		WithNetworkInterfaces(URI(stepsNet + "a"))
	if _, err := servers.Create(ctx, cs); err != nil {
		t.Fatal(err)
	}

	both, _ := servers.Get(ctx, URI(cs.URI()))
	both.OfFlavor("CSO8A16").WithNetworkInterfaces(URI(stepsNet + "b"))
	if _, err := servers.Update(ctx, both); !IsMultipleChanges(err) {
		t.Fatalf("one update with two changes: err = %v, want MULTIPLE_CHANGES", err)
	}

	current, _ := servers.Get(ctx, URI(cs.URI()))
	desired, _ := servers.Get(ctx, URI(cs.URI()))
	desired.Named("web-02").OfFlavor("CSO8A16").ReplaceNetworkInterfaces(URI(stepsNet+"b"), URI(stepsNet+"c"))
	f.requests = nil
	var seen []int
	got, err := UpdateCloudServerV2InSteps(ctx, servers, current, desired,
		func(done, total int, s *CloudServerV2) { seen = append(seen, done*10+total) }, WithRetries(1))
	if err != nil {
		t.Fatal(err)
	}
	// add b, remove a, add c (the server always keeps one interface), then the flavor
	if !slices.Equal(seen, []int{14, 24, 34, 44}) {
		t.Fatalf("onStep calls = %v", seen)
	}
	puts := 0
	for _, r := range f.requests {
		if r == "PUT "+cs.URI()+"?2.0" {
			puts++
		}
	}
	if puts != 4 || got.Flavor() != "CSO8A16" || !slices.Equal(stepNICs(got), []string{"b", "c"}) || got.Name() != "web-01" {
		// the fake keeps the name: only tags and properties change on PUT
		t.Fatalf("after: %d PUT, %q %v %q", puts, got.Flavor(), stepNICs(got), got.Name())
	}
	if md := f.bodies["PUT "+cs.URI()]["metadata"].(map[string]any); md["name"] != "web-02" {
		t.Fatalf("metadata not sent with the steps: %v", md)
	}

	// Nothing left to change: no request.
	f.requests = nil
	if _, err := UpdateCloudServerV2InSteps(ctx, servers, got, got, nil); err != nil || len(f.requests) != 0 {
		t.Fatalf("no change: err %v, requests %v", err, f.requests)
	}
}

// A failing step returns the server as left by the steps already applied.
func TestUpdateCloudServerV2InSteps_PartialFailure(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	servers := c.FromComputeV2().CloudServers()
	cs := NewCloudServerV2().Named("web-01").InProject(URI("/projects/p1")).InRegion(RegionITBGBergamo).
		InZone(ZoneITBG1).OfFlavor("CSO4A8").BootingFrom(URI("/projects/p1/providers/Aruba.Storage/blockStorages/boot")).
		WithNetworkInterfaces(URI(stepsNet + "a"))
	if _, err := servers.Create(ctx, cs); err != nil {
		t.Fatal(err)
	}
	current, _ := servers.Get(ctx, URI(cs.URI()))
	desired, _ := servers.Get(ctx, URI(cs.URI()))
	desired.OfFlavor("CSO8A16").WithNetworkInterfaces(URI(stepsNet + "b"))
	f.oneChange = true
	got, err := UpdateCloudServerV2InSteps(ctx, servers, current, desired, func(done, _ int, _ *CloudServerV2) {
		if done == 1 {
			f.mu.Lock()
			delete(f.items, cs.URI()) // the flavor step answers 404
			f.mu.Unlock()
		}
	}, WithRetries(1))
	if err == nil || !IsNotFound(err) {
		t.Fatalf("err = %v, want 404", err)
	}
	if got.Flavor() != "CSO4A8" || !slices.Equal(stepNICs(got), []string{"a", "b"}) {
		t.Fatalf("partial result: %q %v", got.Flavor(), stepNICs(got))
	}
}

func TestIsMultipleChanges(t *testing.T) {
	var resp types.ErrorResponse
	body := `{"status":400,"errors":[{"errorLabel":"COMPUTE.CLOUD_SERVER.MULTIPLE_CHANGES","errorMessage":"x","field":"properties"}]}`
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Errors[0].Label != "COMPUTE.CLOUD_SERVER.MULTIPLE_CHANGES" || resp.Errors[0].Message != "x" {
		t.Fatalf("parsed: %+v", resp.Errors)
	}
	err := error(&HTTPError{StatusCode: 400, ErrResp: &resp})
	if !IsMultipleChanges(err) || !IsMultipleChanges(errors.Join(errors.New("wrap"), err)) || !HasErrorLabel(err, "COMPUTE.CLOUD_SERVER.MULTIPLE_CHANGES") {
		t.Fatal("MULTIPLE_CHANGES not recognised")
	}
	if HasErrorLabel(err, "CHANGES") || IsMultipleChanges(&HTTPError{StatusCode: 409, ErrResp: &resp}) || IsMultipleChanges(errors.New("x")) {
		t.Fatal("false positive")
	}
}

// cloudServerChanges counts the property changes of a Cloud Server PUT body against the stored
// resource: flavor, billing period and each interface added or removed.
func cloudServerChanges(stored, next map[string]any) int {
	n := 0
	if fl, _ := stored["flavor"].(map[string]any); fl["name"] != next["flavorName"] {
		n++
	}
	bp := func(p map[string]any) any { b, _ := p["billingPlan"].(map[string]any); return b["billingPeriod"] }
	if bp(stored) != bp(next) {
		n++
	}
	uris := func(p map[string]any) []string {
		var out []string
		l, _ := p["networkInterfaces"].([]any)
		for _, x := range l {
			out = append(out, x.(map[string]any)["uri"].(string))
		}
		return out
	}
	a, b := uris(stored), uris(next)
	for _, u := range a {
		if !slices.Contains(b, u) {
			n++
		}
	}
	for _, u := range b {
		if !slices.Contains(a, u) {
			n++
		}
	}
	if n == 0 && !slices.Equal(a, b) {
		n++
	}
	return n
}

package aruba

import (
	"context"
	"testing"
)

var _ Ref = (*KaaSV2)(nil)

func TestContainerV2_KaaS(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	const net = "/projects/p1/providers/Aruba.Network"
	const base = "/projects/p1/providers/Aruba.Container/kaas"

	k := NewKaaSV2().Named("k8s-prod").InProject(URI("/projects/p1")).Tagged("prod").
		WithSubnet(URI(net + "/vpcs/v1/subnets/lb")).
		WithNodeSubnet(URI(net + "/vpcs/v1/subnets/nodes")).
		WithSecurityGroup(URI(net + "/securityGroups/sg1")).
		WithPodCIDR("172.16.0.0/16").WithKubernetesVersion("1.33.2").
		WithNodePools(NewNodePool().Named("pool-1").WithCount(3).OfInstance("K2A4").InZone("ITBG-1")).
		BilledBy(BillingPeriodHour)
	if _, err := c.FromContainerV2().KaaS().Create(ctx, k); err != nil {
		t.Fatal(err)
	}
	if f.requests[0] != "POST "+base+"?2.0" {
		t.Fatalf("create request: %s", f.requests[0])
	}
	props := f.bodies["POST "+base]["properties"].(map[string]any)
	if _, ok := props["vpc"]; ok {
		t.Fatal("vpc must not be sent")
	}
	nw := props["network"].(map[string]any)
	for key, want := range map[string]string{"subnet": net + "/vpcs/v1/subnets/lb", "nodeCidr": net + "/vpcs/v1/subnets/nodes", "securityGroup": net + "/securityGroups/sg1"} {
		if got := nw[key].(map[string]any)["uri"]; got != want {
			t.Fatalf("network.%s = %v, want %s", key, got, want)
		}
	}
	if props["preset"] != false || props["podCidr"] != "172.16.0.0/16" {
		t.Fatalf("preset/podCidr: %v", props)
	}
	if k.ID() == "" || k.URI() != base+"/"+k.ID() {
		t.Fatalf("id/uri: %q %q", k.ID(), k.URI())
	}

	got, err := c.FromContainerV2().KaaS().Get(ctx, URI(k.URI()))
	if err != nil {
		t.Fatal(err)
	}
	if got.SubnetURI() != net+"/vpcs/v1/subnets/lb" || got.NodeSubnetURI() != net+"/vpcs/v1/subnets/nodes" ||
		got.SecurityGroupURI() != net+"/securityGroups/sg1" || len(got.NodePools()) != 1 {
		t.Fatalf("get: %+v", got.Raw())
	}

	got.WithHA(true).RetaggedAs("prod", "k8s")
	if _, err := c.FromContainerV2().KaaS().Update(ctx, got); err != nil {
		t.Fatal(err)
	}
	up := f.bodies["PUT "+k.URI()]["properties"].(map[string]any)
	for _, key := range []string{"network", "podCidr", "preset", "identity"} {
		if _, ok := up[key]; ok {
			t.Fatalf("update must not send %s: %v", key, up)
		}
	}
	if up["ha"] != true {
		t.Fatalf("update ha: %v", up)
	}

	f.items[k.URI()+"/download"] = map[string]any{"name": "kubeconfig", "content": "YXBpVmVyc2lvbjogdjE="}
	kc, err := c.FromContainerV2().KaaS().DownloadKubeconfig(ctx, k)
	if err != nil || string(kc) != "YXBpVmVyc2lvbjogdjE=" {
		t.Fatalf("kubeconfig: %v %q", err, kc)
	}
	if last := f.requests[len(f.requests)-1]; last != "GET "+k.URI()+"/download?2.0" {
		t.Fatalf("kubeconfig request: %s", last)
	}
	delete(f.items, k.URI()+"/download")

	l, err := c.FromContainerV2().KaaS().List(ctx, URI("/projects/p1"))
	if err != nil || len(l.Items()) != 1 {
		t.Fatalf("list: %v %v", err, l)
	}
	if err := c.FromContainerV2().KaaS().Delete(ctx, k); err != nil {
		t.Fatal(err)
	}
}

func TestContainerV2_KaaSRequiresReferences(t *testing.T) {
	_, c := newFakeNetworkV2(t)
	k := NewKaaSV2().Named("x").InProject(URI("/projects/p1")).WithSubnet(URI(""))
	if _, err := c.FromContainerV2().KaaS().Create(context.Background(), k); err == nil {
		t.Fatal("expected error for empty subnet reference")
	}
}

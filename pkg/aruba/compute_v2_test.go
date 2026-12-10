package aruba

import (
	"context"
	"testing"
)

var _ Ref = (*CloudServerV2)(nil)

func TestComputeV2_CloudServer(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	const net = "/projects/p1/providers/Aruba.Network"
	const base = "/projects/p1/providers/Aruba.Compute/cloudServers"
	const vol = "/projects/p1/providers/Aruba.Storage/blockStorages/boot"
	const kp = "/projects/p1/providers/Aruba.Compute/keyPairs/ops"

	cs := NewCloudServerV2().Named("web-01").InProject(URI("/projects/p1")).InRegion(RegionITBGBergamo).
		InZone(ZoneITBG1).OfFlavor("CSO4A8").BootingFrom(URI(vol)).UsingKeyPair(URI(kp)).
		WithUserData("I2Nsb3VkLWNvbmZpZw==").WithNetworkInterfaces(URI(net + "/networkInterfaces/nic1"))
	if _, err := c.FromComputeV2().CloudServers().Create(ctx, cs); err != nil {
		t.Fatal(err)
	}
	if f.requests[0] != "POST "+base+"?2.0" {
		t.Fatalf("create request: %s", f.requests[0])
	}
	props := f.bodies["POST "+base]["properties"].(map[string]any)
	for _, k := range []string{"vpc", "vpcPreset", "subnets", "securityGroups", "elasticIp"} {
		if _, ok := props[k]; ok {
			t.Errorf("%s must not be sent", k)
		}
	}
	nics := props["networkInterfaces"].([]any)
	if len(nics) != 1 || nics[0].(map[string]any)["uri"] != net+"/networkInterfaces/nic1" ||
		props["flavorName"] != "CSO4A8" || props["dataCenter"] != "ITBG-1" ||
		props["bootVolume"].(map[string]any)["uri"] != vol || props["keyPair"].(map[string]any)["uri"] != kp ||
		props["userData"] != "I2Nsb3VkLWNvbmZpZw==" {
		t.Fatalf("create body: %v", props)
	}
	if nics := cs.NetworkInterfaces(); cs.Flavor() != "CSO4A8" || len(nics) != 1 ||
		*nics[0].VPC.URI != net+"/vpcs/v1" || *nics[0].PrivateIP != "10.20.60.10" {
		t.Fatalf("derived: %q %+v", cs.Flavor(), nics)
	}

	got, err := c.FromComputeV2().CloudServers().Get(ctx, URI(cs.URI()))
	if err != nil {
		t.Fatal(err)
	}
	if got.BootVolumeURI() != vol || got.KeyPairURI() != kp || got.Zone() != ZoneITBG1 ||
		len(got.NetworkInterfaceURIs()) != 1 || got.UserData() != "" {
		t.Fatalf("get: %+v", got.Raw())
	}

	got.OfFlavor("CSO8A16").ReplaceNetworkInterfaces(URI(net+"/networkInterfaces/nic1"), URI(net+"/networkInterfaces/nic2"))
	if _, err := c.FromComputeV2().CloudServers().Update(ctx, got); err != nil {
		t.Fatal(err)
	}
	up := f.bodies["PUT "+cs.URI()]["properties"].(map[string]any)
	if up["flavorName"] != "CSO8A16" || len(up["networkInterfaces"].([]any)) != 2 ||
		up["bootVolume"].(map[string]any)["uri"] != vol || up["dataCenter"] != "ITBG-1" {
		t.Fatalf("update body: %v", up)
	}
	// The second interface sits in another VPC of the same project: VPC and
	// address are reported per interface.
	if nics := got.NetworkInterfaces(); got.Flavor() != "CSO8A16" || len(got.NetworkInterfaceURIs()) != 2 ||
		len(nics) != 2 || *nics[1].VPC.URI != net+"/vpcs/v2" || *nics[1].PrivateIP != "10.21.60.10" {
		t.Fatalf("after update: %q %v %+v", got.Flavor(), got.NetworkInterfaceURIs(), nics)
	}

	l, err := c.FromComputeV2().CloudServers().List(ctx, URI("/projects/p1"))
	if err != nil || len(l.Items()) != 1 {
		t.Fatalf("list: %v %v", err, l)
	}
	if err := c.FromComputeV2().CloudServers().Delete(ctx, cs); err != nil {
		t.Fatal(err)
	}
}

// Key pairs keep the 1.x types and send api-version=2.0.
func TestComputeV2_KeyPairsUseVersion2(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	kp, err := c.FromComputeV2().KeyPairs().Create(ctx, NewKeyPair().Named("ops").InProject(URI("/projects/p1")).
		WithPublicKey("ssh-ed25519 AAAA ops"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.FromComputeV2().KeyPairs().Get(ctx, kp); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FromComputeV2().KeyPairs().List(ctx, URI("/projects/p1"), WithAPIVersion("2.1")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"POST /projects/p1/providers/Aruba.Compute/keyPairs?2.0",
		"GET " + kp.URI() + "?2.0",
		"GET /projects/p1/providers/Aruba.Compute/keyPairs?2.1",
	}
	got := f.requests[len(f.requests)-len(want):]
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d = %s, want %s", i, got[i], want[i])
		}
	}
}

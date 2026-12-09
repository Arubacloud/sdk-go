package aruba

import (
	"context"
	"testing"
)

var _ Ref = (*DBaaSV2)(nil)

func TestDatabaseV2_DBaaS(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	const net = "/projects/p1/providers/Aruba.Network"
	const base = "/projects/p1/providers/Aruba.Database/dbaas"

	d := NewDBaaSV2().Named("db-orders").InProject(URI("/projects/p1")).InZone(ZoneITBG1).
		OfEngine(DatabaseEngineMySQL80).OfFlavor("DBO2A4").SizedGB(50).
		WithSubnet(URI(net + "/vpcs/v1/subnets/db")).WithSecurityGroup(URI(net + "/securityGroups/sg1")).
		ExposedBy(URI(net + "/elasticIps/eip1"))
	if _, err := c.FromDatabaseV2().DBaaS().Create(ctx, d); err != nil {
		t.Fatal(err)
	}
	if f.requests[0] != "POST "+base+"?2.0" {
		t.Fatalf("create request: %s", f.requests[0])
	}
	nw := f.bodies["POST "+base]["properties"].(map[string]any)["networking"].(map[string]any)
	if _, ok := nw["vpcUri"]; ok {
		t.Fatal("vpcUri must not be sent")
	}
	nics := nw["networkInterfaces"].([]any)
	if nw["subnetUri"] != net+"/vpcs/v1/subnets/db" || nw["securityGroupUri"] != net+"/securityGroups/sg1" ||
		len(nics) != 1 || nics[0].(map[string]any)["elasticIpUri"] != net+"/elasticIps/eip1" {
		t.Fatalf("networking: %v", nw)
	}
	if d.VPCURI() != net+"/vpcs/v1" || d.PrivateIP() != "10.20.50.10" || len(d.NetworkInterfaces()) != 1 {
		t.Fatalf("derived: %q %q %v", d.VPCURI(), d.PrivateIP(), d.NetworkInterfaces())
	}

	got, err := c.FromDatabaseV2().DBaaS().Get(ctx, URI(d.URI()))
	if err != nil {
		t.Fatal(err)
	}
	if got.Engine() != DatabaseEngineMySQL80 || got.SubnetURI() != net+"/vpcs/v1/subnets/db" || len(got.ElasticIPURIs()) != 1 {
		t.Fatalf("get: %+v", got.Raw())
	}

	got.ReplaceElasticIPs().OfFlavor("DBO4A8")
	if _, err := c.FromDatabaseV2().DBaaS().Update(ctx, got); err != nil {
		t.Fatal(err)
	}
	up := f.bodies["PUT "+d.URI()]["properties"].(map[string]any)
	unw := up["networking"].(map[string]any)
	if unw["subnetUri"] != net+"/vpcs/v1/subnets/db" || len(unw["networkInterfaces"].([]any)) != 0 {
		t.Fatalf("update networking: %v", unw)
	}
	if up["flavor"].(map[string]any)["name"] != "DBO4A8" || up["dataCenter"] != "ITBG-1" {
		t.Fatalf("update flavor/dataCenter: %v", up)
	}
	if len(got.ElasticIPURIs()) != 0 {
		t.Fatalf("after update: %v", got.ElasticIPURIs())
	}

	l, err := c.FromDatabaseV2().DBaaS().List(ctx, URI("/projects/p1"))
	if err != nil || len(l.Items()) != 1 {
		t.Fatalf("list: %v %v", err, l)
	}
	if err := c.FromDatabaseV2().DBaaS().Delete(ctx, d); err != nil {
		t.Fatal(err)
	}
}

// The child resources keep the 1.x types and send api-version=2.0.
func TestDatabaseV2_ChildrenUseVersion2(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	const net = "/projects/p1/providers/Aruba.Network"
	d, err := c.FromDatabaseV2().DBaaS().Create(ctx, NewDBaaSV2().Named("db").InProject(URI("/projects/p1")).
		InZone(ZoneITBG1).OfEngine(DatabaseEngineMySQL80).OfFlavor("DBO2A4").SizedGB(50).
		WithSubnet(URI(net+"/vpcs/v1/subnets/db")).WithSecurityGroup(URI(net+"/securityGroups/sg1")))
	if err != nil {
		t.Fatal(err)
	}
	dbv2 := c.FromDatabaseV2()
	if _, err := dbv2.Databases().Create(ctx, NewDatabase().InDBaaS(d).Named("orders")); err != nil {
		t.Fatalf("database: %v", err)
	}
	if _, err := dbv2.Users().Create(ctx, NewUser().InDBaaS(d).WithUsername("app").WithPassword("S3cret!pass")); err != nil {
		t.Fatalf("user: %v", err)
	}
	if _, err := dbv2.Databases().List(ctx, d); err != nil {
		t.Fatalf("list databases: %v", err)
	}
	if _, err := dbv2.Backups().List(ctx, URI("/projects/p1")); err != nil {
		t.Fatalf("list backups: %v", err)
	}
	if _, err := dbv2.Users().List(ctx, d, WithAPIVersion("2.1")); err != nil {
		t.Fatalf("list users: %v", err)
	}
	want := []string{
		"POST " + d.URI() + "/databases?2.0",
		"POST " + d.URI() + "/users?2.0",
		"GET " + d.URI() + "/databases?2.0",
		"GET /projects/p1/providers/Aruba.Database/backups?2.0",
		"GET " + d.URI() + "/users?2.1",
	}
	got := f.requests[len(f.requests)-len(want):]
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d = %s, want %s", i, got[i], want[i])
		}
	}
}

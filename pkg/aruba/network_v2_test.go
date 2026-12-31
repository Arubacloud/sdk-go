package aruba

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/Arubacloud/sdk-go/internal/testutil"
)

var (
	_ Ref = (*VPCV2)(nil)
	_ Ref = (*SubnetV2)(nil)
	_ Ref = (*RouterV2)(nil)
	_ Ref = (*InternetGatewayV2)(nil)
	_ Ref = (*NetworkInterfaceV2)(nil)
	_ Ref = (*SecurityGroupV2)(nil)
	_ Ref = (*SecurityRuleV2)(nil)
	_ Ref = (*ElasticIPV2)(nil)
	_ Ref = (*VPCPeeringV2)(nil)
)

// fakeNetworkV2 is an in-memory Network V2 server: POST stores the body with
// a generated id/uri and answers 202 Active (EIP: InUse/NotUsed), GET reads,
// PUT replaces properties and tags, DELETE removes.
type fakeNetworkV2 struct {
	mu       sync.Mutex
	seq      int
	items    map[string]map[string]any // uri -> resource
	requests []string                  // "METHOD path?api-version"
	bodies   map[string]map[string]any // "METHOD path" -> last body
	// oneChange makes a Cloud Server PUT that changes more than one property fail with
	// 400 MULTIPLE_CHANGES, as the Compute API does.
	oneChange bool
}

func newFakeNetworkV2(t *testing.T) (*fakeNetworkV2, Client) {
	t.Helper()
	f := &fakeNetworkV2{items: map[string]map[string]any{}, bodies: map[string]map[string]any{}}
	srv := testutil.NewMockServer(t, f.handle)
	c, err := NewClient(NewOptions().WithBaseURL(srv.URL).WithToken("test-token").WithNoLogs())
	if err != nil {
		t.Fatal(err)
	}
	return f, c
}

func (f *fakeNetworkV2) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	f.requests = append(f.requests, r.Method+" "+r.URL.Path+"?"+r.URL.Query().Get("api-version"))
	var body map[string]any
	if b, _ := io.ReadAll(r.Body); len(b) > 0 {
		_ = json.Unmarshal(b, &body)
		var sent map[string]any // untouched copy of the request body
		_ = json.Unmarshal(b, &sent)
		f.bodies[r.Method+" "+r.URL.Path] = sent
	}
	path := r.URL.Path
	switch r.Method {
	case http.MethodPost:
		f.seq++
		id := fmt.Sprintf("id%02d", f.seq)
		uri := path + "/" + id
		md, _ := body["metadata"].(map[string]any)
		if md == nil { // 1.x child bodies (databases, users) have no metadata
			md = map[string]any{}
			body["metadata"] = md
		}
		md["id"], md["uri"] = id, uri
		state := "Active"
		if strings.HasSuffix(path, "/elasticIps") {
			state = "NotUsed"
			props := body["properties"].(map[string]any)
			props["address"] = "203.0.113.10"
			if props["association"] != nil {
				state = "InUse"
			}
		}
		if strings.HasSuffix(path, "/kaas") {
			kaasResponseShape(body["properties"].(map[string]any), nil)
		}
		if strings.HasSuffix(path, "/registries") {
			registryResponseShape(body["properties"].(map[string]any), nil)
		}
		if strings.HasSuffix(path, "/dbaas") {
			dbaasResponseShape(body["properties"].(map[string]any))
		}
		if strings.HasSuffix(path, "/cloudServers") {
			cloudServerResponseShape(body["properties"].(map[string]any))
		}
		body["status"] = map[string]any{"state": state}
		f.items[uri] = body
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(body)
	case http.MethodGet:
		if it, ok := f.items[path]; ok {
			_ = json.NewEncoder(w).Encode(it)
			return
		}
		var vals []any
		for uri, it := range f.items {
			if strings.HasPrefix(uri, path+"/") && !strings.Contains(strings.TrimPrefix(uri, path+"/"), "/") {
				vals = append(vals, it)
			}
		}
		if vals == nil && !strings.HasSuffix(path, "s") {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, testutil.ErrorBodyJSON("Not Found", "missing", 404))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"total": len(vals), "values": vals})
	case http.MethodPut:
		it, ok := f.items[path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		props := body["properties"].(map[string]any)
		if strings.Contains(path, "/kaas/") {
			kaasResponseShape(props, it["properties"].(map[string]any))
		}
		if strings.Contains(path, "/registries/") {
			registryResponseShape(props, it["properties"].(map[string]any))
		}
		if strings.Contains(path, "/dbaas/") {
			dbaasResponseShape(props)
		}
		if strings.Contains(path, "/cloudServers/") {
			if f.oneChange && cloudServerChanges(it["properties"].(map[string]any), props) > 1 {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"status":400,"title":"One or more validation errors occurred.","errors":[`+
					`{"errorLabel":"COMPUTE.CLOUD_SERVER.MULTIPLE_CHANGES","errorMessage":"Only one change at a time."}]}`)
				return
			}
			cloudServerResponseShape(props)
		}
		it["properties"] = props
		it["metadata"].(map[string]any)["tags"] = body["metadata"].(map[string]any)["tags"]
		_ = json.NewEncoder(w).Encode(it)
	case http.MethodDelete:
		delete(f.items, path)
		w.WriteHeader(http.StatusAccepted)
	}
}

func TestNetworkV2_EndToEnd(t *testing.T) {
	ctx := context.Background()
	f, c := newFakeNetworkV2(t)
	n := c.FromNetworkV2()
	project := URI("/projects/p1")
	const base = "/projects/p1/providers/Aruba.Network"

	vpc, err := n.VPCs().Create(ctx, NewVPCV2().Named("prod").Tagged("production").InProject(project).
		WithCIDR("10.20.0.0/16").WithSubnetPrefixLength(24, 28, 24))
	if err != nil {
		t.Fatalf("vpc: %v", err)
	}
	if vpc.URI() != base+"/vpcs/id01" || vpc.State() != "Active" || vpc.CIDR() != "10.20.0.0/16" {
		t.Fatalf("vpc = %s %s %s", vpc.URI(), vpc.State(), vpc.CIDR())
	}
	vb := f.bodies["POST "+base+"/vpcs"]
	if _, has := vb["metadata"].(map[string]any)["description"]; has {
		t.Error("V2 metadata must not carry description")
	}
	if bp := vb["properties"].(map[string]any)["billingPlan"].(map[string]any)["billingPeriod"]; bp != "Hour" {
		t.Errorf("default billingPeriod = %v", bp)
	}

	router, err := n.Routers().Create(ctx, NewRouterV2().Named("rtr-prod").InVPC(vpc))
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	if router.URI() != base+"/vpcs/id01/routers/id02" || router.Edition() != RouterEditionBasic {
		t.Fatalf("router = %s %s", router.URI(), router.Edition())
	}

	subnet, err := n.Subnets().Create(ctx, NewSubnetV2().Named("frontend").InVPC(vpc).
		WithCIDR("10.20.10.0/24").WithGatewayIP("10.20.10.1").
		WithDHCPRange("10.20.10.20", "10.20.10.240").WithDNSServers("10.20.0.10").RoutedBy(router))
	if err != nil {
		t.Fatalf("subnet: %v", err)
	}
	if subnet.RouterURI() != router.URI() || subnet.GatewayIP() != "10.20.10.1" || subnet.VPCID() != "id01" {
		t.Fatalf("subnet router=%s gw=%s vpc=%s", subnet.RouterURI(), subnet.GatewayIP(), subnet.VPCID())
	}

	igw, err := n.InternetGateways().Create(ctx, NewInternetGatewayV2().Named("igw-prod").InRouter(router).OnPlatformNetwork())
	if err != nil {
		t.Fatalf("igw: %v", err)
	}
	if igw.URI() != base+"/vpcs/id01/routers/id02/internetGateways/id04" || igw.ExternalNetworkKind() != ExternalNetworkKindPlatform {
		t.Fatalf("igw = %s", igw.URI())
	}

	sg, err := n.SecurityGroups().Create(ctx, NewSecurityGroupV2().Named("web").InProject(project))
	if err != nil {
		t.Fatalf("sg: %v", err)
	}
	rule, err := n.SecurityRules().Create(ctx, NewSecurityRuleV2().Named("https-pubblico").InSecurityGroup(sg).
		WithDirection(RuleDirectionIngress).WithProtocol(RuleProtocolTCP).WithPort(443).TargetingCIDR("0.0.0.0/0"))
	if err != nil {
		t.Fatalf("rule: %v", err)
	}
	if rule.URI() != base+"/securityGroups/id05/securityRules/id06" || rule.RemoteCIDR() != "0.0.0.0/0" || rule.IPVersion() != IPVersionIPv4 {
		t.Fatalf("rule = %s %s %s", rule.URI(), rule.RemoteCIDR(), rule.IPVersion())
	}
	if from, to, ok := rule.Ports(); !ok || from != 443 || to != 443 {
		t.Errorf("rule ports = %d-%d", from, to)
	}

	nic, err := n.NetworkInterfaces().Create(ctx, NewNetworkInterfaceV2().Named("web-01-eth0").InProject(project).
		OnSubnet(subnet).WithPrivateIP("10.20.10.15").WithSecurityGroups(sg))
	if err != nil {
		t.Fatalf("nic: %v", err)
	}
	if nic.SubnetURI() != subnet.URI() || len(nic.SecurityGroupURIs()) != 1 || !nic.IsPortSecurityEnabled() {
		t.Fatalf("nic = %s %v", nic.SubnetURI(), nic.SecurityGroupURIs())
	}

	eip, err := n.ElasticIPs().Create(ctx, NewElasticIPV2().Named("eip-web-01").InProject(project).
		ViaInternetGateway(igw).AssociatedWith(nic))
	if err != nil {
		t.Fatalf("eip: %v", err)
	}
	if eip.State() != "InUse" || eip.Address() != "203.0.113.10" || eip.AssociatedInterfaceURI() != nic.URI() {
		t.Fatalf("eip = %s %s %s", eip.State(), eip.Address(), eip.AssociatedInterfaceURI())
	}

	// Get by raw URI, then Update (disassociate) and tags-only VPC update.
	got, err := n.ElasticIPs().Get(ctx, URI(eip.URI()))
	if err != nil {
		t.Fatalf("eip get: %v", err)
	}
	if _, err := n.ElasticIPs().Update(ctx, got.Disassociated()); err != nil {
		t.Fatalf("eip update: %v", err)
	}
	if v, has := f.bodies["PUT "+eip.URI()]["properties"].(map[string]any)["association"]; !has || v != nil {
		t.Errorf("disassociated EIP must send association: null, got %v (present %v)", v, has)
	}
	// Tags-only update: association omitted (unchanged).
	got2, err := n.ElasticIPs().Get(ctx, URI(eip.URI()))
	if err != nil {
		t.Fatalf("eip get: %v", err)
	}
	if _, err := n.ElasticIPs().Update(ctx, got2.RetaggedAs("x")); err != nil {
		t.Fatalf("eip update: %v", err)
	}
	if _, has := f.bodies["PUT "+eip.URI()]["properties"].(map[string]any)["association"]; has {
		t.Error("tags-only update must omit association")
	}
	if _, err := n.VPCs().Update(ctx, vpc.RetaggedAs("prod", "v2")); err != nil {
		t.Fatalf("vpc update: %v", err)
	}
	if tags := vpc.Tags(); len(tags) != 2 || tags[1] != "v2" {
		t.Errorf("vpc tags = %v", tags)
	}

	// List children of the VPC and of the router.
	subs, err := n.Subnets().List(ctx, vpc)
	if err != nil || len(subs.Items()) != 1 || subs.Items()[0].Name() != "frontend" {
		t.Fatalf("subnets list = %v %v", subs, err)
	}
	igws, err := n.InternetGateways().List(ctx, URI(router.URI()))
	if err != nil || len(igws.Items()) != 1 || igws.Items()[0].URI() != igw.URI() {
		t.Fatalf("igw list err=%v", err)
	}

	peer, err := n.VPCPeerings().Create(ctx, NewVPCPeeringV2().Named("p").InProject(project).Between(vpc, URI(base+"/vpcs/other")))
	if err != nil || peer.VPC1URI() != vpc.URI() {
		t.Fatalf("peering = %v", err)
	}

	// Delete in reverse order; refresh after delete sees 404.
	for _, ref := range []Ref{eip, nic, rule, sg, igw, subnet, router, vpc} {
		if err := deleteV2(ctx, n, ref); err != nil {
			t.Fatalf("delete %s: %v", ref.URI(), err)
		}
	}
	if err := eip.WaitUntilGone(ctx, WithRetries(1)); err != nil {
		t.Errorf("WaitUntilGone: %v", err)
	}

	for _, r := range f.requests {
		if !strings.HasSuffix(r, "?2.0") && !strings.Contains(r, "/token") {
			t.Errorf("request without api-version=2.0: %s", r)
		}
	}
}

func deleteV2(ctx context.Context, n NetworkV2Client, ref Ref) error {
	switch ref.(type) {
	case *ElasticIPV2:
		return n.ElasticIPs().Delete(ctx, ref)
	case *NetworkInterfaceV2:
		return n.NetworkInterfaces().Delete(ctx, ref)
	case *SecurityRuleV2:
		return n.SecurityRules().Delete(ctx, ref)
	case *SecurityGroupV2:
		return n.SecurityGroups().Delete(ctx, ref)
	case *InternetGatewayV2:
		return n.InternetGateways().Delete(ctx, ref)
	case *SubnetV2:
		return n.Subnets().Delete(ctx, ref)
	case *RouterV2:
		return n.Routers().Delete(ctx, ref)
	case *VPCV2:
		return n.VPCs().Delete(ctx, ref)
	}
	return errors.New("unknown type")
}

func TestNetworkV2_SetterErrors(t *testing.T) {
	ctx := context.Background()
	_, c := newFakeNetworkV2(t)
	n := c.FromNetworkV2()

	if _, err := n.Subnets().Create(ctx, NewSubnetV2().Named("s").WithCIDR("10.0.0.0/24")); err == nil {
		t.Error("expected missing-parent error")
	}
	if _, err := n.Subnets().Create(ctx, NewSubnetV2().InVPC(URI("/projects/p1"))); err == nil {
		t.Error("expected unresolvable VPC error")
	}
	if NewSubnetV2().RoutedBy(NewRouterV2()).Err() == nil {
		t.Error("RoutedBy with an unsaved router must record an error")
	}
	r := NewSecurityRuleV2().WithPort(22).WithICMP(8, 0)
	if r.Err() == nil {
		t.Error("ports + icmp must conflict")
	}
	r = NewSecurityRuleV2().TargetingCIDR("0.0.0.0/0").TargetingSecurityGroup(URI("/projects/p/providers/Aruba.Network/securityGroups/g"))
	if r.Err() == nil {
		t.Error("cidr + security group must conflict")
	}
	if _, err := n.VPCs().Update(ctx, NewVPCV2().InProject(URI("/projects/p1"))); err == nil {
		t.Error("Update without ID must fail")
	}
	_, err := n.VPCs().Get(ctx, URI("/projects/p1/providers/Aruba.Network/vpcs/missing"))
	var he *HTTPError
	if !errors.As(err, &he) || he.StatusCode != http.StatusNotFound {
		t.Errorf("Get missing = %v", err)
	}
}

// kaasResponseShape turns a KaaS 2.0 request body into the response shape:
// node pool instance/dataCenter become objects, the VPC is derived from the
// load balancer subnet, network and podCidr are kept from prev on Update.
func kaasResponseShape(props, prev map[string]any) {
	if pools, ok := props["nodePools"].([]any); ok {
		for _, p := range pools {
			np := p.(map[string]any)
			np["instance"] = map[string]any{"name": np["instance"]}
			np["dataCenter"] = map[string]any{"code": np["dataCenter"]}
		}
	}
	if prev != nil {
		for _, k := range []string{"network", "vpc", "podcidr", "preset"} {
			props[k] = prev[k]
		}
		return
	}
	nw := props["network"].(map[string]any)
	sub := nw["subnet"].(map[string]any)["uri"].(string)
	props["vpc"] = map[string]any{"uri": sub[:strings.Index(sub, "/subnets/")]}
	nw["nodeCidr"].(map[string]any)["address"] = "10.20.64.0/22"
	props["podcidr"] = map[string]any{"address": props["podCidr"]}
	delete(props, "podCidr")
}

// registryResponseShape turns a Registry 2.0 request body into the response
// shape: the VPC is derived from the subnet, the create-only references are
// kept from prev on Update.
func registryResponseShape(props, prev map[string]any) {
	if prev != nil {
		for _, k := range []string{"subnet", "securityGroup", "blockStorage", "adminUser", "vpc"} {
			props[k] = prev[k]
		}
		return
	}
	if sn, ok := props["subnet"].(map[string]any); ok {
		uri := sn["uri"].(string)
		props["vpc"] = map[string]any{"uri": uri[:strings.Index(uri, "/subnets/")]}
	}
	props["networkInterface"] = map[string]any{"uri": "/projects/p1/providers/Aruba.Network/networkInterfaces/nic-reg", "privateIp": "10.20.40.21"}
}

// dbaasResponseShape turns a DBaaS 2.0 request body into the response shape:
// networking with references, derived VPC and one interface per entry.
func dbaasResponseShape(props map[string]any) {
	nw := props["networking"].(map[string]any)
	subnet := nw["subnetUri"].(string)
	var nics []any
	for i, x := range nw["networkInterfaces"].([]any) {
		nics = append(nics, map[string]any{"uri": fmt.Sprintf("/nic%d", i), "privateIp": fmt.Sprintf("10.20.50.%d", 10+i),
			"elasticIp": map[string]any{"uri": x.(map[string]any)["elasticIpUri"]}})
	}
	props["networking"] = map[string]any{"vpc": map[string]any{"uri": subnet[:strings.Index(subnet, "/subnets/")]},
		"subnet": map[string]any{"uri": subnet}, "securityGroup": map[string]any{"uri": nw["securityGroupUri"]}, "networkInterfaces": nics}
	props["engine"] = map[string]any{"id": props["engine"].(map[string]any)["id"], "type": "MySQL"}
	props["privateIpAddress"] = "10.20.50.10"
}

// cloudServerResponseShape turns a Cloud Server 2.0 request body into the
// response shape: flavor object, VPC, subnet and private IP derived for each
// interface (interface i in vpcs/v<i+1>), userData never returned.
func cloudServerResponseShape(props map[string]any) {
	props["flavor"] = map[string]any{"name": props["flavorName"]}
	delete(props, "flavorName")
	delete(props, "userData")
	nics, _ := props["networkInterfaces"].([]any)
	for i, n := range nics {
		m, _ := n.(map[string]any)
		vpc := fmt.Sprintf("/projects/p1/providers/Aruba.Network/vpcs/v%d", i+1)
		ip := fmt.Sprintf("10.2%d.60.10", i)
		m["vpc"] = map[string]any{"uri": vpc}
		m["subnet"] = map[string]any{"uri": vpc + "/subnets/s1"}
		m["privateIp"] = ip
		m["ips"] = []any{ip}
	}
}

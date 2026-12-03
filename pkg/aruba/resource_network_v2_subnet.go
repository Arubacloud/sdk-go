package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// SubnetV2 is a Network V2 subnet: a block of the VPC address space where
// Network Interfaces live. It is routed when it references the router of the
// VPC (RoutedBy); without it the subnet is isolated.
//
//	subnet := aruba.NewSubnetV2().Named("frontend").InVPC(vpc).
//		WithCIDR("10.20.10.0/24").WithGatewayIP("10.20.10.1").
//		WithDHCPRange("10.20.10.20", "10.20.10.240").WithDNSServers("10.20.0.10").
//		RoutedBy(router)
type SubnetV2 struct {
	networkV2Mixin

	cidr      string
	gateway   *types.SubnetV2GatewayCommon
	routerURI string
	dhcp      *types.SubnetV2DHCPCommon
	response  *types.SubnetV2Response
}

// NewSubnetV2 returns a fresh *SubnetV2.
func NewSubnetV2() *SubnetV2 { return &SubnetV2{} }

func (s *SubnetV2) Named(n string) *SubnetV2 { s.named(n); return s }

func (s *SubnetV2) Tagged(ts ...string) *SubnetV2 {
	for _, t := range ts {
		s.addTag(t)
	}
	return s
}

func (s *SubnetV2) Untagged(ts ...string) *SubnetV2 {
	for _, t := range ts {
		s.removeTag(t)
	}
	return s
}

func (s *SubnetV2) RetaggedAs(ts ...string) *SubnetV2 { s.replaceTags(ts...); return s }

// InVPC binds the subnet to its V2 VPC. Required before Create.
func (s *SubnetV2) InVPC(vpc Ref) *SubnetV2 { s.inParent("InVPC", vpc, "projects", "vpcs"); return s }

func (s *SubnetV2) InRegion(r Region) *SubnetV2 { s.inRegion(r); return s }

// WithCIDR sets the subnet block, inside the VPC address space. Immutable.
func (s *SubnetV2) WithCIDR(cidr string) *SubnetV2 { s.cidr = cidr; return s }

// WithAutoGateway lets the server pick the gateway IP. Immutable.
func (s *SubnetV2) WithAutoGateway() *SubnetV2 {
	s.gateway = &types.SubnetV2GatewayCommon{Mode: types.GatewayModeAuto}
	return s
}

// WithGatewayIP sets an explicit gateway IP. Immutable.
func (s *SubnetV2) WithGatewayIP(ip string) *SubnetV2 {
	s.gateway = &types.SubnetV2GatewayCommon{Mode: types.GatewayModeExplicit, IP: &ip}
	return s
}

// WithoutGateway creates an isolated subnet with no default gateway; it cannot
// be routed (RoutedBy is rejected with 409). Immutable.
func (s *SubnetV2) WithoutGateway() *SubnetV2 {
	s.gateway = &types.SubnetV2GatewayCommon{Mode: types.GatewayModeNone}
	return s
}

// RoutedBy connects the subnet to the router of the same VPC.
func (s *SubnetV2) RoutedBy(router Ref) *SubnetV2 {
	if uri, ok := s.refURI("RoutedBy", router); ok {
		s.routerURI = uri
	}
	return s
}

// NotRouted disconnects the subnet from the router (on Update).
func (s *SubnetV2) NotRouted() *SubnetV2 { s.routerURI = ""; return s }

func (s *SubnetV2) dhcpCfg() *types.SubnetV2DHCPCommon {
	if s.dhcp == nil {
		s.dhcp = &types.SubnetV2DHCPCommon{}
	}
	return s.dhcp
}

// WithDHCPRange appends a DHCP allocation range. Immutable.
func (s *SubnetV2) WithDHCPRange(start, end string) *SubnetV2 {
	d := s.dhcpCfg()
	d.AllocationRanges = append(d.AllocationRanges, types.SubnetV2AllocationRangeCommon{Start: start, End: end})
	return s
}

// WithDNSServers appends DNS servers announced by DHCP. Modifiable.
func (s *SubnetV2) WithDNSServers(ips ...string) *SubnetV2 {
	d := s.dhcpCfg()
	d.DNSServers = append(d.DNSServers, ips...)
	return s
}

// ReplaceDNSServers replaces the DNS servers.
func (s *SubnetV2) ReplaceDNSServers(ips ...string) *SubnetV2 {
	s.dhcpCfg().DNSServers = append([]string{}, ips...)
	return s
}

// WithHostRoute appends a host route announced by DHCP. Modifiable.
func (s *SubnetV2) WithHostRoute(destination, nextHop string) *SubnetV2 {
	d := s.dhcpCfg()
	d.HostRoutes = append(d.HostRoutes, types.SubnetV2HostRouteCommon{Destination: destination, NextHop: nextHop})
	return s
}

// WithoutHostRoutes clears the host routes.
func (s *SubnetV2) WithoutHostRoutes() *SubnetV2 { s.dhcpCfg().HostRoutes = nil; return s }

// SubnetID returns the subnet ID (satisfies withSubnetID).
func (s *SubnetV2) SubnetID() string { return s.ID() }

// VPCID returns the parent VPC ID.
func (s *SubnetV2) VPCID() string {
	if len(s.parentIDs) < 2 {
		return ""
	}
	return s.parentIDs[1]
}

func (s *SubnetV2) CIDR() string { return s.cidr }

// GatewayMode returns Auto, Explicit or None ("" when unset).
func (s *SubnetV2) GatewayMode() GatewayMode {
	if s.gateway == nil {
		return ""
	}
	return s.gateway.Mode
}

// GatewayIP returns the gateway IP, "" when none.
func (s *SubnetV2) GatewayIP() string {
	if s.gateway == nil {
		return ""
	}
	return strDeref(s.gateway.IP)
}

// RouterURI returns the URI of the connected router, "" when not routed.
func (s *SubnetV2) RouterURI() string { return s.routerURI }

// RouterInterfaceIP returns the IP of the router interface on the subnet once
// the connection is active.
func (s *SubnetV2) RouterInterfaceIP() string {
	if s.response == nil || s.response.Properties.RouterInterface == nil {
		return ""
	}
	return strDeref(s.response.Properties.RouterInterface.IP)
}

// DHCPRanges returns the allocation ranges as [start, end] pairs.
func (s *SubnetV2) DHCPRanges() [][2]string {
	if s.dhcp == nil {
		return nil
	}
	out := make([][2]string, 0, len(s.dhcp.AllocationRanges))
	for _, r := range s.dhcp.AllocationRanges {
		out = append(out, [2]string{r.Start, r.End})
	}
	return out
}

func (s *SubnetV2) DNSServers() []string {
	if s.dhcp == nil {
		return nil
	}
	return s.dhcp.DNSServers
}

// HostRoutes returns the host routes as [destination, nextHop] pairs.
func (s *SubnetV2) HostRoutes() [][2]string {
	if s.dhcp == nil {
		return nil
	}
	out := make([][2]string, 0, len(s.dhcp.HostRoutes))
	for _, r := range s.dhcp.HostRoutes {
		out = append(out, [2]string{r.Destination, r.NextHop})
	}
	return out
}

func (s *SubnetV2) Raw() *types.SubnetV2Response      { return s.response }
func (s *SubnetV2) RawJSON() []byte                   { return marshalRawJSON(s.response) }
func (s *SubnetV2) RawYAML() []byte                   { return marshalRawYAML(s.response) }
func (s *SubnetV2) RawRequest() types.SubnetV2Request { return s.toRequest() }

func (s *SubnetV2) toRequest() types.SubnetV2Request {
	props := types.SubnetV2PropertiesRequest{CIDR: s.cidr, Gateway: s.gateway, DHCP: s.dhcp}
	if s.routerURI != "" {
		r := refOf(s.routerURI)
		props.Router = &r
	}
	return types.SubnetV2Request{Metadata: s.toV2Metadata(), Properties: props}
}

func (s *SubnetV2) fromResponse(resp *types.SubnetV2Response) {
	if resp == nil {
		return
	}
	s.response = resp
	s.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	p := resp.Properties
	s.cidr = p.CIDR
	s.gateway = p.Gateway
	s.routerURI = refPtrURI(p.Router)
	s.dhcp = p.DHCP
}

// ---- Adapter ----

func newSubnetsV2Adapter(rest *restclient.Client) *networkV2Adapter[*SubnetV2, types.SubnetV2Request, types.SubnetV2Response, types.SubnetV2ListResponse] {
	return newNetworkV2Adapter[*SubnetV2, types.SubnetV2Request, types.SubnetV2Response, types.SubnetV2ListResponse](
		rest, "Subnet", "InVPC", networkv2.SubnetSegments,
		func() *SubnetV2 { return NewSubnetV2() },
		func(l *types.SubnetV2ListResponse) []types.SubnetV2Response { return l.Values },
	)
}

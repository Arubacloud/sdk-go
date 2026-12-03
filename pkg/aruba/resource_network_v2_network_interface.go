package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// NetworkInterfaceV2 is a virtual NIC in a Network V2 subnet; Security Groups
// and Elastic IPs attach to it, and a Cloud Server V2 references it by URI.
//
//	nic := aruba.NewNetworkInterfaceV2().Named("web-01-eth0").InProject(project).
//		OnSubnet(subnet).WithPrivateIP("10.20.10.15").WithSecurityGroups(sg)
//
// WithoutPortSecurity requires a dedicated RBAC permission (403 otherwise).
type NetworkInterfaceV2 struct {
	networkV2Mixin

	subnetURI    string
	privateIP    *string
	portSecurity *bool
	sgURIs       []string
	response     *types.NetworkInterfaceV2Response
}

// NewNetworkInterfaceV2 returns a fresh *NetworkInterfaceV2.
func NewNetworkInterfaceV2() *NetworkInterfaceV2 { return &NetworkInterfaceV2{} }

func (n *NetworkInterfaceV2) Named(name string) *NetworkInterfaceV2 { n.named(name); return n }

func (n *NetworkInterfaceV2) Tagged(ts ...string) *NetworkInterfaceV2 {
	for _, t := range ts {
		n.addTag(t)
	}
	return n
}

func (n *NetworkInterfaceV2) Untagged(ts ...string) *NetworkInterfaceV2 {
	for _, t := range ts {
		n.removeTag(t)
	}
	return n
}

func (n *NetworkInterfaceV2) RetaggedAs(ts ...string) *NetworkInterfaceV2 {
	n.replaceTags(ts...)
	return n
}

// InProject binds the interface to its project. Required before Create.
func (n *NetworkInterfaceV2) InProject(p Ref) *NetworkInterfaceV2 {
	n.inParent("InProject", p, "projects")
	return n
}

func (n *NetworkInterfaceV2) InRegion(r Region) *NetworkInterfaceV2 { n.inRegion(r); return n }

// WithPrivateIP sets the private IP (otherwise assigned by the server). Immutable.
func (n *NetworkInterfaceV2) WithPrivateIP(ip string) *NetworkInterfaceV2 {
	n.privateIP = &ip
	return n
}

// OnSubnet places the interface in a V2 subnet. Required, immutable.
func (n *NetworkInterfaceV2) OnSubnet(subnet Ref) *NetworkInterfaceV2 {
	if uri, ok := n.refURI("OnSubnet", subnet); ok {
		n.subnetURI = uri
	}
	return n
}

// WithSecurityGroups appends V2 Security Groups. Repeated calls append.
func (n *NetworkInterfaceV2) WithSecurityGroups(sgs ...Ref) *NetworkInterfaceV2 {
	for _, sg := range sgs {
		if uri, ok := n.refURI("WithSecurityGroups", sg); ok {
			n.sgURIs = append(n.sgURIs, uri)
		}
	}
	return n
}

// ReplaceSecurityGroups replaces the whole list.
func (n *NetworkInterfaceV2) ReplaceSecurityGroups(sgs ...Ref) *NetworkInterfaceV2 {
	n.sgURIs = nil
	return n.WithSecurityGroups(sgs...)
}

// WithoutSecurityGroups clears the list.
func (n *NetworkInterfaceV2) WithoutSecurityGroups() *NetworkInterfaceV2 { n.sgURIs = nil; return n }

// WithPortSecurity enables port security (Security Groups and anti-spoofing).
func (n *NetworkInterfaceV2) WithPortSecurity() *NetworkInterfaceV2 {
	t := true
	n.portSecurity = &t
	return n
}

// WithoutPortSecurity disables port security (appliances). Needs a dedicated
// RBAC permission.
func (n *NetworkInterfaceV2) WithoutPortSecurity() *NetworkInterfaceV2 {
	f := false
	n.portSecurity = &f
	return n
}

// NetworkInterfaceID returns the interface ID.
func (n *NetworkInterfaceV2) NetworkInterfaceID() string { return n.ID() }

func (n *NetworkInterfaceV2) SubnetURI() string { return n.subnetURI }
func (n *NetworkInterfaceV2) PrivateIP() string { return strDeref(n.privateIP) }

// IsPortSecurityEnabled reports port security; true when not set (server default).
func (n *NetworkInterfaceV2) IsPortSecurityEnabled() bool {
	return n.portSecurity == nil || *n.portSecurity
}

func (n *NetworkInterfaceV2) SecurityGroupURIs() []string { return n.sgURIs }

func (n *NetworkInterfaceV2) Raw() *types.NetworkInterfaceV2Response { return n.response }
func (n *NetworkInterfaceV2) RawJSON() []byte                        { return marshalRawJSON(n.response) }
func (n *NetworkInterfaceV2) RawYAML() []byte                        { return marshalRawYAML(n.response) }
func (n *NetworkInterfaceV2) RawRequest() types.NetworkInterfaceV2Request {
	return n.toRequest()
}

func (n *NetworkInterfaceV2) toRequest() types.NetworkInterfaceV2Request {
	props := types.NetworkInterfaceV2PropertiesRequest{
		Subnet:       refOf(n.subnetURI),
		PrivateIP:    n.privateIP,
		PortSecurity: n.portSecurity,
	}
	for _, u := range n.sgURIs {
		props.SecurityGroups = append(props.SecurityGroups, refOf(u))
	}
	return types.NetworkInterfaceV2Request{Metadata: n.toV2Metadata(), Properties: props}
}

func (n *NetworkInterfaceV2) fromResponse(resp *types.NetworkInterfaceV2Response) {
	if resp == nil {
		return
	}
	n.response = resp
	n.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	p := resp.Properties
	n.subnetURI = refPtrURI(p.Subnet)
	n.privateIP = p.PrivateIP
	n.portSecurity = p.PortSecurity
	n.sgURIs = nil
	for _, sg := range p.SecurityGroups {
		n.sgURIs = append(n.sgURIs, sg.URI)
	}
}

// ---- Adapter ----

func newNetworkInterfacesV2Adapter(rest *restclient.Client) *networkV2Adapter[*NetworkInterfaceV2, types.NetworkInterfaceV2Request, types.NetworkInterfaceV2Response, types.NetworkInterfaceV2ListResponse] {
	return newNetworkV2Adapter[*NetworkInterfaceV2, types.NetworkInterfaceV2Request, types.NetworkInterfaceV2Response, types.NetworkInterfaceV2ListResponse](
		rest, "NetworkInterface", "InProject", networkv2.NetworkInterfaceSegments,
		func() *NetworkInterfaceV2 { return NewNetworkInterfaceV2() },
		func(l *types.NetworkInterfaceV2ListResponse) []types.NetworkInterfaceV2Response { return l.Values },
	)
}

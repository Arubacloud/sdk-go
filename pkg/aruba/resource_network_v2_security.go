package aruba

import (
	"fmt"

	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper: Security Group ----

// SecurityGroupV2 is a project-level set of allow rules applied to Network
// Interfaces. In V2 it is not tied to a VPC. Rules are a separate immutable
// sub-collection (SecurityRuleV2).
type SecurityGroupV2 struct {
	networkV2Mixin

	response *types.SecurityGroupV2Response
}

// NewSecurityGroupV2 returns a fresh *SecurityGroupV2.
func NewSecurityGroupV2() *SecurityGroupV2 { return &SecurityGroupV2{} }

func (g *SecurityGroupV2) Named(n string) *SecurityGroupV2 { g.named(n); return g }

func (g *SecurityGroupV2) Tagged(ts ...string) *SecurityGroupV2 {
	for _, t := range ts {
		g.addTag(t)
	}
	return g
}

func (g *SecurityGroupV2) Untagged(ts ...string) *SecurityGroupV2 {
	for _, t := range ts {
		g.removeTag(t)
	}
	return g
}

func (g *SecurityGroupV2) RetaggedAs(ts ...string) *SecurityGroupV2 { g.replaceTags(ts...); return g }

// InProject binds the group to its project. Required before Create.
func (g *SecurityGroupV2) InProject(p Ref) *SecurityGroupV2 {
	g.inParent("InProject", p, "projects")
	return g
}

func (g *SecurityGroupV2) InRegion(r Region) *SecurityGroupV2 { g.inRegion(r); return g }

// SecurityGroupID returns the group ID (satisfies withSecurityGroupID).
func (g *SecurityGroupV2) SecurityGroupID() string { return g.ID() }

// IsStateful reports the stateful flag returned by the server (read-only).
func (g *SecurityGroupV2) IsStateful() bool {
	return g.response != nil && g.response.Properties.Stateful != nil && *g.response.Properties.Stateful
}

func (g *SecurityGroupV2) Raw() *types.SecurityGroupV2Response      { return g.response }
func (g *SecurityGroupV2) RawJSON() []byte                          { return marshalRawJSON(g.response) }
func (g *SecurityGroupV2) RawYAML() []byte                          { return marshalRawYAML(g.response) }
func (g *SecurityGroupV2) RawRequest() types.SecurityGroupV2Request { return g.toRequest() }

func (g *SecurityGroupV2) toRequest() types.SecurityGroupV2Request {
	return types.SecurityGroupV2Request{Metadata: g.toV2Metadata()}
}

func (g *SecurityGroupV2) fromResponse(resp *types.SecurityGroupV2Response) {
	if resp == nil {
		return
	}
	g.response = resp
	g.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
}

// ---- Wrapper: Security Rule ----

// SecurityRuleV2 is an immutable allow rule of a V2 Security Group: it is
// created or deleted, never updated.
//
//	rule := aruba.NewSecurityRuleV2().Named("https-pubblico").InSecurityGroup(sg).
//		WithDirection(aruba.RuleDirectionIngress).WithProtocol(aruba.RuleProtocolTCP).
//		WithPort(443).TargetingCIDR("0.0.0.0/0")
type SecurityRuleV2 struct {
	networkV2Mixin

	props    types.SecurityRuleV2PropertiesCommon
	response *types.SecurityRuleV2Response
}

// NewSecurityRuleV2 returns a fresh *SecurityRuleV2 (IPv4).
func NewSecurityRuleV2() *SecurityRuleV2 {
	return &SecurityRuleV2{props: types.SecurityRuleV2PropertiesCommon{IPVersion: types.IPVersionIPv4}}
}

func (r *SecurityRuleV2) Named(n string) *SecurityRuleV2 { r.named(n); return r }

func (r *SecurityRuleV2) Tagged(ts ...string) *SecurityRuleV2 {
	for _, t := range ts {
		r.addTag(t)
	}
	return r
}

// InSecurityGroup binds the rule to its V2 Security Group. Required before Create.
func (r *SecurityRuleV2) InSecurityGroup(sg Ref) *SecurityRuleV2 {
	r.inParent("InSecurityGroup", sg, "projects", "securityGroups")
	return r
}

func (r *SecurityRuleV2) InRegion(reg Region) *SecurityRuleV2 { r.inRegion(reg); return r }

func (r *SecurityRuleV2) WithDirection(d RuleDirection) *SecurityRuleV2 {
	r.props.Direction = d
	return r
}
func (r *SecurityRuleV2) WithIPVersion(v IPVersion) *SecurityRuleV2   { r.props.IPVersion = v; return r }
func (r *SecurityRuleV2) WithProtocol(p RuleProtocol) *SecurityRuleV2 { r.props.Protocol = p; return r }

// WithPorts sets a port range (TCP/UDP). Mutually exclusive with WithICMP.
func (r *SecurityRuleV2) WithPorts(from, to int) *SecurityRuleV2 {
	if r.props.ICMP != nil {
		r.addErr(fmt.Errorf("WithPorts: rule already has ICMP settings"))
		return r
	}
	r.props.Ports = &types.PortRangeCommon{From: int32(from), To: int32(to)}
	return r
}

// WithPort sets a single port (TCP/UDP).
func (r *SecurityRuleV2) WithPort(p int) *SecurityRuleV2 { return r.WithPorts(p, p) }

// WithICMP sets ICMP type and code (negative values are omitted). Mutually
// exclusive with WithPorts.
func (r *SecurityRuleV2) WithICMP(icmpType, icmpCode int) *SecurityRuleV2 {
	if r.props.Ports != nil {
		r.addErr(fmt.Errorf("WithICMP: rule already has a port range"))
		return r
	}
	ic := &types.ICMPCommon{}
	if icmpType >= 0 {
		t := int32(icmpType)
		ic.Type = &t
	}
	if icmpCode >= 0 {
		c := int32(icmpCode)
		ic.Code = &c
	}
	r.props.ICMP = ic
	return r
}

// TargetingCIDR sets the remote side to a CIDR. Mutually exclusive with TargetingSecurityGroup.
func (r *SecurityRuleV2) TargetingCIDR(cidr string) *SecurityRuleV2 {
	if r.props.Remote != nil && r.props.Remote.SecurityGroup != nil {
		r.addErr(fmt.Errorf("TargetingCIDR: rule already targets a security group"))
		return r
	}
	r.props.Remote = &types.SecurityRuleV2RemoteCommon{CIDR: &cidr}
	return r
}

// TargetingSecurityGroup sets the remote side to a V2 Security Group.
func (r *SecurityRuleV2) TargetingSecurityGroup(sg Ref) *SecurityRuleV2 {
	if r.props.Remote != nil && r.props.Remote.CIDR != nil {
		r.addErr(fmt.Errorf("TargetingSecurityGroup: rule already targets a CIDR"))
		return r
	}
	if uri, ok := r.refURI("TargetingSecurityGroup", sg); ok {
		ref := refOf(uri)
		r.props.Remote = &types.SecurityRuleV2RemoteCommon{SecurityGroup: &ref}
	}
	return r
}

// SecurityRuleID returns the rule ID.
func (r *SecurityRuleV2) SecurityRuleID() string { return r.ID() }

// SecurityGroupID returns the parent group ID.
func (r *SecurityRuleV2) SecurityGroupID() string {
	if len(r.parentIDs) < 2 {
		return ""
	}
	return r.parentIDs[1]
}

func (r *SecurityRuleV2) Direction() RuleDirection { return r.props.Direction }
func (r *SecurityRuleV2) IPVersion() IPVersion     { return r.props.IPVersion }
func (r *SecurityRuleV2) Protocol() RuleProtocol   { return r.props.Protocol }

// Ports returns the port range; ok is false when not set.
func (r *SecurityRuleV2) Ports() (from, to int, ok bool) {
	if r.props.Ports == nil {
		return 0, 0, false
	}
	return int(r.props.Ports.From), int(r.props.Ports.To), true
}

// ICMP returns type and code (-1 when unset); ok is false when not an ICMP rule.
func (r *SecurityRuleV2) ICMP() (icmpType, icmpCode int, ok bool) {
	if r.props.ICMP == nil {
		return 0, 0, false
	}
	icmpType, icmpCode = -1, -1
	if r.props.ICMP.Type != nil {
		icmpType = int(*r.props.ICMP.Type)
	}
	if r.props.ICMP.Code != nil {
		icmpCode = int(*r.props.ICMP.Code)
	}
	return icmpType, icmpCode, true
}

// RemoteCIDR returns the remote CIDR, "" when the remote is a group.
func (r *SecurityRuleV2) RemoteCIDR() string {
	if r.props.Remote == nil {
		return ""
	}
	return strDeref(r.props.Remote.CIDR)
}

// RemoteSecurityGroupURI returns the remote group URI, "" when the remote is a CIDR.
func (r *SecurityRuleV2) RemoteSecurityGroupURI() string {
	if r.props.Remote == nil {
		return ""
	}
	return refPtrURI(r.props.Remote.SecurityGroup)
}

func (r *SecurityRuleV2) Raw() *types.SecurityRuleV2Response      { return r.response }
func (r *SecurityRuleV2) RawJSON() []byte                         { return marshalRawJSON(r.response) }
func (r *SecurityRuleV2) RawYAML() []byte                         { return marshalRawYAML(r.response) }
func (r *SecurityRuleV2) RawRequest() types.SecurityRuleV2Request { return r.toRequest() }

func (r *SecurityRuleV2) toRequest() types.SecurityRuleV2Request {
	return types.SecurityRuleV2Request{Metadata: r.toV2Metadata(), Properties: r.props}
}

func (r *SecurityRuleV2) fromResponse(resp *types.SecurityRuleV2Response) {
	if resp == nil {
		return
	}
	r.response = resp
	r.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	r.props = resp.Properties.SecurityRuleV2PropertiesCommon
}

// ---- Adapters ----

func newSecurityGroupsV2Adapter(rest *restclient.Client) *networkV2Adapter[*SecurityGroupV2, types.SecurityGroupV2Request, types.SecurityGroupV2Response, types.SecurityGroupV2ListResponse] {
	return newNetworkV2Adapter[*SecurityGroupV2, types.SecurityGroupV2Request, types.SecurityGroupV2Response, types.SecurityGroupV2ListResponse](
		rest, "SecurityGroup", "InProject", networkv2.SecurityGroupSegments,
		func() *SecurityGroupV2 { return NewSecurityGroupV2() },
		func(l *types.SecurityGroupV2ListResponse) []types.SecurityGroupV2Response { return l.Values },
	)
}

func newSecurityRulesV2Adapter(rest *restclient.Client) *networkV2Adapter[*SecurityRuleV2, types.SecurityRuleV2Request, types.SecurityRuleV2Response, types.SecurityRuleV2ListResponse] {
	return newNetworkV2Adapter[*SecurityRuleV2, types.SecurityRuleV2Request, types.SecurityRuleV2Response, types.SecurityRuleV2ListResponse](
		rest, "SecurityRule", "InSecurityGroup", networkv2.SecurityRuleSegments,
		func() *SecurityRuleV2 { return NewSecurityRuleV2() },
		func(l *types.SecurityRuleV2ListResponse) []types.SecurityRuleV2Response { return l.Values },
	)
}

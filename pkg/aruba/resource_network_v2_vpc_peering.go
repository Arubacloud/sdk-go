package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// VPCPeeringV2 is a symmetric link between two V2 VPCs of the project. Both
// VPCs need a router and non-overlapping address spaces; the peering links the
// two routers, without listing subnets. Only name and tags are modifiable.
//
//	p := aruba.NewVPCPeeringV2().Named("prod-to-shared").InProject(project).Between(vpcA, vpcB)
type VPCPeeringV2 struct {
	networkV2Mixin

	vpc1URI  string
	vpc2URI  string
	billing  *BillingPeriod
	response *types.VPCPeeringV2Response
}

// NewVPCPeeringV2 returns a fresh *VPCPeeringV2.
func NewVPCPeeringV2() *VPCPeeringV2 { return &VPCPeeringV2{} }

func (p *VPCPeeringV2) Named(n string) *VPCPeeringV2 { p.named(n); return p }

func (p *VPCPeeringV2) Tagged(ts ...string) *VPCPeeringV2 {
	for _, t := range ts {
		p.addTag(t)
	}
	return p
}

func (p *VPCPeeringV2) Untagged(ts ...string) *VPCPeeringV2 {
	for _, t := range ts {
		p.removeTag(t)
	}
	return p
}

func (p *VPCPeeringV2) RetaggedAs(ts ...string) *VPCPeeringV2 { p.replaceTags(ts...); return p }

// InProject binds the peering to its project. Required before Create.
func (p *VPCPeeringV2) InProject(pr Ref) *VPCPeeringV2 {
	p.inParent("InProject", pr, "projects")
	return p
}

func (p *VPCPeeringV2) InRegion(r Region) *VPCPeeringV2 { p.inRegion(r); return p }

// Between sets the two V2 VPCs to peer. Immutable.
func (p *VPCPeeringV2) Between(vpc1, vpc2 Ref) *VPCPeeringV2 {
	if u, ok := p.refURI("Between", vpc1); ok {
		p.vpc1URI = u
	}
	if u, ok := p.refURI("Between", vpc2); ok {
		p.vpc2URI = u
	}
	return p
}

// BilledBy sets the billing period. Sent only when set: whether the peering
// is paid is not decided yet.
func (p *VPCPeeringV2) BilledBy(b BillingPeriod) *VPCPeeringV2 { p.billing = &b; return p }

// VPCPeeringID returns the peering ID.
func (p *VPCPeeringV2) VPCPeeringID() string { return p.ID() }

func (p *VPCPeeringV2) VPC1URI() string { return p.vpc1URI }
func (p *VPCPeeringV2) VPC2URI() string { return p.vpc2URI }

func (p *VPCPeeringV2) Raw() *types.VPCPeeringV2Response      { return p.response }
func (p *VPCPeeringV2) RawJSON() []byte                       { return marshalRawJSON(p.response) }
func (p *VPCPeeringV2) RawYAML() []byte                       { return marshalRawYAML(p.response) }
func (p *VPCPeeringV2) RawRequest() types.VPCPeeringV2Request { return p.toRequest() }

func (p *VPCPeeringV2) toRequest() types.VPCPeeringV2Request {
	props := types.VPCPeeringV2PropertiesRequest{VPC1: refOf(p.vpc1URI), VPC2: refOf(p.vpc2URI)}
	if p.billing != nil {
		props.BillingPlan = &types.BillingPlanCommon{BillingPeriod: p.billing}
	}
	return types.VPCPeeringV2Request{Metadata: p.toV2Metadata(), Properties: props}
}

func (p *VPCPeeringV2) fromResponse(resp *types.VPCPeeringV2Response) {
	if resp == nil {
		return
	}
	p.response = resp
	p.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	p.vpc1URI = refPtrURI(resp.Properties.VPC1)
	p.vpc2URI = refPtrURI(resp.Properties.VPC2)
	if bp := resp.Properties.BillingPlan; bp != nil && bp.BillingPeriod != nil {
		p.billing = bp.BillingPeriod
	}
}

// ---- Adapter ----

func newVPCPeeringsV2Adapter(rest *restclient.Client) *networkV2Adapter[*VPCPeeringV2, types.VPCPeeringV2Request, types.VPCPeeringV2Response, types.VPCPeeringV2ListResponse] {
	return newNetworkV2Adapter[*VPCPeeringV2, types.VPCPeeringV2Request, types.VPCPeeringV2Response, types.VPCPeeringV2ListResponse](
		rest, "VPCPeering", "InProject", networkv2.VPCPeeringSegments,
		func() *VPCPeeringV2 { return NewVPCPeeringV2() },
		func(l *types.VPCPeeringV2ListResponse) []types.VPCPeeringV2Response { return l.Values },
	)
}

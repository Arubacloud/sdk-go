package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// VPCV2 is a Network V2 VPC: the private address space of a project.
// Construct with NewVPCV2() and bind it with InProject.
//
//	vpc := aruba.NewVPCV2().Named("prod").Tagged("production").
//		InProject(project).WithCIDR("10.20.0.0/16").
//		WithSubnetPrefixLength(24, 28, 24).BilledBy(aruba.BillingPeriodHour)
//
// Name and address space are immutable: Update changes only the tags.
type VPCV2 struct {
	networkV2Mixin

	cidr     string
	prefix   *types.SubnetPrefixLengthCommon
	billing  *BillingPeriod
	response *types.VPCV2Response
}

// NewVPCV2 returns a fresh *VPCV2.
func NewVPCV2() *VPCV2 { return &VPCV2{} }

// Named sets the resource name (unique in the project, immutable).
func (v *VPCV2) Named(n string) *VPCV2 { v.named(n); return v }

// Tagged appends tags. Repeated calls append.
func (v *VPCV2) Tagged(ts ...string) *VPCV2 {
	for _, t := range ts {
		v.addTag(t)
	}
	return v
}

// Untagged removes the listed tags.
func (v *VPCV2) Untagged(ts ...string) *VPCV2 {
	for _, t := range ts {
		v.removeTag(t)
	}
	return v
}

// RetaggedAs replaces the whole tag set.
func (v *VPCV2) RetaggedAs(ts ...string) *VPCV2 { v.replaceTags(ts...); return v }

// InProject binds the VPC to its project. Required before Create.
func (v *VPCV2) InProject(p Ref) *VPCV2 { v.inParent("InProject", p, "projects"); return v }

// InRegion sets the optional location.
func (v *VPCV2) InRegion(r Region) *VPCV2 { v.inRegion(r); return v }

// WithCIDR sets the IPv4 address space (RFC 1918), e.g. "10.20.0.0/16".
func (v *VPCV2) WithCIDR(cidr string) *VPCV2 { v.cidr = cidr; return v }

// WithSubnetPrefixLength bounds the prefix length of the subnets of the VPC.
func (v *VPCV2) WithSubnetPrefixLength(minLen, maxLen, defaultLen int) *VPCV2 {
	mi, ma, de := int32(minLen), int32(maxLen), int32(defaultLen)
	v.prefix = &types.SubnetPrefixLengthCommon{Min: &mi, Max: &ma, Default: &de}
	return v
}

// BilledBy sets the billing period (default Hour; the VPC is ordered at zero price).
func (v *VPCV2) BilledBy(p BillingPeriod) *VPCV2 { v.billing = &p; return v }

// VPCID returns the VPC ID (satisfies withVPCID).
func (v *VPCV2) VPCID() string { return v.ID() }

// CIDR returns the IPv4 address space.
func (v *VPCV2) CIDR() string { return v.cidr }

// SubnetPrefixLength returns (min, max, default); zeros when unset.
func (v *VPCV2) SubnetPrefixLength() (minLen, maxLen, defaultLen int) {
	if v.prefix == nil {
		return 0, 0, 0
	}
	return int(ptrInt32(v.prefix.Min)), int(ptrInt32(v.prefix.Max)), int(ptrInt32(v.prefix.Default))
}

// BillingPeriod returns the billing period, "" when unset.
func (v *VPCV2) BillingPeriod() BillingPeriod {
	if v.billing == nil {
		return ""
	}
	return *v.billing
}

// RouterURI returns the URI of the router of the VPC, "" when it has none.
func (v *VPCV2) RouterURI() string {
	if v.response == nil {
		return ""
	}
	return refPtrURI(v.response.Properties.Router)
}

// Raw returns the last server response.
func (v *VPCV2) Raw() *types.VPCV2Response      { return v.response }
func (v *VPCV2) RawJSON() []byte                { return marshalRawJSON(v.response) }
func (v *VPCV2) RawYAML() []byte                { return marshalRawYAML(v.response) }
func (v *VPCV2) RawRequest() types.VPCV2Request { return v.toRequest() }

func (v *VPCV2) toRequest() types.VPCV2Request {
	billing := v.billing
	if billing == nil {
		h := BillingPeriodHour
		billing = &h
	}
	return types.VPCV2Request{
		Metadata: v.toV2Metadata(),
		Properties: types.VPCV2PropertiesRequest{
			AddressSpace: types.AddressSpaceCommon{
				IPv4: &types.AddressSpaceIPv4Common{CIDR: v.cidr, SubnetPrefixLength: v.prefix},
			},
			BillingPlan: &types.BillingPlanCommon{BillingPeriod: billing},
		},
	}
}

func (v *VPCV2) fromResponse(resp *types.VPCV2Response) {
	if resp == nil {
		return
	}
	v.response = resp
	v.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	if as := resp.Properties.AddressSpace; as != nil && as.IPv4 != nil {
		v.cidr = as.IPv4.CIDR
		v.prefix = as.IPv4.SubnetPrefixLength
	}
	if bp := resp.Properties.BillingPlan; bp != nil && bp.BillingPeriod != nil {
		v.billing = bp.BillingPeriod
	}
}

func ptrInt32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

// ---- Adapter ----

func newVPCsV2Adapter(rest *restclient.Client) *networkV2Adapter[*VPCV2, types.VPCV2Request, types.VPCV2Response, types.VPCV2ListResponse] {
	return newNetworkV2Adapter[*VPCV2, types.VPCV2Request, types.VPCV2Response, types.VPCV2ListResponse](
		rest, "VPC", "InProject", networkv2.VPCSegments,
		func() *VPCV2 { return NewVPCV2() },
		func(l *types.VPCV2ListResponse) []types.VPCV2Response { return l.Values },
	)
}

package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// ElasticIPV2 is a public IP reserved on an Internet Gateway and optionally
// associated with a Network Interface (1:1 NAT). Paid hourly. Settled states
// are NotUsed and InUse (use WaitUntilReady).
//
//	eip := aruba.NewElasticIPV2().Named("eip-web-01").InProject(project).
//		ViaInternetGateway(igw).AssociatedWith(nic).BilledBy(aruba.BillingPeriodHour)
type ElasticIPV2 struct {
	networkV2Mixin

	igwURI   string
	nicURI   string
	unlink   bool // Update sends "association": null
	billing  *BillingPeriod
	response *types.ElasticIPV2Response
}

// NewElasticIPV2 returns a fresh *ElasticIPV2.
func NewElasticIPV2() *ElasticIPV2 { return &ElasticIPV2{} }

func (e *ElasticIPV2) Named(n string) *ElasticIPV2 { e.named(n); return e }

func (e *ElasticIPV2) Tagged(ts ...string) *ElasticIPV2 {
	for _, t := range ts {
		e.addTag(t)
	}
	return e
}

func (e *ElasticIPV2) Untagged(ts ...string) *ElasticIPV2 {
	for _, t := range ts {
		e.removeTag(t)
	}
	return e
}

func (e *ElasticIPV2) RetaggedAs(ts ...string) *ElasticIPV2 { e.replaceTags(ts...); return e }

// InProject binds the Elastic IP to its project. Required before Create.
func (e *ElasticIPV2) InProject(p Ref) *ElasticIPV2 { e.inParent("InProject", p, "projects"); return e }

func (e *ElasticIPV2) InRegion(r Region) *ElasticIPV2 { e.inRegion(r); return e }

// ViaInternetGateway sets the V2 Internet Gateway the IP belongs to. Required, immutable.
func (e *ElasticIPV2) ViaInternetGateway(igw Ref) *ElasticIPV2 {
	if uri, ok := e.refURI("ViaInternetGateway", igw); ok {
		e.igwURI = uri
	}
	return e
}

// AssociatedWith associates (or re-associates on Update) the IP with a V2 Network Interface.
func (e *ElasticIPV2) AssociatedWith(nic Ref) *ElasticIPV2 {
	if uri, ok := e.refURI("AssociatedWith", nic); ok {
		e.nicURI, e.unlink = uri, false
	}
	return e
}

// Disassociated removes the association on Update: the request carries
// "association": null. An Update that does not call AssociatedWith or
// Disassociated leaves the association unchanged.
func (e *ElasticIPV2) Disassociated() *ElasticIPV2 { e.nicURI, e.unlink = "", true; return e }

// BilledBy sets the billing period (default Hour).
func (e *ElasticIPV2) BilledBy(p BillingPeriod) *ElasticIPV2 { e.billing = &p; return e }

// ElasticIPID returns the Elastic IP ID (satisfies withElasticIPID).
func (e *ElasticIPV2) ElasticIPID() string { return e.ID() }

// Address returns the public IP, "" until the server assigns it.
func (e *ElasticIPV2) Address() string {
	if e.response == nil {
		return ""
	}
	return strDeref(e.response.Properties.Address)
}

func (e *ElasticIPV2) InternetGatewayURI() string     { return e.igwURI }
func (e *ElasticIPV2) AssociatedInterfaceURI() string { return e.nicURI }
func (e *ElasticIPV2) BillingPeriod() BillingPeriod {
	if e.billing == nil {
		return ""
	}
	return *e.billing
}

func (e *ElasticIPV2) Raw() *types.ElasticIPV2Response      { return e.response }
func (e *ElasticIPV2) RawJSON() []byte                      { return marshalRawJSON(e.response) }
func (e *ElasticIPV2) RawYAML() []byte                      { return marshalRawYAML(e.response) }
func (e *ElasticIPV2) RawRequest() types.ElasticIPV2Request { return e.toRequest() }

func (e *ElasticIPV2) toRequest() types.ElasticIPV2Request {
	billing := e.billing
	if billing == nil {
		h := BillingPeriodHour
		billing = &h
	}
	props := types.ElasticIPV2PropertiesRequest{
		InternetGateway: refOf(e.igwURI),
		BillingPlan:     &types.BillingPlanCommon{BillingPeriod: billing},
	}
	if e.nicURI != "" {
		nic := refOf(e.nicURI)
		props.Association = &types.ElasticIPV2AssociationCommon{Interface: &nic}
	} else if e.unlink {
		props.Disassociate = true
	}
	return types.ElasticIPV2Request{Metadata: e.toV2Metadata(), Properties: props}
}

func (e *ElasticIPV2) fromResponse(resp *types.ElasticIPV2Response) {
	if resp == nil {
		return
	}
	e.response = resp
	e.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	p := resp.Properties
	e.igwURI = refPtrURI(p.InternetGateway)
	e.nicURI, e.unlink = "", false
	if p.Association != nil {
		e.nicURI = refPtrURI(p.Association.Interface)
	}
	if p.BillingPlan != nil && p.BillingPlan.BillingPeriod != nil {
		e.billing = p.BillingPlan.BillingPeriod
	}
}

// ---- Adapter ----

func newElasticIPsV2Adapter(rest *restclient.Client) *networkV2Adapter[*ElasticIPV2, types.ElasticIPV2Request, types.ElasticIPV2Response, types.ElasticIPV2ListResponse] {
	return newNetworkV2Adapter[*ElasticIPV2, types.ElasticIPV2Request, types.ElasticIPV2Response, types.ElasticIPV2ListResponse](
		rest, "ElasticIP", "InProject", networkv2.ElasticIPSegments,
		func() *ElasticIPV2 { return NewElasticIPV2() },
		func(l *types.ElasticIPV2ListResponse) []types.ElasticIPV2Response { return l.Values },
	)
}

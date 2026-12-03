package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// InternetGatewayV2 lets a Network V2 router exit to Internet (at most one per
// router). Paid hourly. The external network is immutable.
//
//	igw := aruba.NewInternetGatewayV2().Named("igw-prod").InRouter(router).
//		OnPlatformNetwork().BilledBy(aruba.BillingPeriodHour)
type InternetGatewayV2 struct {
	networkV2Mixin

	external *types.ExternalNetworkCommon
	billing  *BillingPeriod
	response *types.InternetGatewayV2Response
}

// NewInternetGatewayV2 returns a fresh *InternetGatewayV2.
func NewInternetGatewayV2() *InternetGatewayV2 { return &InternetGatewayV2{} }

func (g *InternetGatewayV2) Named(n string) *InternetGatewayV2 { g.named(n); return g }

func (g *InternetGatewayV2) Tagged(ts ...string) *InternetGatewayV2 {
	for _, t := range ts {
		g.addTag(t)
	}
	return g
}

func (g *InternetGatewayV2) Untagged(ts ...string) *InternetGatewayV2 {
	for _, t := range ts {
		g.removeTag(t)
	}
	return g
}

func (g *InternetGatewayV2) RetaggedAs(ts ...string) *InternetGatewayV2 {
	g.replaceTags(ts...)
	return g
}

// InRouter binds the gateway to its V2 router. Required before Create.
func (g *InternetGatewayV2) InRouter(router Ref) *InternetGatewayV2 {
	g.inParent("InRouter", router, "projects", "vpcs", "routers")
	return g
}

func (g *InternetGatewayV2) InRegion(r Region) *InternetGatewayV2 { g.inRegion(r); return g }

// OnPlatformNetwork exits on the shared platform network (the default).
func (g *InternetGatewayV2) OnPlatformNetwork() *InternetGatewayV2 {
	g.external = &types.ExternalNetworkCommon{Kind: types.ExternalNetworkKindPlatform}
	return g
}

// OnDedicatedNetwork exits on a Dedicated Network of the project, optionally
// with a chosen gateway IP ("" lets the server assign it). Not available in
// the first release.
func (g *InternetGatewayV2) OnDedicatedNetwork(network Ref, ip string) *InternetGatewayV2 {
	uri, ok := g.refURI("OnDedicatedNetwork", network)
	if !ok {
		return g
	}
	g.external = &types.ExternalNetworkCommon{Kind: types.ExternalNetworkKindDedicated, URI: &uri}
	if ip != "" {
		g.external.IP = &ip
	}
	return g
}

// BilledBy sets the billing period (default Hour).
func (g *InternetGatewayV2) BilledBy(p BillingPeriod) *InternetGatewayV2 { g.billing = &p; return g }

// InternetGatewayID returns the gateway ID.
func (g *InternetGatewayV2) InternetGatewayID() string { return g.ID() }

// ExternalNetworkKind returns Platform or Dedicated (Platform when unset).
func (g *InternetGatewayV2) ExternalNetworkKind() ExternalNetworkKind {
	if g.external == nil {
		return types.ExternalNetworkKindPlatform
	}
	return g.external.Kind
}

// ExternalNetworkURI returns the Dedicated Network URI, "" for Platform.
func (g *InternetGatewayV2) ExternalNetworkURI() string {
	if g.external == nil {
		return ""
	}
	return strDeref(g.external.URI)
}

// ExternalNetworkIP returns the gateway IP on the Dedicated Network, "" when unset.
func (g *InternetGatewayV2) ExternalNetworkIP() string {
	if g.external == nil {
		return ""
	}
	return strDeref(g.external.IP)
}

func (g *InternetGatewayV2) BillingPeriod() BillingPeriod {
	if g.billing == nil {
		return ""
	}
	return *g.billing
}

func (g *InternetGatewayV2) Raw() *types.InternetGatewayV2Response { return g.response }
func (g *InternetGatewayV2) RawJSON() []byte                       { return marshalRawJSON(g.response) }
func (g *InternetGatewayV2) RawYAML() []byte                       { return marshalRawYAML(g.response) }
func (g *InternetGatewayV2) RawRequest() types.InternetGatewayV2Request {
	return g.toRequest()
}

func (g *InternetGatewayV2) toRequest() types.InternetGatewayV2Request {
	billing := g.billing
	if billing == nil {
		h := BillingPeriodHour
		billing = &h
	}
	ext := g.external
	if ext == nil {
		ext = &types.ExternalNetworkCommon{Kind: types.ExternalNetworkKindPlatform}
	}
	return types.InternetGatewayV2Request{
		Metadata: g.toV2Metadata(),
		Properties: types.InternetGatewayV2PropertiesRequest{
			ExternalNetwork: ext,
			BillingPlan:     &types.BillingPlanCommon{BillingPeriod: billing},
		},
	}
}

func (g *InternetGatewayV2) fromResponse(resp *types.InternetGatewayV2Response) {
	if resp == nil {
		return
	}
	g.response = resp
	g.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	if resp.Properties.ExternalNetwork != nil {
		g.external = resp.Properties.ExternalNetwork
	}
	if bp := resp.Properties.BillingPlan; bp != nil && bp.BillingPeriod != nil {
		g.billing = bp.BillingPeriod
	}
}

// ---- Adapter ----

func newInternetGatewaysV2Adapter(rest *restclient.Client) *networkV2Adapter[*InternetGatewayV2, types.InternetGatewayV2Request, types.InternetGatewayV2Response, types.InternetGatewayV2ListResponse] {
	return newNetworkV2Adapter[*InternetGatewayV2, types.InternetGatewayV2Request, types.InternetGatewayV2Response, types.InternetGatewayV2ListResponse](
		rest, "InternetGateway", "InRouter", networkv2.InternetGatewaySegments,
		func() *InternetGatewayV2 { return NewInternetGatewayV2() },
		func(l *types.InternetGatewayV2ListResponse) []types.InternetGatewayV2Response { return l.Values },
	)
}

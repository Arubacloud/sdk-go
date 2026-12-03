package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ---- Wrapper ----

// RouterV2 is the router of a Network V2 VPC (at most one per VPC). Subnets
// connect to it with SubnetV2.RoutedBy; it exits to Internet through an
// InternetGatewayV2.
//
//	router := aruba.NewRouterV2().Named("rtr-prod").InVPC(vpc).OfEdition(aruba.RouterEditionBasic)
type RouterV2 struct {
	networkV2Mixin

	edition  RouterEdition
	response *types.RouterV2Response
}

// NewRouterV2 returns a fresh *RouterV2 (edition Basic).
func NewRouterV2() *RouterV2 { return &RouterV2{edition: types.RouterEditionBasic} }

// OfEdition sets the edition. Only Basic is accepted in the first release.
func (r *RouterV2) OfEdition(e RouterEdition) *RouterV2 { r.edition = e; return r }

func (r *RouterV2) Named(n string) *RouterV2 { r.named(n); return r }

func (r *RouterV2) Tagged(ts ...string) *RouterV2 {
	for _, t := range ts {
		r.addTag(t)
	}
	return r
}

func (r *RouterV2) Untagged(ts ...string) *RouterV2 {
	for _, t := range ts {
		r.removeTag(t)
	}
	return r
}

func (r *RouterV2) RetaggedAs(ts ...string) *RouterV2 { r.replaceTags(ts...); return r }

// InVPC binds the router to its V2 VPC. Required before Create.
func (r *RouterV2) InVPC(vpc Ref) *RouterV2 { r.inParent("InVPC", vpc, "projects", "vpcs"); return r }

func (r *RouterV2) InRegion(reg Region) *RouterV2 { r.inRegion(reg); return r }

// RouterID returns the router ID.
func (r *RouterV2) RouterID() string { return r.ID() }

// VPCID returns the parent VPC ID.
func (r *RouterV2) VPCID() string {
	if len(r.parentIDs) < 2 {
		return ""
	}
	return r.parentIDs[1]
}

func (r *RouterV2) Edition() RouterEdition { return r.edition }

// SubnetURIs returns the URIs of the subnets connected to the router.
func (r *RouterV2) SubnetURIs() []string {
	if r.response == nil {
		return nil
	}
	out := make([]string, 0, len(r.response.Properties.Subnets))
	for _, s := range r.response.Properties.Subnets {
		out = append(out, s.URI)
	}
	return out
}

// InternetGatewayURI returns the URI of the Internet Gateway, "" when none.
func (r *RouterV2) InternetGatewayURI() string {
	if r.response == nil {
		return ""
	}
	return refPtrURI(r.response.Properties.InternetGateway)
}

func (r *RouterV2) Raw() *types.RouterV2Response      { return r.response }
func (r *RouterV2) RawJSON() []byte                   { return marshalRawJSON(r.response) }
func (r *RouterV2) RawYAML() []byte                   { return marshalRawYAML(r.response) }
func (r *RouterV2) RawRequest() types.RouterV2Request { return r.toRequest() }

func (r *RouterV2) toRequest() types.RouterV2Request {
	return types.RouterV2Request{
		Metadata:   r.toV2Metadata(),
		Properties: types.RouterV2PropertiesRequest{Edition: r.edition},
	}
}

func (r *RouterV2) fromResponse(resp *types.RouterV2Response) {
	if resp == nil {
		return
	}
	r.response = resp
	r.hydrateMeta(&resp.Metadata, &resp.Status, resp.Properties.LinkedResources)
	if resp.Properties.Edition != "" {
		r.edition = resp.Properties.Edition
	}
}

// ---- Adapter ----

func newRoutersV2Adapter(rest *restclient.Client) *networkV2Adapter[*RouterV2, types.RouterV2Request, types.RouterV2Response, types.RouterV2ListResponse] {
	return newNetworkV2Adapter[*RouterV2, types.RouterV2Request, types.RouterV2Response, types.RouterV2ListResponse](
		rest, "Router", "InVPC", networkv2.RouterSegments,
		func() *RouterV2 { return NewRouterV2() },
		func(l *types.RouterV2ListResponse) []types.RouterV2Response { return l.Values },
	)
}

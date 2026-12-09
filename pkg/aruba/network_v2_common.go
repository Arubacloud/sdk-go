package aruba

import (
	"context"
	"fmt"
	"strings"

	"github.com/Arubacloud/sdk-go/internal/clients/networkv2"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// Network V2 shared machinery.
//
// Every V2 resource has the same Family-A shape ({metadata, properties},
// status, linkedResources) and the same CRUD flow, so the nine wrappers embed
// networkV2Mixin and share one generic adapter (networkV2Adapter). Each
// wrapper only defines its setters, getters and the toRequest/fromResponse
// pair.

// ---- Mixin ----

// networkV2Mixin bundles the mixins common to every V2 wrapper plus the IDs of
// the parent scope ([projectID, ancestors...]).
type networkV2Mixin struct {
	errMixin
	metadataMixin
	regionalMixin
	responseMetadataMixin
	statusMixin
	linkedMixin
	httpEnvelopeMixin

	parentIDs []string
}

func (m *networkV2Mixin) v2Mixin() *networkV2Mixin { return m }

// URI satisfies Ref: the server-assigned URI, or "" before Create/Get.
func (m *networkV2Mixin) URI() string { return m.RespURI() }

// ProjectID returns the owning project ID, or "" before InProject/InVPC/....
func (m *networkV2Mixin) ProjectID() string {
	if len(m.parentIDs) == 0 {
		return m.Project()
	}
	return m.parentIDs[0]
}

// v2PathIDs returns [projectID, ancestors..., ID] once the resource exists.
func (m *networkV2Mixin) v2PathIDs() []string {
	if m.ID() == "" || len(m.parentIDs) == 0 {
		return nil
	}
	return append(append([]string{}, m.parentIDs...), m.ID())
}

// inParent resolves the parent IDs from ref along segs (e.g. ["projects","vpcs"])
// and records an error on failure.
func (m *networkV2Mixin) inParent(setter string, ref Ref, segs ...string) {
	ids, err := v2IDsFromRef(ref, segs)
	if err != nil {
		m.addErr(fmt.Errorf("%s: %w", setter, err))
		return
	}
	m.parentIDs = ids
}

// hydrateMeta copies response metadata and status shared by every V2 wrapper.
func (m *networkV2Mixin) hydrateMeta(meta *types.ResourceMetadataResponse, status *types.ResourceStatusResponse, linked []types.LinkedResourceCommon) {
	m.setMeta(meta)
	if meta.Name != nil {
		m.named(*meta.Name)
	}
	m.replaceTags(meta.Tags...)
	if meta.LocationResponse != nil && meta.LocationResponse.Value != "" {
		m.inRegion(meta.LocationResponse.Value)
	}
	m.setStatus(status)
	m.setLinked(linked)
}

func (m *networkV2Mixin) toV2Metadata() types.RegionalResourceMetadataRequest {
	return types.RegionalResourceMetadataRequest{
		ResourceMetadataRequest: m.toMetadata(),
		Location:                m.toLocation(),
	}
}

// refURI returns the URI of ref, recording an error when it is empty.
func (m *networkV2Mixin) refURI(setter string, ref Ref) (string, bool) {
	if ref == nil || ref.URI() == "" {
		m.addErr(fmt.Errorf("%s: reference has no URI (create or Get the resource first, or use aruba.URI)", setter))
		return "", false
	}
	return ref.URI(), true
}

type withV2PathIDs interface{ v2PathIDs() []string }

// v2IDsFromRef resolves the IDs along segs ("projects" first) from a typed V2
// wrapper or, failing that, from the URI of ref.
func v2IDsFromRef(ref Ref, segs []string) ([]string, error) {
	if ref == nil {
		return nil, fmt.Errorf("nil Ref")
	}
	if w, ok := ref.(withV2PathIDs); ok {
		if ids := w.v2PathIDs(); len(ids) == len(segs) && allSet(ids) {
			return ids, nil
		}
	}
	if len(segs) == 1 && segs[0] == "projects" {
		pid, err := projectIDFromRef(ref)
		if err != nil {
			return nil, err
		}
		return []string{pid}, nil
	}
	parsed := parseURIIDs(ref.URI())
	ids := make([]string, len(segs))
	for i, s := range segs {
		ids[i] = parsed[s]
		if ids[i] == "" {
			return nil, fmt.Errorf("cannot determine %s ID from Ref %q", strings.TrimSuffix(s, "s"), ref.URI())
		}
	}
	return ids, nil
}

func allSet(ids []string) bool {
	for _, id := range ids {
		if id == "" {
			return false
		}
	}
	return true
}

func refOf(uri string) types.ReferenceResourceCommon { return types.ReferenceResourceCommon{URI: uri} }

func refPtrURI(r *types.ReferenceResourceCommon) string {
	if r == nil {
		return ""
	}
	return r.URI
}

func strDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ---- Generic adapter ----

// networkV2Wrapper is the contract each V2 wrapper satisfies for the adapter.
type networkV2Wrapper[Req any, Resp any] interface {
	Wrapper
	Err() error
	v2Mixin() *networkV2Mixin
	toRequest() Req
	fromResponse(*Resp)
	Raw() *Resp
}

// networkV2LowLevel is the low-level contract (satisfied by
// *networkv2.ResourceClient); declared here so adapters can be tested with fakes.
type networkV2LowLevel[Req any, Resp any, L any] interface {
	List(ctx context.Context, parentIDs []string, params *types.RequestParameters) (*types.Response[L], error)
	Get(ctx context.Context, ids []string, params *types.RequestParameters) (*types.Response[Resp], error)
	Create(ctx context.Context, parentIDs []string, body Req, params *types.RequestParameters) (*types.Response[Resp], error)
	Update(ctx context.Context, ids []string, body Req, params *types.RequestParameters) (*types.Response[Resp], error)
	Delete(ctx context.Context, ids []string, params *types.RequestParameters) (*types.Response[any], error)
}

type networkV2Adapter[W networkV2Wrapper[Req, Resp], Req any, Resp any, L listPayload] struct {
	low       networkV2LowLevel[Req, Resp, L]
	rest      *restclient.Client
	kind      string
	segments  []string
	parentSet string // name of the scope setter, for error messages
	newW      func() W
	values    func(*L) []Resp
}

func newNetworkV2Adapter[W networkV2Wrapper[Req, Resp], Req any, Resp any, L listPayload](
	rest *restclient.Client, kind, parentSetter string, segments []string, newW func() W, values func(*L) []Resp,
) *networkV2Adapter[W, Req, Resp, L] {
	return newV2AdapterIn[W, Req, Resp, L](rest, networkv2.ProviderPrefix, kind, parentSetter, segments, newW, values)
}

// newV2AdapterIn builds the same adapter under another provider namespace:
// the 2.0 APIs of the services that consume Network V2 (Aruba.Container,
// Aruba.Database, Aruba.Compute) have the same {metadata, properties} shape.
func newV2AdapterIn[W networkV2Wrapper[Req, Resp], Req any, Resp any, L listPayload](
	rest *restclient.Client, prefix, kind, parentSetter string, segments []string, newW func() W, values func(*L) []Resp,
) *networkV2Adapter[W, Req, Resp, L] {
	a := &networkV2Adapter[W, Req, Resp, L]{rest: rest, kind: kind, segments: segments, parentSet: parentSetter, newW: newW, values: values}
	if rest != nil {
		a.low = networkv2.NewResourceClientIn[Req, Resp, L](rest, prefix, kind, segments)
	}
	return a
}

// ownSegs is ["projects", segments...]: the chain identifying one resource.
func (a *networkV2Adapter[W, Req, Resp, L]) ownSegs() []string {
	return append([]string{"projects"}, a.segments...)
}

// parentSegs is the chain identifying the collection's parent.
func (a *networkV2Adapter[W, Req, Resp, L]) parentSegs() []string {
	s := a.ownSegs()
	return s[:len(s)-1]
}

func (a *networkV2Adapter[W, Req, Resp, L]) hydrate(w W, resp *types.Response[Resp]) {
	populateHTTPEnvelope(&w.v2Mixin().httpEnvelopeMixin, resp)
	if resp == nil || resp.Data == nil {
		return
	}
	w.fromResponse(resp.Data)
	if uri := w.URI(); uri != "" {
		if ids, err := v2IDsFromRef(URI(uri), a.ownSegs()); err == nil {
			w.v2Mixin().parentIDs = ids[:len(ids)-1]
		}
	}
	a.installRefresh(w)
}

func (a *networkV2Adapter[W, Req, Resp, L]) installRefresh(w W) {
	w.v2Mixin().setRefresh(func(ctx context.Context) error {
		fresh, err := a.Get(ctx, w)
		if err != nil {
			return err
		}
		if fresh.Raw() != nil {
			w.fromResponse(fresh.Raw())
		}
		return nil
	})
}

func httpErrorOf[T any](resp *types.Response[T]) error {
	if resp != nil && !resp.IsSuccess() {
		return &HTTPError{StatusCode: resp.StatusCode, Body: resp.RawBody, ErrResp: resp.Error}
	}
	return nil
}

func (a *networkV2Adapter[W, Req, Resp, L]) Create(ctx context.Context, w W, opts ...CallOption) (W, error) {
	if err := w.Err(); err != nil {
		return w, err
	}
	m := w.v2Mixin()
	if len(m.parentIDs) != len(a.parentSegs()) || !allSet(m.parentIDs) {
		return w, fmt.Errorf("Create: %s has no parent — call %s first", a.kind, a.parentSet)
	}
	co := applyCallOptions(opts)
	resp, err := a.low.Create(ctx, m.parentIDs, w.toRequest(), co.toRequestParameters())
	a.hydrate(w, resp)
	if err != nil {
		return w, err
	}
	return w, httpErrorOf(resp)
}

func (a *networkV2Adapter[W, Req, Resp, L]) Get(ctx context.Context, ref Ref, opts ...CallOption) (W, error) {
	out := a.newW()
	ids, err := v2IDsFromRef(ref, a.ownSegs())
	if err != nil {
		return out, err
	}
	out.v2Mixin().parentIDs = ids[:len(ids)-1]
	co := applyCallOptions(opts)
	resp, err := a.low.Get(ctx, ids, co.toRequestParameters())
	a.hydrate(out, resp)
	if err != nil {
		return out, err
	}
	return out, httpErrorOf(resp)
}

func (a *networkV2Adapter[W, Req, Resp, L]) Update(ctx context.Context, w W, opts ...CallOption) (W, error) {
	if err := w.Err(); err != nil {
		return w, err
	}
	ids := w.v2Mixin().v2PathIDs()
	if len(ids) != len(a.ownSegs()) || !allSet(ids) {
		return w, fmt.Errorf("Update: %s has no ID or parent — call Get first", a.kind)
	}
	co := applyCallOptions(opts)
	resp, err := a.low.Update(ctx, ids, w.toRequest(), co.toRequestParameters())
	a.hydrate(w, resp)
	if err != nil {
		return w, err
	}
	return w, httpErrorOf(resp)
}

func (a *networkV2Adapter[W, Req, Resp, L]) Delete(ctx context.Context, ref Ref, opts ...CallOption) error {
	ids, err := v2IDsFromRef(ref, a.ownSegs())
	if err != nil {
		return err
	}
	co := applyCallOptions(opts)
	resp, err := a.low.Delete(ctx, ids, co.toRequestParameters())
	if err != nil {
		return err
	}
	return httpErrorOf(resp)
}

func (a *networkV2Adapter[W, Req, Resp, L]) List(ctx context.Context, parent Ref, opts ...CallOption) (*List[W], error) {
	parentIDs, err := v2IDsFromRef(parent, a.parentSegs())
	if err != nil {
		return nil, err
	}
	co := applyCallOptions(opts)
	resp, err := a.low.List(ctx, parentIDs, co.toRequestParameters())
	if err != nil {
		return nil, err
	}
	if err := httpErrorOf(resp); err != nil {
		return nil, err
	}
	var refetch func(ctx context.Context, pageURL string) (*List[W], error)
	refetch = func(ctx context.Context, pageURL string) (*List[W], error) {
		page, err := listPageFetch[L](a.rest, opts)(ctx, pageURL)
		if err != nil {
			return nil, err
		}
		if err := httpErrorOf(page); err != nil {
			return nil, err
		}
		return newListFromResponse(a.items(parentIDs, page), page, opts, refetch), nil
	}
	return newListFromResponse(a.items(parentIDs, resp), resp, opts, refetch), nil
}

func (a *networkV2Adapter[W, Req, Resp, L]) items(parentIDs []string, resp *types.Response[L]) []W {
	if resp == nil || resp.Data == nil {
		return nil
	}
	vals := a.values(resp.Data)
	out := make([]W, 0, len(vals))
	for i := range vals {
		w := a.newW()
		w.v2Mixin().parentIDs = append([]string{}, parentIDs...)
		a.hydrate(w, &types.Response[Resp]{Data: &vals[i], StatusCode: resp.StatusCode})
		out = append(out, w)
	}
	return out
}

// Compile-time checks: every V2 wrapper satisfies the adapter contract. They
// also make toRequest/fromResponse visible to the unused linter, which does
// not follow calls through generic type parameters.
var (
	_ networkV2Wrapper[types.VPCV2Request, types.VPCV2Response]                           = (*VPCV2)(nil)
	_ networkV2Wrapper[types.SubnetV2Request, types.SubnetV2Response]                     = (*SubnetV2)(nil)
	_ networkV2Wrapper[types.RouterV2Request, types.RouterV2Response]                     = (*RouterV2)(nil)
	_ networkV2Wrapper[types.InternetGatewayV2Request, types.InternetGatewayV2Response]   = (*InternetGatewayV2)(nil)
	_ networkV2Wrapper[types.NetworkInterfaceV2Request, types.NetworkInterfaceV2Response] = (*NetworkInterfaceV2)(nil)
	_ networkV2Wrapper[types.SecurityGroupV2Request, types.SecurityGroupV2Response]       = (*SecurityGroupV2)(nil)
	_ networkV2Wrapper[types.SecurityRuleV2Request, types.SecurityRuleV2Response]         = (*SecurityRuleV2)(nil)
	_ networkV2Wrapper[types.ElasticIPV2Request, types.ElasticIPV2Response]               = (*ElasticIPV2)(nil)
	_ networkV2Wrapper[types.VPCPeeringV2Request, types.VPCPeeringV2Response]             = (*VPCPeeringV2)(nil)
)

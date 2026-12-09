package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// RegistryV2Client manages Container Registry 2.0 (api-version=2.0).
type RegistryV2Client interface {
	crudV2Client[*ContainerRegistryV2]
}

// ContainerRegistryV2 is a Container Registry 2.0 on Network V2. It
// references existing Network V2 resources, created beforehand (for example
// with Terraform): a subnet (the VPC of the registry is the VPC of the
// subnet), a project security group and, optionally, a free Elastic IP. The
// API never creates or deletes them; the Elastic IP is associated with the
// registry while it exists and is released, not deleted, with it.
//
//	r := aruba.NewContainerRegistryV2().Named("registry-prod").InProject(project).InRegion(aruba.RegionITBGBergamo).
//		WithSubnet(subnet).WithSecurityGroup(sg).WithElasticIP(eip).WithBlockStorage(volume).
//		WithAdminUsername("registry-admin").OfSize("Small").BilledBy(aruba.BillingPeriodHour)
//
// Subnet, security group, block storage and admin user are fixed at creation:
// Update sends only name, tags, billing, size and the Elastic IP (it can be
// added or removed, not replaced by another one).
type ContainerRegistryV2 struct {
	networkV2Mixin

	subnetURI        string
	securityGroupURI string
	elasticIPURI     string
	blockStorageURI  string
	adminUsername    *string
	size             *string
	billingPeriod    *BillingPeriod
	response         *types.RegistryV2Response
}

// NewContainerRegistryV2 returns a fresh *ContainerRegistryV2.
func NewContainerRegistryV2() *ContainerRegistryV2 { return &ContainerRegistryV2{} }

func (r *ContainerRegistryV2) Named(n string) *ContainerRegistryV2 { r.named(n); return r }

func (r *ContainerRegistryV2) Tagged(ts ...string) *ContainerRegistryV2 {
	for _, t := range ts {
		r.addTag(t)
	}
	return r
}

func (r *ContainerRegistryV2) Untagged(ts ...string) *ContainerRegistryV2 {
	for _, t := range ts {
		r.removeTag(t)
	}
	return r
}

func (r *ContainerRegistryV2) RetaggedAs(ts ...string) *ContainerRegistryV2 {
	r.replaceTags(ts...)
	return r
}

// InProject binds the registry to its project. Required before Create.
func (r *ContainerRegistryV2) InProject(p Ref) *ContainerRegistryV2 {
	r.inParent("InProject", p, "projects")
	return r
}

func (r *ContainerRegistryV2) InRegion(reg Region) *ContainerRegistryV2 { r.inRegion(reg); return r }

// WithSubnet sets the existing Network V2 subnet of the registry. Its VPC is
// the VPC of the registry. Required, immutable.
func (r *ContainerRegistryV2) WithSubnet(subnet Ref) *ContainerRegistryV2 {
	if uri, ok := r.refURI("WithSubnet", subnet); ok {
		r.subnetURI = uri
	}
	return r
}

// WithSecurityGroup sets the existing Network V2 security group of the
// registry (project scoped). Required, immutable.
func (r *ContainerRegistryV2) WithSecurityGroup(sg Ref) *ContainerRegistryV2 {
	if uri, ok := r.refURI("WithSecurityGroup", sg); ok {
		r.securityGroupURI = uri
	}
	return r
}

// WithElasticIP sets the free Network V2 Elastic IP that exposes the
// registry. Optional; on Update it can be added or removed, not replaced.
func (r *ContainerRegistryV2) WithElasticIP(eip Ref) *ContainerRegistryV2 {
	if uri, ok := r.refURI("WithElasticIP", eip); ok {
		r.elasticIPURI = uri
	}
	return r
}

// WithoutElasticIP removes the Elastic IP on the next Update.
func (r *ContainerRegistryV2) WithoutElasticIP() *ContainerRegistryV2 { r.elasticIPURI = ""; return r }

// WithBlockStorage sets the block storage of the image store. Immutable.
func (r *ContainerRegistryV2) WithBlockStorage(vol Ref) *ContainerRegistryV2 {
	if uri, ok := r.refURI("WithBlockStorage", vol); ok {
		r.blockStorageURI = uri
	}
	return r
}

// WithAdminUsername sets the administrator username. Create only.
func (r *ContainerRegistryV2) WithAdminUsername(u string) *ContainerRegistryV2 {
	r.adminUsername = &u
	return r
}

// OfSize sets the concurrent users tier (wire "size").
func (r *ContainerRegistryV2) OfSize(size string) *ContainerRegistryV2 { r.size = &size; return r }

func (r *ContainerRegistryV2) BilledBy(p BillingPeriod) *ContainerRegistryV2 {
	r.billingPeriod = &p
	return r
}

// ---- Getters ----

func (r *ContainerRegistryV2) SubnetURI() string        { return r.subnetURI }
func (r *ContainerRegistryV2) SecurityGroupURI() string { return r.securityGroupURI }
func (r *ContainerRegistryV2) ElasticIPURI() string     { return r.elasticIPURI }
func (r *ContainerRegistryV2) BlockStorageURI() string  { return r.blockStorageURI }
func (r *ContainerRegistryV2) AdminUsername() string    { return strDeref(r.adminUsername) }
func (r *ContainerRegistryV2) Size() string             { return strDeref(r.size) }

func (r *ContainerRegistryV2) BillingPeriod() BillingPeriod {
	if r.billingPeriod == nil {
		return ""
	}
	return *r.billingPeriod
}

// VPCURI returns the VPC derived by the server from the subnet.
func (r *ContainerRegistryV2) VPCURI() string {
	if r.response == nil || r.response.Properties.VPC == nil {
		return ""
	}
	return strDeref(r.response.Properties.VPC.URI)
}

// NetworkInterfaceURI returns the network interface of the registry, when
// the server reports it.
func (r *ContainerRegistryV2) NetworkInterfaceURI() string {
	if r.response == nil || r.response.Properties.NetworkInterface == nil {
		return ""
	}
	return strDeref(r.response.Properties.NetworkInterface.URI)
}

// PrivateIP returns the private address of the registry on its subnet.
func (r *ContainerRegistryV2) PrivateIP() string {
	if r.response == nil || r.response.Properties.NetworkInterface == nil {
		return ""
	}
	return strDeref(r.response.Properties.NetworkInterface.PrivateIP)
}

func (r *ContainerRegistryV2) info() *types.ContainerRegistryDataInfoResponse {
	if r.response == nil || r.response.Data == nil {
		return nil
	}
	return r.response.Data.Info
}

func (r *ContainerRegistryV2) FQDN() string {
	if i := r.info(); i != nil {
		return strDeref(i.FQDN)
	}
	return ""
}

func (r *ContainerRegistryV2) PublicBaseURL() string {
	if i := r.info(); i != nil {
		return strDeref(i.PublicBaseURL)
	}
	return ""
}

func (r *ContainerRegistryV2) PrivateBaseURL() string {
	if i := r.info(); i != nil {
		return strDeref(i.PrivateBaseURL)
	}
	return ""
}

func (r *ContainerRegistryV2) Raw() *types.RegistryV2Response      { return r.response }
func (r *ContainerRegistryV2) RawJSON() []byte                     { return marshalRawJSON(r.response) }
func (r *ContainerRegistryV2) RawYAML() []byte                     { return marshalRawYAML(r.response) }
func (r *ContainerRegistryV2) RawRequest() types.RegistryV2Request { return r.toRequest() }

// ---- Wire ----

func optRef(uri string) *types.ReferenceResourceCommon {
	if uri == "" {
		return nil
	}
	ref := refOf(uri)
	return &ref
}

// toRequest builds the Create body, or the Update body once the registry
// exists (create-only fields omitted).
func (r *ContainerRegistryV2) toRequest() types.RegistryV2Request {
	props := types.RegistryV2PropertiesRequest{
		PublicIP:    optRef(r.elasticIPURI),
		BillingPlan: &types.BillingPlanCommon{BillingPeriod: defaultBillingPeriod(r.billingPeriod)},
		Size:        r.size,
	}
	if r.ID() == "" { // Create
		preset := false
		props.Preset = &preset
		props.Subnet = optRef(r.subnetURI)
		props.SecurityGroup = optRef(r.securityGroupURI)
		props.BlockStorage = optRef(r.blockStorageURI)
		if r.adminUsername != nil {
			props.AdminUser = &types.UserCredentialCommon{Username: *r.adminUsername}
		}
	}
	return types.RegistryV2Request{Metadata: r.toV2Metadata(), Properties: props}
}

func (r *ContainerRegistryV2) fromResponse(resp *types.RegistryV2Response) {
	if resp == nil {
		return
	}
	r.response = resp
	p := resp.Properties
	r.hydrateMeta(&resp.Metadata, &resp.Status, p.LinkedResources)
	uriOf := func(ref *types.ReferenceResourceResponse) string {
		if ref == nil {
			return ""
		}
		return strDeref(ref.URI)
	}
	r.subnetURI = uriOf(p.Subnet)
	r.securityGroupURI = uriOf(p.SecurityGroup)
	r.elasticIPURI = uriOf(p.PublicIP)
	r.blockStorageURI = uriOf(p.BlockStorage)
	if p.AdminUser != nil && p.AdminUser.Username != "" {
		v := p.AdminUser.Username
		r.adminUsername = &v
	}
	if p.Size != nil {
		v := *p.Size
		r.size = &v
	}
	if p.BillingPlan != nil {
		r.billingPeriod = p.BillingPlan.BillingPeriod
	}
}

// ---- Adapter ----

func newRegistryV2Adapter(rest *restclient.Client) *networkV2Adapter[*ContainerRegistryV2, types.RegistryV2Request, types.RegistryV2Response, types.RegistryV2ListResponse] {
	return newV2AdapterIn[*ContainerRegistryV2, types.RegistryV2Request, types.RegistryV2Response, types.RegistryV2ListResponse](
		rest, containerV2Prefix, "ContainerRegistry", "InProject", []string{"registries"},
		func() *ContainerRegistryV2 { return NewContainerRegistryV2() },
		func(l *types.RegistryV2ListResponse) []types.RegistryV2Response { return l.Values },
	)
}

var _ networkV2Wrapper[types.RegistryV2Request, types.RegistryV2Response] = (*ContainerRegistryV2)(nil)

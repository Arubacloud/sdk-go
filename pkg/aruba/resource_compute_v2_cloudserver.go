package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ComputeV2Client exposes the whole Aruba.Compute domain with api-version=2.0.
// Only the Cloud Server changes shape (network on Network V2 interfaces); key
// pairs keep the 1.x types and bodies. The 1.x resources of FromCompute() keep
// referencing Network V1.
type ComputeV2Client interface {
	CloudServers() CloudServersV2Client
	KeyPairs() KeyPairsClient
}

type computeV2ClientImpl struct {
	cloudServers CloudServersV2Client
	keyPairs     KeyPairsClient
}

var _ ComputeV2Client = (*computeV2ClientImpl)(nil)

func (c *computeV2ClientImpl) CloudServers() CloudServersV2Client { return c.cloudServers }
func (c *computeV2ClientImpl) KeyPairs() KeyPairsClient           { return c.keyPairs }

// CloudServersV2Client manages Cloud Server 2.0.
type CloudServersV2Client interface {
	crudV2Client[*CloudServerV2]
}

// computeV2Prefix is the path prefix of the Aruba.Compute resources.
const computeV2Prefix = "/projects/%s/providers/Aruba.Compute"

func buildComputeV2Client(rest *restclient.Client) ComputeV2Client {
	kps := newKeyPairsClientAdapter(rest)
	kps.defaults = []CallOption{WithAPIVersion("2.0")}
	return &computeV2ClientImpl{cloudServers: newCloudServerV2Adapter(rest), keyPairs: kps}
}

// CloudServerV2 is a Cloud Server 2.0 on Network V2. Its only network
// reference is the list of existing Network V2 network interfaces, created
// beforehand (for example with Terraform): subnet, VPC and security groups are
// properties of the interface, and an Elastic IP is associated with the
// interface through the Network API, not here.
//
//	cs := aruba.NewCloudServerV2().Named("web-01").InProject(project).InRegion(aruba.RegionITBGBergamo).
//		InZone(aruba.ZoneITBG1).OfFlavor("CSO4A8").BootingFrom(volume).UsingKeyPair(kp).
//		WithNetworkInterfaces(nic)
//
// Zone, boot volume, key pair and user data are fixed at creation; flavor and
// network interfaces can change on Update. The interfaces stay when the server
// is deleted.
type CloudServerV2 struct {
	networkV2Mixin

	zone          *Zone
	flavor        *CloudServerFlavor
	bootVolumeURI string
	keyPairURI    string
	userData      *string
	billingPeriod *BillingPeriod
	nicURIs       []string
	response      *types.CloudServerV2Response
}

// NewCloudServerV2 returns a fresh *CloudServerV2.
func NewCloudServerV2() *CloudServerV2 { return &CloudServerV2{} }

func (c *CloudServerV2) Named(n string) *CloudServerV2 { c.named(n); return c }

func (c *CloudServerV2) Tagged(ts ...string) *CloudServerV2 {
	for _, t := range ts {
		c.addTag(t)
	}
	return c
}

func (c *CloudServerV2) Untagged(ts ...string) *CloudServerV2 {
	for _, t := range ts {
		c.removeTag(t)
	}
	return c
}

func (c *CloudServerV2) RetaggedAs(ts ...string) *CloudServerV2 { c.replaceTags(ts...); return c }

// InProject binds the server to its project. Required before Create.
func (c *CloudServerV2) InProject(p Ref) *CloudServerV2 {
	c.inParent("InProject", p, "projects")
	return c
}

func (c *CloudServerV2) InRegion(r Region) *CloudServerV2 { c.inRegion(r); return c }

// InZone sets the data center (properties.dataCenter). Immutable.
func (c *CloudServerV2) InZone(z Zone) *CloudServerV2 { c.zone = &z; return c }

// OfFlavor sets the flavor. Can change on Update (resize).
func (c *CloudServerV2) OfFlavor(f CloudServerFlavor) *CloudServerV2 { c.flavor = &f; return c }

// BootingFrom sets the boot block storage. Required, immutable.
func (c *CloudServerV2) BootingFrom(vol Ref) *CloudServerV2 {
	if uri, ok := c.refURI("BootingFrom", vol); ok {
		c.bootVolumeURI = uri
	}
	return c
}

// UsingKeyPair sets the SSH key pair. Optional, immutable.
func (c *CloudServerV2) UsingKeyPair(kp Ref) *CloudServerV2 {
	if uri, ok := c.refURI("UsingKeyPair", kp); ok {
		c.keyPairURI = uri
	}
	return c
}

// WithUserData sets the cloud-init payload (base64). Write-only, immutable.
func (c *CloudServerV2) WithUserData(b64 string) *CloudServerV2 { c.userData = &b64; return c }

func (c *CloudServerV2) BilledBy(p BillingPeriod) *CloudServerV2 { c.billingPeriod = &p; return c }

// WithNetworkInterfaces appends existing Network V2 network interfaces. The
// private address of the server is the one of the first interface.
func (c *CloudServerV2) WithNetworkInterfaces(nics ...Ref) *CloudServerV2 {
	for _, n := range nics {
		if uri, ok := c.refURI("WithNetworkInterfaces", n); ok {
			c.nicURIs = append(c.nicURIs, uri)
		}
	}
	return c
}

// ReplaceNetworkInterfaces replaces the whole list (at least one): on Update
// the new interfaces are connected and the removed ones disconnected.
func (c *CloudServerV2) ReplaceNetworkInterfaces(nics ...Ref) *CloudServerV2 {
	c.nicURIs = nil
	return c.WithNetworkInterfaces(nics...)
}

// ---- Getters ----

func (c *CloudServerV2) Zone() Zone {
	if c.zone == nil {
		return ""
	}
	return *c.zone
}

func (c *CloudServerV2) Flavor() CloudServerFlavor {
	if c.flavor == nil {
		return ""
	}
	return *c.flavor
}

func (c *CloudServerV2) BillingPeriod() BillingPeriod {
	if c.billingPeriod == nil {
		return ""
	}
	return *c.billingPeriod
}

func (c *CloudServerV2) BootVolumeURI() string          { return c.bootVolumeURI }
func (c *CloudServerV2) KeyPairURI() string             { return c.keyPairURI }
func (c *CloudServerV2) NetworkInterfaceURIs() []string { return append([]string{}, c.nicURIs...) }

// UserData returns the payload set on this wrapper: the API never returns it.
func (c *CloudServerV2) UserData() string { return strDeref(c.userData) }

// VPCURI returns the VPC derived by the server from the interfaces.
func (c *CloudServerV2) VPCURI() string {
	if c.response == nil || c.response.Properties.VPC == nil {
		return ""
	}
	return strDeref(c.response.Properties.VPC.URI)
}

// PrivateIP returns the private address of the first interface.
func (c *CloudServerV2) PrivateIP() string {
	if c.response == nil {
		return ""
	}
	return strDeref(c.response.Properties.PrivateIP)
}

// NetworkInterfaces returns the interfaces reported by the server.
func (c *CloudServerV2) NetworkInterfaces() []types.CloudServerV2NetworkInterfaceResponse {
	if c.response == nil {
		return nil
	}
	return c.response.Properties.NetworkInterfaces
}

func (c *CloudServerV2) Raw() *types.CloudServerV2Response      { return c.response }
func (c *CloudServerV2) RawJSON() []byte                        { return marshalRawJSON(c.response) }
func (c *CloudServerV2) RawYAML() []byte                        { return marshalRawYAML(c.response) }
func (c *CloudServerV2) RawRequest() types.CloudServerV2Request { return c.toRequest() }

// ---- Wire ----

// toRequest builds the Create or Update body: the PUT carries the whole
// resource, with the same immutable fields.
func (c *CloudServerV2) toRequest() types.CloudServerV2Request {
	props := types.CloudServerV2PropertiesRequest{
		DataCenter:        c.zone,
		FlavorName:        c.flavor,
		UserData:          c.userData,
		BillingPlan:       &types.BillingPlanCommon{BillingPeriod: defaultBillingPeriod(c.billingPeriod)},
		NetworkInterfaces: make([]types.CloudServerV2NetworkInterfaceRequest, 0, len(c.nicURIs)),
	}
	if c.bootVolumeURI != "" {
		props.BootVolume = &types.ReferenceResourceCommon{URI: c.bootVolumeURI}
	}
	if c.keyPairURI != "" {
		props.KeyPair = &types.ReferenceResourceCommon{URI: c.keyPairURI}
	}
	for _, u := range c.nicURIs {
		props.NetworkInterfaces = append(props.NetworkInterfaces, types.CloudServerV2NetworkInterfaceRequest{URI: u})
	}
	return types.CloudServerV2Request{Metadata: c.toV2Metadata(), Properties: props}
}

func (c *CloudServerV2) fromResponse(resp *types.CloudServerV2Response) {
	if resp == nil {
		return
	}
	c.response = resp
	p := resp.Properties
	c.hydrateMeta(&resp.Metadata, &resp.Status, p.LinkedResources)
	if p.DataCenter != nil && *p.DataCenter != "" {
		z := Zone(*p.DataCenter)
		c.zone = &z
	}
	if p.Flavor != nil && p.Flavor.Name != "" {
		f := p.Flavor.Name
		c.flavor = &f
	}
	if p.BootVolume != nil {
		c.bootVolumeURI = strDeref(p.BootVolume.URI)
	}
	if p.KeyPair != nil {
		c.keyPairURI = strDeref(p.KeyPair.URI)
	}
	if p.BillingPlan != nil {
		c.billingPeriod = p.BillingPlan.BillingPeriod
	}
	c.nicURIs = nil
	for _, n := range p.NetworkInterfaces {
		if u := strDeref(n.URI); u != "" {
			c.nicURIs = append(c.nicURIs, u)
		}
	}
}

// ---- Adapter ----

func newCloudServerV2Adapter(rest *restclient.Client) *networkV2Adapter[*CloudServerV2, types.CloudServerV2Request, types.CloudServerV2Response, types.CloudServerV2ListResponse] {
	return newV2AdapterIn[*CloudServerV2, types.CloudServerV2Request, types.CloudServerV2Response, types.CloudServerV2ListResponse](
		rest, computeV2Prefix, "CloudServer", "InProject", []string{"cloudServers"},
		func() *CloudServerV2 { return NewCloudServerV2() },
		func(l *types.CloudServerV2ListResponse) []types.CloudServerV2Response { return l.Values },
	)
}

var _ networkV2Wrapper[types.CloudServerV2Request, types.CloudServerV2Response] = (*CloudServerV2)(nil)

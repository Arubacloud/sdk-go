package aruba

import (
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// DatabaseV2Client exposes the whole Aruba.Database domain with
// api-version=2.0. Only the DBaaS changes shape (networking on Network V2);
// databases, users, grants and backups keep the 1.x types and bodies and
// target DBaaS 2.0 instances. The 1.x resources of FromDatabase() keep
// referencing Network V1.
type DatabaseV2Client interface {
	DBaaS() DBaaSV2Client
	Databases() DatabasesClient
	Users() UsersClient
	Grants() GrantsClient
	Backups() BackupsClient
}

type databaseV2ClientImpl struct {
	dbaas     DBaaSV2Client
	databases DatabasesClient
	users     UsersClient
	grants    GrantsClient
	backups   BackupsClient
}

var _ DatabaseV2Client = (*databaseV2ClientImpl)(nil)

func (c *databaseV2ClientImpl) DBaaS() DBaaSV2Client       { return c.dbaas }
func (c *databaseV2ClientImpl) Databases() DatabasesClient { return c.databases }
func (c *databaseV2ClientImpl) Users() UsersClient         { return c.users }
func (c *databaseV2ClientImpl) Grants() GrantsClient       { return c.grants }
func (c *databaseV2ClientImpl) Backups() BackupsClient     { return c.backups }

// DBaaSV2Client manages DBaaS 2.0.
type DBaaSV2Client interface {
	crudV2Client[*DBaaSV2]
}

// databaseV2Prefix is the path prefix of the Aruba.Database resources.
const databaseV2Prefix = "/projects/%s/providers/Aruba.Database"

func buildDatabaseV2Client(rest *restclient.Client) DatabaseV2Client {
	v2 := []CallOption{WithAPIVersion("2.0")}
	dbs, users, grants, backups := newDatabasesClientAdapter(rest), newUsersClientAdapter(rest),
		newGrantsClientAdapter(rest), newDBaaSBackupsClientAdapter(rest)
	dbs.defaults, users.defaults, grants.defaults, backups.defaults = v2, v2, v2, v2
	return &databaseV2ClientImpl{dbaas: newDBaaSV2Adapter(rest), databases: dbs, users: users, grants: grants, backups: backups}
}

// DBaaSV2 is a DBaaS 2.0 instance on Network V2. It references existing
// Network V2 resources, created beforehand (for example with Terraform): the
// subnet (its VPC is the VPC of the instance), a project security group and,
// optionally, free Elastic IPs that expose the nodes, one per node at most.
// The API never creates or deletes them.
//
//	d := aruba.NewDBaaSV2().Named("db-orders").InProject(project).InRegion(aruba.RegionITBGBergamo).InZone(aruba.ZoneITBG1).
//		OfEngine(aruba.DatabaseEngineMySQL80).OfFlavor("DBO2A4").SizedGB(50).
//		WithSubnet(subnet).WithSecurityGroup(sg).ExposedBy(eip)
//
// Subnet and security group are fixed at creation; the Elastic IPs can be
// added, removed or changed on Update.
type DBaaSV2 struct {
	networkV2Mixin

	zone             *Zone
	engine           *DatabaseEngine
	flavor           *DBaaSFlavor
	sizeGB           *int32
	autoscaling      *types.DBaaSAutoscalingRequest
	billingPeriod    *BillingPeriod
	subnetURI        string
	securityGroupURI string
	elasticIPURIs    []string
	response         *types.DBaaSV2Response
}

// NewDBaaSV2 returns a fresh *DBaaSV2.
func NewDBaaSV2() *DBaaSV2 { return &DBaaSV2{} }

func (d *DBaaSV2) Named(n string) *DBaaSV2 { d.named(n); return d }

func (d *DBaaSV2) Tagged(ts ...string) *DBaaSV2 {
	for _, t := range ts {
		d.addTag(t)
	}
	return d
}

func (d *DBaaSV2) Untagged(ts ...string) *DBaaSV2 {
	for _, t := range ts {
		d.removeTag(t)
	}
	return d
}

func (d *DBaaSV2) RetaggedAs(ts ...string) *DBaaSV2 { d.replaceTags(ts...); return d }

// InProject binds the instance to its project. Required before Create.
func (d *DBaaSV2) InProject(p Ref) *DBaaSV2 { d.inParent("InProject", p, "projects"); return d }

func (d *DBaaSV2) InRegion(r Region) *DBaaSV2 { d.inRegion(r); return d }

// InZone sets the data center (properties.dataCenter). Immutable.
func (d *DBaaSV2) InZone(z Zone) *DBaaSV2 { d.zone = &z; return d }

// OfEngine sets the engine. Immutable.
func (d *DBaaSV2) OfEngine(e DatabaseEngine) *DBaaSV2 { d.engine = &e; return d }

func (d *DBaaSV2) OfFlavor(f DBaaSFlavor) *DBaaSV2 { d.flavor = &f; return d }

func (d *DBaaSV2) SizedGB(gb int) *DBaaSV2 { v := int32(gb); d.sizeGB = &v; return d }

// WithAutoscaling enables storage autoscaling.
func (d *DBaaSV2) WithAutoscaling(availableSpaceGB, stepSizeGB int) *DBaaSV2 {
	on, a, s := true, int32(availableSpaceGB), int32(stepSizeGB)
	d.autoscaling = &types.DBaaSAutoscalingRequest{Enabled: &on, AvailableSpace: &a, StepSize: &s}
	return d
}

// WithoutAutoscaling disables storage autoscaling.
func (d *DBaaSV2) WithoutAutoscaling() *DBaaSV2 {
	off := false
	d.autoscaling = &types.DBaaSAutoscalingRequest{Enabled: &off}
	return d
}

func (d *DBaaSV2) BilledBy(p BillingPeriod) *DBaaSV2 { d.billingPeriod = &p; return d }

// WithSubnet sets the existing Network V2 subnet. Its VPC is the VPC of the
// instance. Required, immutable.
func (d *DBaaSV2) WithSubnet(subnet Ref) *DBaaSV2 {
	if uri, ok := d.refURI("WithSubnet", subnet); ok {
		d.subnetURI = uri
	}
	return d
}

// WithSecurityGroup sets the existing Network V2 security group of the nodes
// (project scoped). Required, immutable.
func (d *DBaaSV2) WithSecurityGroup(sg Ref) *DBaaSV2 {
	if uri, ok := d.refURI("WithSecurityGroup", sg); ok {
		d.securityGroupURI = uri
	}
	return d
}

// ExposedBy appends free Network V2 Elastic IPs: the i-th exposes node i.
func (d *DBaaSV2) ExposedBy(eips ...Ref) *DBaaSV2 {
	for _, e := range eips {
		if uri, ok := d.refURI("ExposedBy", e); ok {
			d.elasticIPURIs = append(d.elasticIPURIs, uri)
		}
	}
	return d
}

// ReplaceElasticIPs replaces all Elastic IPs (none = no public exposure).
func (d *DBaaSV2) ReplaceElasticIPs(eips ...Ref) *DBaaSV2 {
	d.elasticIPURIs = nil
	return d.ExposedBy(eips...)
}

// ---- Getters ----

func (d *DBaaSV2) Zone() Zone {
	if d.zone == nil {
		return ""
	}
	return *d.zone
}

func (d *DBaaSV2) Engine() DatabaseEngine {
	if d.engine == nil {
		return ""
	}
	return *d.engine
}

func (d *DBaaSV2) Flavor() DBaaSFlavor {
	if d.flavor == nil {
		return ""
	}
	return *d.flavor
}

func (d *DBaaSV2) SizeGB() int {
	if d.sizeGB == nil {
		return 0
	}
	return int(*d.sizeGB)
}

func (d *DBaaSV2) BillingPeriod() BillingPeriod {
	if d.billingPeriod == nil {
		return ""
	}
	return *d.billingPeriod
}

// Autoscaling returns enabled, available space and step size as reported.
func (d *DBaaSV2) Autoscaling() (enabled bool, availableSpaceGB, stepSizeGB int) {
	a := d.autoscaling
	if a == nil {
		return false, 0, 0
	}
	if a.Enabled != nil {
		enabled = *a.Enabled
	}
	if a.AvailableSpace != nil {
		availableSpaceGB = int(*a.AvailableSpace)
	}
	if a.StepSize != nil {
		stepSizeGB = int(*a.StepSize)
	}
	return
}

func (d *DBaaSV2) SubnetURI() string        { return d.subnetURI }
func (d *DBaaSV2) SecurityGroupURI() string { return d.securityGroupURI }
func (d *DBaaSV2) ElasticIPURIs() []string  { return append([]string{}, d.elasticIPURIs...) }

// VPCURI returns the VPC derived by the server from the subnet.
func (d *DBaaSV2) VPCURI() string {
	if d.response == nil || d.response.Properties.Networking == nil || d.response.Properties.Networking.VPC == nil {
		return ""
	}
	return strDeref(d.response.Properties.Networking.VPC.URI)
}

// PrivateIP returns the private address of the instance.
func (d *DBaaSV2) PrivateIP() string {
	if d.response == nil {
		return ""
	}
	return strDeref(d.response.Properties.PrivateIPAddress)
}

// NetworkInterfaces returns the node interfaces reported by the server.
func (d *DBaaSV2) NetworkInterfaces() []types.DBaaSV2NetworkInterfaceResponse {
	if d.response == nil || d.response.Properties.Networking == nil {
		return nil
	}
	return d.response.Properties.Networking.NetworkInterfaces
}

func (d *DBaaSV2) Raw() *types.DBaaSV2Response      { return d.response }
func (d *DBaaSV2) RawJSON() []byte                  { return marshalRawJSON(d.response) }
func (d *DBaaSV2) RawYAML() []byte                  { return marshalRawYAML(d.response) }
func (d *DBaaSV2) RawRequest() types.DBaaSV2Request { return d.toRequest() }

// ---- Wire ----

// toRequest builds the Create or Update body: the PUT carries the whole
// resource, with the same subnet and security group.
func (d *DBaaSV2) toRequest() types.DBaaSV2Request {
	props := types.DBaaSV2PropertiesRequest{
		DataCenter:  d.zone,
		BillingPlan: &types.BillingPlanCommon{BillingPeriod: defaultBillingPeriod(d.billingPeriod)},
		Autoscaling: d.autoscaling,
		Networking: types.DBaaSV2NetworkingRequest{
			SubnetURI:         d.subnetURI,
			SecurityGroupURI:  d.securityGroupURI,
			NetworkInterfaces: make([]types.DBaaSV2NetworkInterfaceRequest, 0, len(d.elasticIPURIs)),
		},
	}
	if d.engine != nil {
		props.Engine = &types.DBaaSEngineRequest{ID: d.engine}
	}
	if d.flavor != nil {
		props.Flavor = &types.DBaaSFlavorRequest{Name: d.flavor}
	}
	if d.sizeGB != nil {
		props.Storage = &types.DBaaSStorageRequest{SizeGB: d.sizeGB}
	}
	for _, e := range d.elasticIPURIs {
		props.Networking.NetworkInterfaces = append(props.Networking.NetworkInterfaces, types.DBaaSV2NetworkInterfaceRequest{ElasticIPURI: e})
	}
	return types.DBaaSV2Request{Metadata: d.toV2Metadata(), Properties: props}
}

func (d *DBaaSV2) fromResponse(resp *types.DBaaSV2Response) {
	if resp == nil {
		return
	}
	d.response = resp
	p := resp.Properties
	d.hydrateMeta(&resp.Metadata, &resp.Status, p.LinkedResources)
	if p.DataCenter != nil && *p.DataCenter != "" {
		z := Zone(*p.DataCenter)
		d.zone = &z
	}
	if p.Engine != nil && p.Engine.ID != nil {
		e := DatabaseEngine(*p.Engine.ID)
		d.engine = &e
	}
	if p.Flavor != nil && p.Flavor.Name != nil {
		f := DBaaSFlavor(*p.Flavor.Name)
		d.flavor = &f
	}
	if p.Storage != nil {
		d.sizeGB = p.Storage.SizeGB
	}
	if p.BillingPlan != nil {
		d.billingPeriod = p.BillingPlan.BillingPeriod
	}
	if a := p.Autoscaling; a != nil {
		on := a.Status != nil && (*a.Status == autoscalingStatusEnabled || *a.Status == autoscalingStatusActive)
		d.autoscaling = &types.DBaaSAutoscalingRequest{Enabled: &on, AvailableSpace: a.AvailableSpace, StepSize: a.StepSize}
	}
	if n := p.Networking; n != nil {
		if n.Subnet != nil {
			d.subnetURI = strDeref(n.Subnet.URI)
		}
		if n.SecurityGroup != nil {
			d.securityGroupURI = strDeref(n.SecurityGroup.URI)
		}
		d.elasticIPURIs = nil
		for _, ni := range n.NetworkInterfaces {
			if ni.ElasticIP != nil && strDeref(ni.ElasticIP.URI) != "" {
				d.elasticIPURIs = append(d.elasticIPURIs, strDeref(ni.ElasticIP.URI))
			}
		}
	}
}

// ---- Adapter ----

func newDBaaSV2Adapter(rest *restclient.Client) *networkV2Adapter[*DBaaSV2, types.DBaaSV2Request, types.DBaaSV2Response, types.DBaaSV2ListResponse] {
	return newV2AdapterIn[*DBaaSV2, types.DBaaSV2Request, types.DBaaSV2Response, types.DBaaSV2ListResponse](
		rest, databaseV2Prefix, "DBaaS", "InProject", []string{"dbaas"},
		func() *DBaaSV2 { return NewDBaaSV2() },
		func(l *types.DBaaSV2ListResponse) []types.DBaaSV2Response { return l.Values },
	)
}

var _ networkV2Wrapper[types.DBaaSV2Request, types.DBaaSV2Response] = (*DBaaSV2)(nil)

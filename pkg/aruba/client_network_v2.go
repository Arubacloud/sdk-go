package aruba

import "context"

// NetworkV2Client exposes the Network V2 resources (Aruba.Network,
// api-version=2.0). V2 is a separate resource family from FromNetwork():
// V1 and V2 resources cannot reference each other.
type NetworkV2Client interface {
	VPCs() VPCsV2Client
	Subnets() SubnetsV2Client
	Routers() RoutersV2Client
	InternetGateways() InternetGatewaysV2Client
	NetworkInterfaces() NetworkInterfacesV2Client
	SecurityGroups() SecurityGroupsV2Client
	SecurityRules() SecurityRulesV2Client
	ElasticIPs() ElasticIPsV2Client
	VPCPeerings() VPCPeeringsV2Client
}

type networkV2ClientImpl struct {
	vpcs              VPCsV2Client
	subnets           SubnetsV2Client
	routers           RoutersV2Client
	internetGateways  InternetGatewaysV2Client
	networkInterfaces NetworkInterfacesV2Client
	securityGroups    SecurityGroupsV2Client
	securityRules     SecurityRulesV2Client
	elasticIPs        ElasticIPsV2Client
	vpcPeerings       VPCPeeringsV2Client
}

var _ NetworkV2Client = (*networkV2ClientImpl)(nil)

func (c *networkV2ClientImpl) VPCs() VPCsV2Client       { return c.vpcs }
func (c *networkV2ClientImpl) Subnets() SubnetsV2Client { return c.subnets }
func (c *networkV2ClientImpl) Routers() RoutersV2Client { return c.routers }
func (c *networkV2ClientImpl) InternetGateways() InternetGatewaysV2Client {
	return c.internetGateways
}
func (c *networkV2ClientImpl) NetworkInterfaces() NetworkInterfacesV2Client {
	return c.networkInterfaces
}
func (c *networkV2ClientImpl) SecurityGroups() SecurityGroupsV2Client { return c.securityGroups }
func (c *networkV2ClientImpl) SecurityRules() SecurityRulesV2Client   { return c.securityRules }
func (c *networkV2ClientImpl) ElasticIPs() ElasticIPsV2Client         { return c.elasticIPs }
func (c *networkV2ClientImpl) VPCPeerings() VPCPeeringsV2Client       { return c.vpcPeerings }

// crudV2Client is the CRUD surface shared by the V2 service clients. parent is
// the scope of the collection: the project for VPCs, Network Interfaces,
// Security Groups, Elastic IPs and VPC Peerings; the VPC for Subnets and
// Routers; the Router for Internet Gateways; the Security Group for Rules.
type crudV2Client[W Wrapper] interface {
	List(ctx context.Context, parent Ref, opts ...CallOption) (*List[W], error)
	Get(ctx context.Context, ref Ref, opts ...CallOption) (W, error)
	Create(ctx context.Context, w W, opts ...CallOption) (W, error)
	Update(ctx context.Context, w W, opts ...CallOption) (W, error)
	Delete(ctx context.Context, ref Ref, opts ...CallOption) error
}

type VPCsV2Client interface {
	crudV2Client[*VPCV2]
}
type SubnetsV2Client interface {
	crudV2Client[*SubnetV2]
}
type RoutersV2Client interface {
	crudV2Client[*RouterV2]
}
type InternetGatewaysV2Client interface {
	crudV2Client[*InternetGatewayV2]
}
type NetworkInterfacesV2Client interface {
	crudV2Client[*NetworkInterfaceV2]
}
type SecurityGroupsV2Client interface {
	crudV2Client[*SecurityGroupV2]
}

// SecurityRulesV2Client has no Update: V2 rules are immutable (create or delete).
type SecurityRulesV2Client interface {
	List(ctx context.Context, securityGroup Ref, opts ...CallOption) (*List[*SecurityRuleV2], error)
	Get(ctx context.Context, ref Ref, opts ...CallOption) (*SecurityRuleV2, error)
	Create(ctx context.Context, r *SecurityRuleV2, opts ...CallOption) (*SecurityRuleV2, error)
	Delete(ctx context.Context, ref Ref, opts ...CallOption) error
}
type ElasticIPsV2Client interface {
	crudV2Client[*ElasticIPV2]
}
type VPCPeeringsV2Client interface {
	crudV2Client[*VPCPeeringV2]
}

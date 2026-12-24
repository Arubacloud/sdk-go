// Package networkv2 provides the low-level HTTP clients for the Network V2
// API (Aruba.Network, api-version=2.0).
package networkv2

// Collection segments follow the server-canonical lowerCamelCase rule (see
// internal/clients/network/path.go). Each resource is described by the chain
// of collection segments under /projects/{projectId}/providers/Aruba.Network;
// the IDs are interleaved in the same order.
var (
	VPCSegments              = []string{"vpcs"}
	SubnetSegments           = []string{"vpcs", "subnets"}
	RouterSegments           = []string{"vpcs", "routers"}
	InternetGatewaySegments  = []string{"vpcs", "routers", "internetGateways"}
	NetworkInterfaceSegments = []string{"networkInterfaces"}
	SecurityGroupSegments    = []string{"securityGroups"}
	SecurityRuleSegments     = []string{"securityGroups", "securityRules"}
	ElasticIPSegments        = []string{"elasticIps"}
	VPCPeeringSegments       = []string{"vpcPeerings"}
)

// ProviderPrefix is the path prefix shared by every V2 network resource.
const ProviderPrefix = "/projects/%s/providers/Aruba.Network"

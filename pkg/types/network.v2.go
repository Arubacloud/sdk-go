package types

import "encoding/json"

// Network V2 wire types (Aruba.Network, api-version=2.0).
//
// The V2 contract is a separate resource family from V1: resources are
// addressed by the same provider (Aruba.Network) but with api-version=2.0 and
// new collections (routers, internetGateways, networkInterfaces). V1 and V2
// resources cannot reference each other (the server answers
// NETWORK.REFERENCE.VERSION_MISMATCH).
//
// Rules shared by every V2 resource:
//   - body is { metadata, properties }; metadata carries name and tags only
//     (no description: a field absent from V1 is not added in V2);
//   - references between resources are { "uri": "..." } objects;
//   - every response carries properties.linkedResources (read-only).

// GatewayMode selects how a V2 subnet gateway is assigned.
type GatewayMode string

const (
	// GatewayModeAuto lets the server pick the gateway IP (first usable address of the CIDR).
	GatewayModeAuto GatewayMode = "Auto"
	// GatewayModeExplicit uses the IP supplied in Gateway.IP.
	GatewayModeExplicit GatewayMode = "Explicit"
	// GatewayModeNone creates an isolated subnet without a default gateway.
	GatewayModeNone GatewayMode = "None"
)

// RouterEdition is the V2 router edition. Only Basic is accepted in the first
// release; Advanced is rejected with 400 NETWORK.ROUTER.EDITION_NOT_SUPPORTED.
type RouterEdition string

const (
	RouterEditionBasic    RouterEdition = "Basic"
	RouterEditionAdvanced RouterEdition = "Advanced"
)

// ExternalNetworkKind selects the external network of a V2 Internet Gateway.
type ExternalNetworkKind string

const (
	// ExternalNetworkKindPlatform is the shared platform network (default).
	ExternalNetworkKindPlatform ExternalNetworkKind = "Platform"
	// ExternalNetworkKindDedicated is a Dedicated Network of the project (not in the first release).
	ExternalNetworkKindDedicated ExternalNetworkKind = "Dedicated"
)

// IPVersion is the IP family of a V2 security rule.
type IPVersion string

const (
	IPVersionIPv4 IPVersion = "IPv4"
	IPVersionIPv6 IPVersion = "IPv6"
)

// ---------------------------------------------------------------------------
// VPC
// ---------------------------------------------------------------------------

// SubnetPrefixLengthCommon bounds the prefix length of subnets carved from a V2 VPC.
type SubnetPrefixLengthCommon struct {
	Min     *int32 `json:"min,omitempty"`
	Max     *int32 `json:"max,omitempty"`
	Default *int32 `json:"default,omitempty"`
}

// AddressSpaceIPv4Common is the IPv4 address space of a V2 VPC.
type AddressSpaceIPv4Common struct {
	CIDR               string                    `json:"cidr"`
	SubnetPrefixLength *SubnetPrefixLengthCommon `json:"subnetPrefixLength,omitempty"`
}

// AddressSpaceCommon is the address space of a V2 VPC (IPv4 only in the first release).
type AddressSpaceCommon struct {
	IPv4 *AddressSpaceIPv4Common `json:"ipv4,omitempty"`
}

type VPCV2PropertiesRequest struct {
	AddressSpace AddressSpaceCommon `json:"addressSpace"`
	BillingPlan  *BillingPlanCommon `json:"billingPlan,omitempty"`
}

type VPCV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon   `json:"linkedResources,omitempty"`
	AddressSpace    *AddressSpaceCommon      `json:"addressSpace,omitempty"`
	BillingPlan     *BillingPlanCommon       `json:"billingPlan,omitempty"`
	Router          *ReferenceResourceCommon `json:"router,omitempty"`
}

type VPCV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties VPCV2PropertiesRequest          `json:"properties"`
}

type VPCV2Response struct {
	Metadata   ResourceMetadataResponse `json:"metadata"`
	Properties VPCV2PropertiesResponse  `json:"properties"`
	Status     ResourceStatusResponse   `json:"status,omitempty"`
}

type VPCV2ListResponse struct {
	ListResponse
	Values []VPCV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// Subnet
// ---------------------------------------------------------------------------

type SubnetV2GatewayCommon struct {
	Mode GatewayMode `json:"mode"`
	IP   *string     `json:"ip,omitempty"`
}

type SubnetV2AllocationRangeCommon struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type SubnetV2HostRouteCommon struct {
	Destination string `json:"destination"`
	NextHop     string `json:"nextHop"`
}

type SubnetV2DHCPCommon struct {
	AllocationRanges []SubnetV2AllocationRangeCommon `json:"allocationRanges,omitempty"`
	DNSServers       []string                        `json:"dnsServers,omitempty"`
	HostRoutes       []SubnetV2HostRouteCommon       `json:"hostRoutes,omitempty"`
}

type SubnetV2RouterInterfaceResponse struct {
	IP *string `json:"ip,omitempty"`
}

type SubnetV2PropertiesRequest struct {
	CIDR    string                   `json:"cidr"`
	Gateway *SubnetV2GatewayCommon   `json:"gateway,omitempty"`
	Router  *ReferenceResourceCommon `json:"router,omitempty"`
	DHCP    *SubnetV2DHCPCommon      `json:"dhcp,omitempty"`
}

type SubnetV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon           `json:"linkedResources,omitempty"`
	CIDR            string                           `json:"cidr,omitempty"`
	Gateway         *SubnetV2GatewayCommon           `json:"gateway,omitempty"`
	Router          *ReferenceResourceCommon         `json:"router,omitempty"`
	RouterInterface *SubnetV2RouterInterfaceResponse `json:"routerInterface,omitempty"`
	DHCP            *SubnetV2DHCPCommon              `json:"dhcp,omitempty"`
}

type SubnetV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties SubnetV2PropertiesRequest       `json:"properties"`
}

type SubnetV2Response struct {
	Metadata   ResourceMetadataResponse   `json:"metadata"`
	Properties SubnetV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse     `json:"status,omitempty"`
}

type SubnetV2ListResponse struct {
	ListResponse
	Values []SubnetV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// Router
// ---------------------------------------------------------------------------

type RouterV2PropertiesRequest struct {
	Edition RouterEdition `json:"edition"`
}

type RouterV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon    `json:"linkedResources,omitempty"`
	Edition         RouterEdition             `json:"edition,omitempty"`
	Subnets         []ReferenceResourceCommon `json:"subnets,omitempty"`
	InternetGateway *ReferenceResourceCommon  `json:"internetGateway,omitempty"`
}

type RouterV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties RouterV2PropertiesRequest       `json:"properties"`
}

type RouterV2Response struct {
	Metadata   ResourceMetadataResponse   `json:"metadata"`
	Properties RouterV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse     `json:"status,omitempty"`
}

type RouterV2ListResponse struct {
	ListResponse
	Values []RouterV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// Internet Gateway
// ---------------------------------------------------------------------------

type ExternalNetworkCommon struct {
	Kind ExternalNetworkKind `json:"kind"`
	URI  *string             `json:"uri,omitempty"`
	IP   *string             `json:"ip,omitempty"`
}

type InternetGatewayV2PropertiesRequest struct {
	ExternalNetwork *ExternalNetworkCommon `json:"externalNetwork,omitempty"`
	BillingPlan     *BillingPlanCommon     `json:"billingPlan,omitempty"`
}

type InternetGatewayV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon `json:"linkedResources,omitempty"`
	ExternalNetwork *ExternalNetworkCommon `json:"externalNetwork,omitempty"`
	BillingPlan     *BillingPlanCommon     `json:"billingPlan,omitempty"`
}

type InternetGatewayV2Request struct {
	Metadata   RegionalResourceMetadataRequest    `json:"metadata"`
	Properties InternetGatewayV2PropertiesRequest `json:"properties"`
}

type InternetGatewayV2Response struct {
	Metadata   ResourceMetadataResponse            `json:"metadata"`
	Properties InternetGatewayV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse              `json:"status,omitempty"`
}

type InternetGatewayV2ListResponse struct {
	ListResponse
	Values []InternetGatewayV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// Network Interface
// ---------------------------------------------------------------------------

type NetworkInterfaceV2PropertiesRequest struct {
	Subnet         ReferenceResourceCommon   `json:"subnet"`
	PrivateIP      *string                   `json:"privateIp,omitempty"`
	PortSecurity   *bool                     `json:"portSecurity,omitempty"`
	SecurityGroups []ReferenceResourceCommon `json:"securityGroups,omitempty"`
}

type NetworkInterfaceV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon    `json:"linkedResources,omitempty"`
	Subnet          *ReferenceResourceCommon  `json:"subnet,omitempty"`
	PrivateIP       *string                   `json:"privateIp,omitempty"`
	PortSecurity    *bool                     `json:"portSecurity,omitempty"`
	SecurityGroups  []ReferenceResourceCommon `json:"securityGroups,omitempty"`
}

type NetworkInterfaceV2Request struct {
	Metadata   RegionalResourceMetadataRequest     `json:"metadata"`
	Properties NetworkInterfaceV2PropertiesRequest `json:"properties"`
}

type NetworkInterfaceV2Response struct {
	Metadata   ResourceMetadataResponse             `json:"metadata"`
	Properties NetworkInterfaceV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse               `json:"status,omitempty"`
}

type NetworkInterfaceV2ListResponse struct {
	ListResponse
	Values []NetworkInterfaceV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// Security Group and Security Rule
// ---------------------------------------------------------------------------

// SecurityGroupV2PropertiesRequest is empty in the first release: stateful is
// read-only in the first release.
type SecurityGroupV2PropertiesRequest struct{}

type SecurityGroupV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon   `json:"linkedResources,omitempty"`
	Stateful        *bool                    `json:"stateful,omitempty"`
	Rules           []SecurityRuleV2Response `json:"rules,omitempty"`
}

type SecurityGroupV2Request struct {
	Metadata   RegionalResourceMetadataRequest  `json:"metadata"`
	Properties SecurityGroupV2PropertiesRequest `json:"properties"`
}

type SecurityGroupV2Response struct {
	Metadata   ResourceMetadataResponse          `json:"metadata"`
	Properties SecurityGroupV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse            `json:"status,omitempty"`
}

type SecurityGroupV2ListResponse struct {
	ListResponse
	Values []SecurityGroupV2Response `json:"values"`
}

type PortRangeCommon struct {
	From int32 `json:"from"`
	To   int32 `json:"to"`
}

type ICMPCommon struct {
	Type *int32 `json:"type,omitempty"`
	Code *int32 `json:"code,omitempty"`
}

// SecurityRuleV2RemoteCommon selects the remote side of a rule: exactly one of
// CIDR or SecurityGroup.
type SecurityRuleV2RemoteCommon struct {
	CIDR          *string                  `json:"cidr,omitempty"`
	SecurityGroup *ReferenceResourceCommon `json:"securityGroup,omitempty"`
}

// SecurityRuleV2PropertiesCommon is used on both sides: rules are immutable
// (create or delete only), so request and response carry the same fields.
type SecurityRuleV2PropertiesCommon struct {
	Direction RuleDirection               `json:"direction,omitempty"`
	IPVersion IPVersion                   `json:"ipVersion,omitempty"`
	Protocol  RuleProtocol                `json:"protocol,omitempty"`
	Ports     *PortRangeCommon            `json:"ports,omitempty"`
	ICMP      *ICMPCommon                 `json:"icmp,omitempty"`
	Remote    *SecurityRuleV2RemoteCommon `json:"remote,omitempty"`
}

type SecurityRuleV2PropertiesResponse struct {
	SecurityRuleV2PropertiesCommon
	LinkedResources []LinkedResourceCommon `json:"linkedResources,omitempty"`
}

type SecurityRuleV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties SecurityRuleV2PropertiesCommon  `json:"properties"`
}

type SecurityRuleV2Response struct {
	Metadata   ResourceMetadataResponse         `json:"metadata"`
	Properties SecurityRuleV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse           `json:"status,omitempty"`
}

type SecurityRuleV2ListResponse struct {
	ListResponse
	Values []SecurityRuleV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// Elastic IP
// ---------------------------------------------------------------------------

type ElasticIPV2AssociationCommon struct {
	Interface *ReferenceResourceCommon `json:"interface,omitempty"`
}

type ElasticIPV2PropertiesRequest struct {
	InternetGateway ReferenceResourceCommon       `json:"internetGateway"`
	Association     *ElasticIPV2AssociationCommon `json:"association,omitempty"`
	BillingPlan     *BillingPlanCommon            `json:"billingPlan,omitempty"`
	// Disassociate sends "association": null (PUT only): the server reads an
	// omitted association as unchanged and an explicit null as disassociate.
	Disassociate bool `json:"-"`
}

// MarshalJSON writes "association": null when Disassociate is set and no
// association is given; otherwise the default encoding (association omitted
// when nil).
func (p ElasticIPV2PropertiesRequest) MarshalJSON() ([]byte, error) {
	type plain ElasticIPV2PropertiesRequest
	if !p.Disassociate || p.Association != nil {
		return json.Marshal(plain(p))
	}
	return json.Marshal(struct {
		plain
		Association *ElasticIPV2AssociationCommon `json:"association"`
	}{plain: plain(p)})
}

type ElasticIPV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon        `json:"linkedResources,omitempty"`
	InternetGateway *ReferenceResourceCommon      `json:"internetGateway,omitempty"`
	Association     *ElasticIPV2AssociationCommon `json:"association,omitempty"`
	Address         *string                       `json:"address,omitempty"`
	BillingPlan     *BillingPlanCommon            `json:"billingPlan,omitempty"`
}

type ElasticIPV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties ElasticIPV2PropertiesRequest    `json:"properties"`
}

type ElasticIPV2Response struct {
	Metadata   ResourceMetadataResponse      `json:"metadata"`
	Properties ElasticIPV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse        `json:"status,omitempty"`
}

type ElasticIPV2ListResponse struct {
	ListResponse
	Values []ElasticIPV2Response `json:"values"`
}

// ---------------------------------------------------------------------------
// VPC Peering
// ---------------------------------------------------------------------------

type VPCPeeringV2PropertiesRequest struct {
	VPC1        ReferenceResourceCommon `json:"vpc1"`
	VPC2        ReferenceResourceCommon `json:"vpc2"`
	BillingPlan *BillingPlanCommon      `json:"billingPlan,omitempty"`
}

type VPCPeeringV2PropertiesResponse struct {
	LinkedResources []LinkedResourceCommon   `json:"linkedResources,omitempty"`
	VPC1            *ReferenceResourceCommon `json:"vpc1,omitempty"`
	VPC2            *ReferenceResourceCommon `json:"vpc2,omitempty"`
	BillingPlan     *BillingPlanCommon       `json:"billingPlan,omitempty"`
}

type VPCPeeringV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties VPCPeeringV2PropertiesRequest   `json:"properties"`
}

type VPCPeeringV2Response struct {
	Metadata   ResourceMetadataResponse       `json:"metadata"`
	Properties VPCPeeringV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse         `json:"status,omitempty"`
}

type VPCPeeringV2ListResponse struct {
	ListResponse
	Values []VPCPeeringV2Response `json:"values"`
}

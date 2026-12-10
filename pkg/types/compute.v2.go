package types

// Aruba.Compute 2.0 (api-version=2.0): Cloud Server on Network V2. The only
// network reference is the list of Network V2 network interfaces: subnet, VPC
// and security groups belong to the interface, and the Elastic IP is
// associated with the interface through the Network API. Interfaces may sit
// in different VPCs of the same project, so VPC and private address are
// reported per interface, not per server.

// CloudServerV2NetworkInterfaceRequest references an existing Network V2
// network interface.
type CloudServerV2NetworkInterfaceRequest struct {
	URI string `json:"uri"`
}

// CloudServerV2PropertiesRequest is the body of POST and PUT (the PUT carries
// the whole resource). DataCenter, BootVolume, KeyPair and UserData are
// immutable; FlavorName and NetworkInterfaces can change on Update.
type CloudServerV2PropertiesRequest struct {
	DataCenter        *Zone                                  `json:"dataCenter,omitempty"`
	FlavorName        *CloudServerFlavor                     `json:"flavorName,omitempty"`
	BootVolume        *ReferenceResourceCommon               `json:"bootVolume,omitempty"`
	KeyPair           *ReferenceResourceCommon               `json:"keyPair,omitempty"`
	NetworkInterfaces []CloudServerV2NetworkInterfaceRequest `json:"networkInterfaces"`
	UserData          *string                                `json:"userData,omitempty"`
	BillingPlan       *BillingPlanCommon                     `json:"billingPlan,omitempty"`
}

type CloudServerV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties CloudServerV2PropertiesRequest  `json:"properties"`
}

// CloudServerV2NetworkInterfaceResponse is a connected interface (read-only):
// VPC, subnet and private address are derived from the interface.
type CloudServerV2NetworkInterfaceResponse struct {
	URI        *string                    `json:"uri,omitempty"`
	VPC        *ReferenceResourceResponse `json:"vpc,omitempty"`
	Subnet     *ReferenceResourceResponse `json:"subnet,omitempty"`
	PrivateIP  *string                    `json:"privateIp,omitempty"`
	MacAddress *string                    `json:"macAddress,omitempty"`
	IPs        []string                   `json:"ips,omitempty"`
}

type CloudServerV2PropertiesResponse struct {
	LinkedResources   []LinkedResourceCommon                  `json:"linkedResources,omitempty"`
	DataCenter        *string                                 `json:"dataCenter,omitempty"`
	Flavor            *CloudServerFlavorResponse              `json:"flavor,omitempty"`
	BootVolume        *ReferenceResourceResponse              `json:"bootVolume,omitempty"`
	KeyPair           *ReferenceResourceResponse              `json:"keyPair,omitempty"`
	NetworkInterfaces []CloudServerV2NetworkInterfaceResponse `json:"networkInterfaces,omitempty"`
	BillingPlan       *BillingPlanCommon                      `json:"billingPlan,omitempty"`
}

type CloudServerV2Response struct {
	Metadata   ResourceMetadataResponse        `json:"metadata"`
	Properties CloudServerV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse          `json:"status,omitempty"`
}

type CloudServerV2ListResponse struct {
	ListResponse
	Values []CloudServerV2Response `json:"values"`
}

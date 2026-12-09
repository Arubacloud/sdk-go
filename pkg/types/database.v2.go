package types

// Aruba.Database 2.0 (api-version=2.0): DBaaS on Network V2. The networking
// block references existing Network V2 resources; the VPC is derived from the
// subnet and is not part of the request.

// DBaaSV2NetworkInterfaceRequest exposes node i with an Elastic IP: entry i
// associates its Elastic IP with the interface of node i.
type DBaaSV2NetworkInterfaceRequest struct {
	ElasticIPURI string `json:"elasticIpUri"`
}

// DBaaSV2NetworkingRequest is the networking block. SubnetURI and
// SecurityGroupURI are required and immutable (a PUT must send the same
// values); NetworkInterfaces can change on Update.
type DBaaSV2NetworkingRequest struct {
	SubnetURI         string                           `json:"subnetUri"`
	SecurityGroupURI  string                           `json:"securityGroupUri"`
	NetworkInterfaces []DBaaSV2NetworkInterfaceRequest `json:"networkInterfaces"`
}

type DBaaSV2PropertiesRequest struct {
	DataCenter  *Zone                    `json:"dataCenter,omitempty"`
	Engine      *DBaaSEngineRequest      `json:"engine,omitempty"`
	Flavor      *DBaaSFlavorRequest      `json:"flavor,omitempty"`
	Storage     *DBaaSStorageRequest     `json:"storage,omitempty"`
	BillingPlan *BillingPlanCommon       `json:"billingPlan,omitempty"`
	Networking  DBaaSV2NetworkingRequest `json:"networking"`
	Autoscaling *DBaaSAutoscalingRequest `json:"autoscaling,omitempty"`
}

type DBaaSV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties DBaaSV2PropertiesRequest        `json:"properties"`
}

// DBaaSV2NetworkInterfaceResponse is the interface of a node (read-only).
type DBaaSV2NetworkInterfaceResponse struct {
	URI       *string                    `json:"uri,omitempty"`
	PrivateIP *string                    `json:"privateIp,omitempty"`
	ElasticIP *ReferenceResourceResponse `json:"elasticIp,omitempty"`
}

type DBaaSV2NetworkingResponse struct {
	VPC               *ReferenceResourceResponse        `json:"vpc,omitempty"`
	Subnet            *ReferenceResourceResponse        `json:"subnet,omitempty"`
	SecurityGroup     *ReferenceResourceResponse        `json:"securityGroup,omitempty"`
	NetworkInterfaces []DBaaSV2NetworkInterfaceResponse `json:"networkInterfaces,omitempty"`
}

type DBaaSV2PropertiesResponse struct {
	LinkedResources  []LinkedResourceCommon     `json:"linkedResources,omitempty"`
	Engine           *DBaaSEngineResponse       `json:"engine,omitempty"`
	DataCenter       *string                    `json:"dataCenter,omitempty"`
	PrivateIPAddress *string                    `json:"privateIpAddress,omitempty"`
	Flavor           *DBaaSFlavorResponse       `json:"flavor,omitempty"`
	Networking       *DBaaSV2NetworkingResponse `json:"networking,omitempty"`
	Storage          *DBaaSStorageResponse      `json:"storage,omitempty"`
	BillingPlan      *BillingPlanCommon         `json:"billingPlan,omitempty"`
	Autoscaling      *DBaaSAutoscalingResponse  `json:"autoscaling,omitempty"`
}

type DBaaSV2Response struct {
	Metadata   ResourceMetadataResponse  `json:"metadata"`
	Properties DBaaSV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse    `json:"status,omitempty"`
}

type DBaaSV2ListResponse struct {
	ListResponse
	Values []DBaaSV2Response `json:"values"`
}

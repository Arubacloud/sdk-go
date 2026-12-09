package types

// Aruba.Container 2.0 (api-version=2.0): KaaS and Container Registry on
// Network V2. Network references point to existing Network V2 resources; the
// VPC is derived from the subnet and is not part of the request.

// ---- KaaS ----

// KaaSV2NetworkRequest is the network section of a KaaS 2.0 cluster. All three
// references are existing Network V2 resources created beforehand:
//   - Subnet: the subnet where the load balancers of LoadBalancer Services are
//     created (same name as in 1.x);
//   - NodeCIDR: the subnet of the cluster nodes, in the VPC of Subnet (same
//     name as in 1.x, but it is now a subnet reference, not a CIDR to create);
//   - SecurityGroup: the security group applied to the cluster nodes.
type KaaSV2NetworkRequest struct {
	Subnet        ReferenceResourceCommon `json:"subnet"`
	NodeCIDR      ReferenceResourceCommon `json:"nodeCidr"`
	SecurityGroup ReferenceResourceCommon `json:"securityGroup"`
}

// KaaSV2KubernetesVersionRequest is the Kubernetes version; UpgradeDate is
// accepted only on Update.
type KaaSV2KubernetesVersionRequest struct {
	Value       KubernetesVersion `json:"value"`
	UpgradeDate *string           `json:"upgradeDate,omitempty"`
}

// KaaSV2PropertiesRequest serves both Create and Update. Preset, Network,
// PodCIDR and Identity are create-only and must be omitted on Update.
type KaaSV2PropertiesRequest struct {
	Preset                 *bool                                        `json:"preset,omitempty"`
	Network                *KaaSV2NetworkRequest                        `json:"network,omitempty"`
	PodCIDR                *string                                      `json:"podCidr,omitempty"`
	KubernetesVersion      KaaSV2KubernetesVersionRequest               `json:"kubernetesVersion"`
	NodePools              []NodePoolPropertiesRequest                  `json:"nodePools"`
	HA                     *bool                                        `json:"ha,omitempty"`
	Storage                *StorageKubernetesCommon                     `json:"storage,omitempty"`
	BillingPlan            *BillingPlanCommon                           `json:"billingPlan,omitempty"`
	Identity               *KaaSIdentityPropertiesRequest               `json:"identity,omitempty"`
	APIServerAccessProfile *KaaSAPIServerAccessProfilePropertiesRequest `json:"apiServerAccessProfile,omitempty"`
}

type KaaSV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties KaaSV2PropertiesRequest         `json:"properties"`
}

// KaaSV2NodeCIDRResponse is the node subnet; Address is its CIDR (read-only).
type KaaSV2NodeCIDRResponse struct {
	URI     *string `json:"uri,omitempty"`
	Address *string `json:"address,omitempty"`
}

type KaaSV2NetworkResponse struct {
	Subnet        *ReferenceResourceResponse `json:"subnet,omitempty"`
	NodeCIDR      *KaaSV2NodeCIDRResponse    `json:"nodeCidr,omitempty"`
	SecurityGroup *ReferenceResourceResponse `json:"securityGroup,omitempty"`
}

type KaaSV2PropertiesResponse struct {
	LinkedResources        []LinkedResourceCommon                    `json:"linkedResources,omitempty"`
	Preset                 bool                                      `json:"preset"`
	VPC                    *ReferenceResourceResponse                `json:"vpc,omitempty"`
	Network                *KaaSV2NetworkResponse                    `json:"network,omitempty"`
	KubernetesVersion      KubernetesVersionInfoResponse             `json:"kubernetesVersion"`
	NodePools              []NodePoolPropertiesResponse              `json:"nodePools,omitempty"`
	PodCIDR                *PodCIDRPropertiesResponse                `json:"podcidr,omitempty"`
	HA                     *bool                                     `json:"ha,omitempty"`
	Storage                *StorageKubernetesCommon                  `json:"storage,omitempty"`
	BillingPlan            *BillingPlanCommon                        `json:"billingPlan,omitempty"`
	ManagementIP           *string                                   `json:"managementIp,omitempty"`
	OpenstackProject       *OpenstackProjectResponse                 `json:"openstackProject,omitempty"`
	Identity               *IdentityPropertiesResponse               `json:"identity,omitempty"`
	APIServerAccessProfile *APIServerAccessProfilePropertiesResponse `json:"apiServerAccessProfile,omitempty"`
}

type KaaSV2Response struct {
	Metadata   ResourceMetadataResponse `json:"metadata"`
	Properties KaaSV2PropertiesResponse `json:"properties"`
	Status     ResourceStatusResponse   `json:"status,omitempty"`
}

type KaaSV2ListResponse struct {
	ListResponse
	Values []KaaSV2Response `json:"values"`
}

// ---- Container Registry ----

// RegistryV2PropertiesRequest serves both Create and Update. On Create the
// network references are existing Network V2 resources: Subnet (its VPC is
// the VPC of the registry), SecurityGroup (project scoped) and, optionally,
// PublicIP (a free Elastic IP). On Update only BillingPlan, PublicIP and Size
// are accepted: PublicIP omitted removes the Elastic IP, and an Elastic IP
// cannot be replaced by another one.
type RegistryV2PropertiesRequest struct {
	Preset        *bool                    `json:"preset,omitempty"`
	Subnet        *ReferenceResourceCommon `json:"subnet,omitempty"`
	SecurityGroup *ReferenceResourceCommon `json:"securityGroup,omitempty"`
	PublicIP      *ReferenceResourceCommon `json:"publicIp,omitempty"`
	BlockStorage  *ReferenceResourceCommon `json:"blockStorage,omitempty"`
	BillingPlan   *BillingPlanCommon       `json:"billingPlan,omitempty"`
	AdminUser     *UserCredentialCommon    `json:"adminUser,omitempty"`
	Size          *string                  `json:"size,omitempty"`
}

type RegistryV2Request struct {
	Metadata   RegionalResourceMetadataRequest `json:"metadata"`
	Properties RegistryV2PropertiesRequest     `json:"properties"`
}

// RegistryV2NetworkInterfaceResponse is the network interface of the
// registry on its subnet (read-only, may be absent).
type RegistryV2NetworkInterfaceResponse struct {
	URI       *string `json:"uri,omitempty"`
	PrivateIP *string `json:"privateIp,omitempty"`
}

type RegistryV2PropertiesResponse struct {
	LinkedResources  []LinkedResourceCommon              `json:"linkedResources,omitempty"`
	Preset           bool                                `json:"preset"`
	VPC              *ReferenceResourceResponse          `json:"vpc,omitempty"`
	Subnet           *ReferenceResourceResponse          `json:"subnet,omitempty"`
	SecurityGroup    *ReferenceResourceResponse          `json:"securityGroup,omitempty"`
	PublicIP         *ReferenceResourceResponse          `json:"publicIp,omitempty"`
	BlockStorage     *ReferenceResourceResponse          `json:"blockStorage,omitempty"`
	NetworkInterface *RegistryV2NetworkInterfaceResponse `json:"networkInterface,omitempty"`
	BillingPlan      *BillingPlanCommon                  `json:"billingPlan,omitempty"`
	AdminUser        *UserCredentialCommon               `json:"adminUser,omitempty"`
	Size             *string                             `json:"size,omitempty"`
}

type RegistryV2Response struct {
	Metadata   ResourceMetadataResponse       `json:"metadata"`
	Properties RegistryV2PropertiesResponse   `json:"properties"`
	Data       *ContainerRegistryDataResponse `json:"data,omitempty"`
	Status     ResourceStatusResponse         `json:"status,omitempty"`
}

type RegistryV2ListResponse struct {
	ListResponse
	Values []RegistryV2Response `json:"values"`
}

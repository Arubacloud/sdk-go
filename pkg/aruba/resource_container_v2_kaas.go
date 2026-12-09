package aruba

import (
	"context"

	"github.com/Arubacloud/sdk-go/internal/clients/container"
	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ContainerV2Client exposes the Aruba.Container 2.0 resources
// (api-version=2.0), which reference Network V2 resources only. The 1.x
// resources of FromContainer() keep referencing Network V1.
type ContainerV2Client interface {
	KaaS() KaaSV2Client
	Registry() RegistryV2Client
}

type containerV2ClientImpl struct {
	kaas     KaaSV2Client
	registry RegistryV2Client
}

var _ ContainerV2Client = (*containerV2ClientImpl)(nil)

func (c *containerV2ClientImpl) KaaS() KaaSV2Client         { return c.kaas }
func (c *containerV2ClientImpl) Registry() RegistryV2Client { return c.registry }

type KaaSV2Client interface {
	crudV2Client[*KaaSV2]
	// DownloadKubeconfig returns the kubeconfig of the cluster (the content
	// as returned by the API, base64-encoded YAML).
	DownloadKubeconfig(ctx context.Context, ref Ref, opts ...CallOption) ([]byte, error)
}

type kaasV2Adapter struct {
	*networkV2Adapter[*KaaSV2, types.KaaSV2Request, types.KaaSV2Response, types.KaaSV2ListResponse]
	download func(ctx context.Context, projectID, kaasID string, params *types.RequestParameters) (*types.Response[types.KaaSKubeconfigResponse], error)
}

func (a *kaasV2Adapter) DownloadKubeconfig(ctx context.Context, ref Ref, opts ...CallOption) ([]byte, error) {
	ids, err := v2IDsFromRef(ref, a.ownSegs())
	if err != nil {
		return nil, err
	}
	co := applyCallOptions(opts)
	params := co.toRequestParameters()
	if params == nil {
		params = &types.RequestParameters{}
	}
	if params.APIVersion == nil {
		v := "2.0"
		params.APIVersion = &v
	}
	resp, err := a.download(ctx, ids[0], ids[1], params)
	if err != nil {
		return nil, err
	}
	if err := httpErrorOf(resp); err != nil {
		return nil, err
	}
	if resp == nil || resp.Data == nil {
		return nil, nil
	}
	return []byte(resp.Data.Content), nil
}

// containerV2Prefix is the path prefix of the Aruba.Container resources.
const containerV2Prefix = "/projects/%s/providers/Aruba.Container"

func buildContainerV2Client(rest *restclient.Client) ContainerV2Client {
	k := &kaasV2Adapter{networkV2Adapter: newKaaSV2Adapter(rest)}
	if rest != nil {
		k.download = container.NewKaaSClientImpl(rest).DownloadKubeconfig
	}
	return &containerV2ClientImpl{kaas: k, registry: newRegistryV2Adapter(rest)}
}

// ---- Wrapper ----

// KaaSV2 is a KaaS 2.0 cluster on Network V2. The network section references
// three existing Network V2 resources, created beforehand (for example with
// Terraform): the API creates only the cluster and never creates or deletes
// them. The VPC of the cluster is the VPC of the load balancer subnet.
//
//	k := aruba.NewKaaSV2().Named("k8s-prod").InProject(project).InRegion(aruba.RegionITBGBergamo).
//		WithSubnet(lbSubnet).WithNodeSubnet(nodeSubnet).WithSecurityGroup(sg).
//		WithKubernetesVersion("1.33.2").
//		WithNodePools(aruba.NewNodePool().Named("pool-1").WithCount(3).OfInstance("K2A4").InZone("ITBG-1")).
//		BilledBy(aruba.BillingPeriodHour)
//
// Network, pod CIDR and identity are fixed at creation: Update sends only
// tags, Kubernetes version, node pools, HA, storage, billing and API server
// access profile.
type KaaSV2 struct {
	networkV2Mixin

	subnetURI        string
	nodeSubnetURI    string
	securityGroupURI string
	podCIDR          *string
	version          KubernetesVersion
	upgradeDate      *string
	nodePools        []*NodePool
	ha               *bool
	storageMax       *int32
	billingPeriod    *BillingPeriod
	identityID       *string
	identitySecret   *string
	privateCluster   *bool
	authorizedRanges *[]string
	response         *types.KaaSV2Response
}

// NewKaaSV2 returns a fresh *KaaSV2.
func NewKaaSV2() *KaaSV2 { return &KaaSV2{} }

func (k *KaaSV2) Named(n string) *KaaSV2 { k.named(n); return k }

func (k *KaaSV2) Tagged(ts ...string) *KaaSV2 {
	for _, t := range ts {
		k.addTag(t)
	}
	return k
}

func (k *KaaSV2) Untagged(ts ...string) *KaaSV2 {
	for _, t := range ts {
		k.removeTag(t)
	}
	return k
}

func (k *KaaSV2) RetaggedAs(ts ...string) *KaaSV2 { k.replaceTags(ts...); return k }

// InProject binds the cluster to its project. Required before Create.
func (k *KaaSV2) InProject(p Ref) *KaaSV2 { k.inParent("InProject", p, "projects"); return k }

func (k *KaaSV2) InRegion(r Region) *KaaSV2 { k.inRegion(r); return k }

// WithSubnet sets network.subnet: the existing Network V2 subnet where the
// load balancers of LoadBalancer Services are created. Its VPC is the VPC of
// the cluster. Required, immutable.
func (k *KaaSV2) WithSubnet(subnet Ref) *KaaSV2 {
	if uri, ok := k.refURI("WithSubnet", subnet); ok {
		k.subnetURI = uri
	}
	return k
}

// WithNodeSubnet sets network.nodeCidr: the existing Network V2 subnet of the
// cluster nodes, in the VPC of the load balancer subnet. The wire name is
// nodeCidr as in 1.x; the node CIDR is the CIDR of this subnet. Required,
// immutable.
func (k *KaaSV2) WithNodeSubnet(subnet Ref) *KaaSV2 {
	if uri, ok := k.refURI("WithNodeSubnet", subnet); ok {
		k.nodeSubnetURI = uri
	}
	return k
}

// WithSecurityGroup sets network.securityGroup: the existing Network V2
// security group applied to the cluster nodes. Required, immutable.
func (k *KaaSV2) WithSecurityGroup(sg Ref) *KaaSV2 {
	if uri, ok := k.refURI("WithSecurityGroup", sg); ok {
		k.securityGroupURI = uri
	}
	return k
}

// WithPodCIDR sets the pod CIDR. Optional (server default), immutable.
func (k *KaaSV2) WithPodCIDR(cidr string) *KaaSV2 { k.podCIDR = &cidr; return k }

func (k *KaaSV2) WithKubernetesVersion(v KubernetesVersion) *KaaSV2 { k.version = v; return k }

// WithUpgradeDate schedules the version upgrade (Update only, RFC 3339).
func (k *KaaSV2) WithUpgradeDate(date string) *KaaSV2 { k.upgradeDate = &date; return k }

// WithNodePools appends node pools.
func (k *KaaSV2) WithNodePools(nps ...*NodePool) *KaaSV2 {
	for _, np := range nps {
		if np == nil {
			continue
		}
		if err := np.Err(); err != nil {
			k.addErr(err)
		}
		k.nodePools = append(k.nodePools, np)
	}
	return k
}

// ReplaceNodePools replaces all node pools.
func (k *KaaSV2) ReplaceNodePools(nps ...*NodePool) *KaaSV2 {
	k.nodePools = nil
	return k.WithNodePools(nps...)
}

func (k *KaaSV2) WithHA(enabled bool) *KaaSV2 { k.ha = &enabled; return k }

func (k *KaaSV2) BilledBy(p BillingPeriod) *KaaSV2 { k.billingPeriod = &p; return k }

// WithMaxStorageQuotaGB sets storage.maxCumulativeVolumeSize.
func (k *KaaSV2) WithMaxStorageQuotaGB(gb int) *KaaSV2 { v := int32(gb); k.storageMax = &v; return k }

// WithIdentity sets the identity used by the cluster. Create only.
func (k *KaaSV2) WithIdentity(clientID, clientSecret string) *KaaSV2 {
	k.identityID, k.identitySecret = &clientID, &clientSecret
	return k
}

func (k *KaaSV2) WithPrivateCluster(enabled bool) *KaaSV2 { k.privateCluster = &enabled; return k }

func (k *KaaSV2) WithAuthorizedIPRanges(ranges ...string) *KaaSV2 {
	cp := append([]string{}, ranges...)
	k.authorizedRanges = &cp
	return k
}

// ---- Getters ----

func (k *KaaSV2) SubnetURI() string        { return k.subnetURI }
func (k *KaaSV2) NodeSubnetURI() string    { return k.nodeSubnetURI }
func (k *KaaSV2) SecurityGroupURI() string { return k.securityGroupURI }

// NodeCIDR returns the CIDR of the node subnet, as reported by the server.
func (k *KaaSV2) NodeCIDR() string {
	if k.response == nil || k.response.Properties.Network == nil || k.response.Properties.Network.NodeCIDR == nil {
		return ""
	}
	return strDeref(k.response.Properties.Network.NodeCIDR.Address)
}

// VPCURI returns the VPC derived by the server from the load balancer subnet.
func (k *KaaSV2) VPCURI() string {
	if k.response == nil || k.response.Properties.VPC == nil {
		return ""
	}
	return strDeref(k.response.Properties.VPC.URI)
}

func (k *KaaSV2) PodCIDR() string                      { return strDeref(k.podCIDR) }
func (k *KaaSV2) KubernetesVersion() KubernetesVersion { return k.version }
func (k *KaaSV2) NodePools() []*NodePool               { return k.nodePools }

func (k *KaaSV2) HA() bool { return k.ha != nil && *k.ha }

func (k *KaaSV2) ManagementIP() string {
	if k.response == nil {
		return ""
	}
	return strDeref(k.response.Properties.ManagementIP)
}

func (k *KaaSV2) Raw() *types.KaaSV2Response      { return k.response }
func (k *KaaSV2) RawJSON() []byte                 { return marshalRawJSON(k.response) }
func (k *KaaSV2) RawYAML() []byte                 { return marshalRawYAML(k.response) }
func (k *KaaSV2) RawRequest() types.KaaSV2Request { return k.toRequest() }

// ---- Wire ----

// toRequest builds the Create body, or the Update body once the cluster
// exists (create-only fields omitted).
func (k *KaaSV2) toRequest() types.KaaSV2Request {
	props := types.KaaSV2PropertiesRequest{
		KubernetesVersion: types.KaaSV2KubernetesVersionRequest{Value: k.version},
		NodePools:         make([]types.NodePoolPropertiesRequest, 0, len(k.nodePools)),
		HA:                k.ha,
	}
	for _, np := range k.nodePools {
		props.NodePools = append(props.NodePools, np.build())
	}
	if k.storageMax != nil {
		props.Storage = &types.StorageKubernetesCommon{MaxCumulativeVolumeSize: k.storageMax}
	}
	if k.billingPeriod != nil {
		props.BillingPlan = &types.BillingPlanCommon{BillingPeriod: k.billingPeriod}
	}
	if k.privateCluster != nil || k.authorizedRanges != nil {
		ap := &types.KaaSAPIServerAccessProfilePropertiesRequest{AuthorizedIPRanges: k.authorizedRanges}
		if k.privateCluster != nil {
			ap.EnablePrivateCluster = *k.privateCluster
		}
		props.APIServerAccessProfile = ap
	}
	if k.ID() == "" { // Create
		preset := false
		props.Preset = &preset
		props.Network = &types.KaaSV2NetworkRequest{
			Subnet:        refOf(k.subnetURI),
			NodeCIDR:      refOf(k.nodeSubnetURI),
			SecurityGroup: refOf(k.securityGroupURI),
		}
		props.PodCIDR = k.podCIDR
		if k.identityID != nil {
			props.Identity = &types.KaaSIdentityPropertiesRequest{ClientID: k.identityID, ClientSecret: k.identitySecret}
		}
	} else {
		props.KubernetesVersion.UpgradeDate = k.upgradeDate
	}
	return types.KaaSV2Request{Metadata: k.toV2Metadata(), Properties: props}
}

func (k *KaaSV2) fromResponse(resp *types.KaaSV2Response) {
	if resp == nil {
		return
	}
	k.response = resp
	p := resp.Properties
	k.hydrateMeta(&resp.Metadata, &resp.Status, p.LinkedResources)
	if n := p.Network; n != nil {
		if n.Subnet != nil {
			k.subnetURI = strDeref(n.Subnet.URI)
		}
		if n.NodeCIDR != nil {
			k.nodeSubnetURI = strDeref(n.NodeCIDR.URI)
		}
		if n.SecurityGroup != nil {
			k.securityGroupURI = strDeref(n.SecurityGroup.URI)
		}
	}
	if p.PodCIDR != nil && p.PodCIDR.Address != nil {
		v := *p.PodCIDR.Address
		k.podCIDR = &v
	}
	if p.KubernetesVersion.Value != nil {
		k.version = KubernetesVersion(*p.KubernetesVersion.Value)
	}
	if p.NodePools != nil {
		pools := p.NodePools
		k.nodePools = kaasRebuildNodePools(&pools)
	}
	k.ha = p.HA
	if p.Storage != nil {
		k.storageMax = p.Storage.MaxCumulativeVolumeSize
	}
	if p.BillingPlan != nil {
		k.billingPeriod = p.BillingPlan.BillingPeriod
	}
	if p.Identity != nil {
		k.identityID = p.Identity.ClientID
	}
	if p.APIServerAccessProfile != nil {
		v := p.APIServerAccessProfile.EnablePrivateCluster
		k.privateCluster = &v
		k.authorizedRanges = p.APIServerAccessProfile.AuthorizedIPRanges
	}
}

// ---- Adapter ----

func newKaaSV2Adapter(rest *restclient.Client) *networkV2Adapter[*KaaSV2, types.KaaSV2Request, types.KaaSV2Response, types.KaaSV2ListResponse] {
	return newV2AdapterIn[*KaaSV2, types.KaaSV2Request, types.KaaSV2Response, types.KaaSV2ListResponse](
		rest, containerV2Prefix, "KaaS", "InProject", []string{"kaas"},
		func() *KaaSV2 { return NewKaaSV2() },
		func(l *types.KaaSV2ListResponse) []types.KaaSV2Response { return l.Values },
	)
}

var _ networkV2Wrapper[types.KaaSV2Request, types.KaaSV2Response] = (*KaaSV2)(nil)

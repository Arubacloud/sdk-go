package networkv2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Arubacloud/sdk-go/internal/restclient"
	"github.com/Arubacloud/sdk-go/pkg/types"
)

// ResourceClient is the generic low-level client shared by every Network V2
// resource. All V2 resources have the same shape ({metadata, properties},
// api-version=2.0, CRUD on a collection), so one implementation parametrised
// by wire types and collection segments replaces nine copies.
//
// ID slices follow the segment chain: for Subnet (segments vpcs, subnets) the
// parent IDs are [projectID, vpcID] and the resource IDs are
// [projectID, vpcID, subnetID].
type ResourceClient[Req any, Resp any, L any] struct {
	client   *restclient.Client
	prefix   string
	kind     string
	segments []string
}

// NewResourceClient builds a ResourceClient for the given collection chain
// under Aruba.Network.
func NewResourceClient[Req any, Resp any, L any](client *restclient.Client, kind string, segments []string) *ResourceClient[Req, Resp, L] {
	return NewResourceClientIn[Req, Resp, L](client, ProviderPrefix, kind, segments)
}

// NewResourceClientIn builds a ResourceClient under another provider
// namespace (prefix is a format string with the project ID, e.g.
// "/projects/%s/providers/Aruba.Container"). The 2.0 APIs of the services that
// consume Network V2 share the same shape and api-version.
func NewResourceClientIn[Req any, Resp any, L any](client *restclient.Client, prefix, kind string, segments []string) *ResourceClient[Req, Resp, L] {
	return &ResourceClient[Req, Resp, L]{client: client, prefix: prefix, kind: kind, segments: segments}
}

// Segments returns the collection chain of the resource.
func (c *ResourceClient[Req, Resp, L]) Segments() []string { return c.segments }

// collectionPath builds the path of the collection from the parent IDs
// ([projectID, ancestors...]).
func (c *ResourceClient[Req, Resp, L]) collectionPath(parentIDs []string) (string, error) {
	if len(parentIDs) != len(c.segments) {
		return "", fmt.Errorf("%s: expected %d parent IDs, got %d", c.kind, len(c.segments), len(parentIDs))
	}
	if err := validateIDs(c.kind, append([]string{"project"}, c.segments[:len(c.segments)-1]...), parentIDs); err != nil {
		return "", err
	}
	// IDs are escaped as single path segments, as restclient.BuildPath does,
	// so that an ID can never add segments, query parameters or a fragment.
	var b strings.Builder
	fmt.Fprintf(&b, c.prefix, url.PathEscape(parentIDs[0]))
	for i, seg := range c.segments {
		b.WriteString("/")
		b.WriteString(seg)
		if i+1 < len(parentIDs) {
			b.WriteString("/")
			b.WriteString(url.PathEscape(parentIDs[i+1]))
		}
	}
	return b.String(), nil
}

// itemPath builds the path of a single resource from its IDs
// ([projectID, ancestors..., resourceID]).
func (c *ResourceClient[Req, Resp, L]) itemPath(ids []string) (string, error) {
	if len(ids) != len(c.segments)+1 {
		return "", fmt.Errorf("%s: expected %d IDs, got %d", c.kind, len(c.segments)+1, len(ids))
	}
	if err := validateIDs(c.kind, append([]string{"project"}, c.segments...), ids); err != nil {
		return "", err
	}
	p, err := c.collectionPath(ids[:len(ids)-1])
	if err != nil {
		return "", err
	}
	return p + "/" + url.PathEscape(ids[len(ids)-1]), nil
}

func validateIDs(kind string, names, ids []string) error {
	for i, id := range ids {
		if id == "" {
			return fmt.Errorf("%s: %s ID cannot be empty", kind, names[i])
		}
	}
	return nil
}

func withDefaultVersion(params *types.RequestParameters) *types.RequestParameters {
	if params == nil {
		params = &types.RequestParameters{}
	}
	if params.APIVersion == nil {
		params.APIVersion = &NetworkV2APIVersion
	}
	return params
}

// List retrieves the resources of a collection.
func (c *ResourceClient[Req, Resp, L]) List(ctx context.Context, parentIDs []string, params *types.RequestParameters) (*types.Response[L], error) {
	c.client.Logger().Debugf("Listing %s (V2) under %v", c.kind, parentIDs)
	path, err := c.collectionPath(parentIDs)
	if err != nil {
		return nil, err
	}
	return doJSON[L](ctx, c.client, http.MethodGet, path, nil, withDefaultVersion(params))
}

// Get retrieves a single resource.
func (c *ResourceClient[Req, Resp, L]) Get(ctx context.Context, ids []string, params *types.RequestParameters) (*types.Response[Resp], error) {
	c.client.Logger().Debugf("Getting %s (V2) %v", c.kind, ids)
	path, err := c.itemPath(ids)
	if err != nil {
		return nil, err
	}
	return doJSON[Resp](ctx, c.client, http.MethodGet, path, nil, withDefaultVersion(params))
}

// Create posts a new resource in the collection.
func (c *ResourceClient[Req, Resp, L]) Create(ctx context.Context, parentIDs []string, body Req, params *types.RequestParameters) (*types.Response[Resp], error) {
	c.client.Logger().Debugf("Creating %s (V2) under %v", c.kind, parentIDs)
	path, err := c.collectionPath(parentIDs)
	if err != nil {
		return nil, err
	}
	return doJSON[Resp](ctx, c.client, http.MethodPost, path, body, withDefaultVersion(params))
}

// Update replaces a resource with a PUT.
func (c *ResourceClient[Req, Resp, L]) Update(ctx context.Context, ids []string, body Req, params *types.RequestParameters) (*types.Response[Resp], error) {
	c.client.Logger().Debugf("Updating %s (V2) %v", c.kind, ids)
	path, err := c.itemPath(ids)
	if err != nil {
		return nil, err
	}
	return doJSON[Resp](ctx, c.client, http.MethodPut, path, body, withDefaultVersion(params))
}

// Delete removes a resource.
func (c *ResourceClient[Req, Resp, L]) Delete(ctx context.Context, ids []string, params *types.RequestParameters) (*types.Response[any], error) {
	c.client.Logger().Debugf("Deleting %s (V2) %v", c.kind, ids)
	path, err := c.itemPath(ids)
	if err != nil {
		return nil, err
	}
	return doJSON[any](ctx, c.client, http.MethodDelete, path, nil, withDefaultVersion(params))
}

func doJSON[T any](ctx context.Context, client *restclient.Client, method, path string, body any, params *types.RequestParameters) (*types.Response[T], error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reader = bytes.NewReader(b)
	}
	httpResp, err := client.DoRequest(ctx, method, path, reader, params.ToQueryParams(), params.ToHeaders())
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()
	return types.ParseResponseBody[T](httpResp, client.Logger())
}

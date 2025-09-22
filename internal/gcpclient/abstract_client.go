package gcpclient

import (
	"context"
	"fmt"
	"path"
	"strings"

	"google.golang.org/api/compute/v1"
)

// AbstractClient is a client that both a zone and region clients can implement.
type AbstractClient interface {
	GetInstance(ctx context.Context, instance string) (*compute.Instance, error)
	ListInstances(ctx context.Context) ([]*compute.ManagedInstance, error)
	CreateInstances(ctx context.Context, instances []*compute.PerInstanceConfig) (*compute.Operation, error)
	DeleteInstances(ctx context.Context, instances []string) (*compute.Operation, error)
	OpWait(ctx context.Context, op *compute.Operation) (*compute.Operation, error)
}

type zoneClient struct {
	client              Client
	project, zone, name string
}

type regionClient struct {
	client                Client
	project, region, name string
}

func NewZoneClient(client Client, project, zone, name string) AbstractClient {
	return &zoneClient{client, project, zone, name}
}

func NewRegionClient(client Client, project, region, name string) AbstractClient {
	return &regionClient{client, project, region, name}
}

func (c *zoneClient) ListInstances(ctx context.Context) ([]*compute.ManagedInstance, error) {
	resp, err := c.client.ListManagedInstances(ctx, c.project, c.zone, c.name)
	if err != nil {
		return nil, err
	}

	return resp.ManagedInstances, err
}

func (c *regionClient) ListInstances(ctx context.Context) ([]*compute.ManagedInstance, error) {
	resp, err := c.client.RegionListManagedInstances(ctx, c.project, c.region, c.name)
	if err != nil {
		return nil, err
	}

	return resp.ManagedInstances, err
}

func (c *zoneClient) CreateInstances(ctx context.Context, instances []*compute.PerInstanceConfig) (*compute.Operation, error) {
	req := &compute.InstanceGroupManagersCreateInstancesRequest{Instances: instances}

	return c.client.CreateInstances(ctx, c.project, c.zone, c.name, req)
}

func (c *regionClient) CreateInstances(ctx context.Context, instances []*compute.PerInstanceConfig) (*compute.Operation, error) {
	req := &compute.RegionInstanceGroupManagersCreateInstancesRequest{Instances: instances}

	return c.client.RegionCreateInstances(ctx, c.project, c.region, c.name, req)
}

func (c *zoneClient) DeleteInstances(ctx context.Context, instances []string) (*compute.Operation, error) {
	req := &compute.InstanceGroupManagersDeleteInstancesRequest{
		Instances:                      instances,
		SkipInstancesOnValidationError: true,
	}

	return c.client.DeleteInstances(ctx, c.project, c.zone, c.name, req)
}

func (c *regionClient) DeleteInstances(ctx context.Context, instances []string) (*compute.Operation, error) {
	req := &compute.RegionInstanceGroupManagersDeleteInstancesRequest{
		Instances:                      instances,
		SkipInstancesOnValidationError: true,
	}

	return c.client.RegionDeleteInstances(ctx, c.project, c.region, c.name, req)
}

func (c *zoneClient) OpWait(ctx context.Context, op *compute.Operation) (*compute.Operation, error) {
	return c.client.OpWait(ctx, c.project, c.zone, op.Name)
}

func (c *regionClient) OpWait(ctx context.Context, op *compute.Operation) (*compute.Operation, error) {
	if op.Region != "" {
		return c.client.RegionOpWait(ctx, c.project, c.region, op.Name)
	}

	return c.client.OpWait(ctx, c.project, extractZoneFromInstanceURL(op.Zone), op.Name)
}

func (c *zoneClient) GetInstance(ctx context.Context, instance string) (*compute.Instance, error) {
	return c.client.GetInstance(ctx, c.project, c.zone, path.Base(instance))
}

func (c *regionClient) GetInstance(ctx context.Context, instance string) (*compute.Instance, error) {
	return c.client.GetInstance(ctx, c.project, extractZoneFromInstanceURL(instance), path.Base(instance))
}

func extractZoneFromInstanceURL(instanceURL string) string {
	parts := strings.Split(instanceURL, "/")
	for i, part := range parts {
		if part == "zones" && i+1 < len(parts) {
			return parts[i+1]
		}
	}

	panic(fmt.Sprintf("extractZoneFromInstanceURL failed to parse zone from '%s'", instanceURL))
}

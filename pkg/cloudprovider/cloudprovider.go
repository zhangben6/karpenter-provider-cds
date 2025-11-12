/*
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cloudprovider

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/awslabs/operatorpkg/status"
	"github.com/samber/lo"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	karpv1 "sigs.k8s.io/karpenter/pkg/apis/v1"
	"sigs.k8s.io/karpenter/pkg/cloudprovider"
	"sigs.k8s.io/karpenter/pkg/events"
	"sigs.k8s.io/karpenter/pkg/scheduling"

	"github.com/karpenter/karpenter-provider-cds/pkg/providers/config"
	"github.com/karpenter/karpenter-provider-cds/pkg/providers/instance"
	"github.com/karpenter/karpenter-provider-cds/pkg/providers/instancetype"
)

const CloudProviderName = "cds"

var _ cloudprovider.CloudProvider = (*CloudProvider)(nil)

// CloudProvider implements the Karpenter CloudProvider interface for CDS
type CloudProvider struct {
	kubeClient client.Client
	recorder   events.Recorder

	configProvider       config.Provider
	instanceProvider     instance.Provider
	instanceTypeProvider instancetype.Provider
}

// New creates a new CDS CloudProvider
func New(
	kubeClient client.Client,
	recorder events.Recorder,
	configProvider config.Provider,
	instanceProvider instance.Provider,
	instanceTypeProvider instancetype.Provider,
) *CloudProvider {
	return &CloudProvider{
		kubeClient:           kubeClient,
		recorder:             recorder,
		configProvider:       configProvider,
		instanceProvider:     instanceProvider,
		instanceTypeProvider: instanceTypeProvider,
	}
}

// Create provisions a new instance for the given NodeClaim
func (c *CloudProvider) Create(ctx context.Context, nodeClaim *karpv1.NodeClaim) (*karpv1.NodeClaim, error) {
	logger := log.FromContext(ctx)
	logger.Info("Creating instance for NodeClaim", "nodeClaim", nodeClaim.Name)

	// Get configuration from ConfigMap
	cfg, err := c.configProvider.GetConfig(ctx)
	if err != nil {
		logger.Error(err, "Failed to get configuration from ConfigMap")
		return nil, fmt.Errorf("getting config from ConfigMap: %w", err)
	}
	logger.Info("Loaded configuration from ConfigMap", "subnetId", cfg.SubnetID, "imageId", cfg.ImageID)

	// Get available instance types
	instanceTypes, err := c.instanceTypeProvider.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing instance types: %w", err)
	}

	// Filter instance types based on requirements
	instanceTypes = c.filterInstanceTypes(nodeClaim, instanceTypes)
	if len(instanceTypes) == 0 {
		return nil, cloudprovider.NewInsufficientCapacityError(fmt.Errorf("no instance types match requirements"))
	}

	// Create the instance
	inst, err := c.instanceProvider.Create(ctx, nodeClaim, instanceTypes)
	if err != nil {
		return nil, fmt.Errorf("creating instance: %w", err)
	}

	// Convert instance to NodeClaim
	nc := c.instanceToNodeClaim(inst, instanceTypes[0])
	logger.Info("Instance created successfully", "instanceID", inst.ID, "type", inst.Type)

	return nc, nil
}

// List returns all instances managed by Karpenter
func (c *CloudProvider) List(ctx context.Context) ([]*karpv1.NodeClaim, error) {
	logger := log.FromContext(ctx)
	logger.Info("Listing instances")

	instances, err := c.instanceProvider.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing instances: %w", err)
	}

	instanceTypes, _ := c.instanceTypeProvider.List(ctx)

	var nodeClaims []*karpv1.NodeClaim
	for _, inst := range instances {
		// Find matching instance type
		instanceType, _ := lo.Find(instanceTypes, func(it *cloudprovider.InstanceType) bool {
			return it.Name == inst.Type
		})
		nodeClaims = append(nodeClaims, c.instanceToNodeClaim(inst, instanceType))
	}

	return nodeClaims, nil
}

// Get retrieves a single instance by provider ID
func (c *CloudProvider) Get(ctx context.Context, providerID string) (*karpv1.NodeClaim, error) {
	logger := log.FromContext(ctx)
	logger.Info("Getting instance", "providerID", providerID)

	inst, err := c.instanceProvider.Get(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("getting instance: %w", err)
	}

	instanceTypes, _ := c.instanceTypeProvider.List(ctx)
	instanceType, _ := lo.Find(instanceTypes, func(it *cloudprovider.InstanceType) bool {
		return it.Name == inst.Type
	})

	return c.instanceToNodeClaim(inst, instanceType), nil
}

// Delete terminates an instance
func (c *CloudProvider) Delete(ctx context.Context, nodeClaim *karpv1.NodeClaim) error {
	logger := log.FromContext(ctx)
	logger.Info("Deleting instance", "providerID", nodeClaim.Status.ProviderID)

	return c.instanceProvider.Delete(ctx, nodeClaim.Status.ProviderID)
}

// GetInstanceTypes returns available instance types
func (c *CloudProvider) GetInstanceTypes(ctx context.Context, nodePool *karpv1.NodePool) ([]*cloudprovider.InstanceType, error) {
	return c.instanceTypeProvider.List(ctx)
}

// IsDrifted checks if the node has drifted from its desired configuration
func (c *CloudProvider) IsDrifted(ctx context.Context, nodeClaim *karpv1.NodeClaim) (cloudprovider.DriftReason, error) {
	// For simplified implementation, we don't check for drift
	return "", nil
}

// Name returns the cloud provider name
func (c *CloudProvider) Name() string {
	return CloudProviderName
}

// GetSupportedNodeClasses returns the supported NodeClass types
// CDS uses ConfigMap instead of CRD, so return empty
func (c *CloudProvider) GetSupportedNodeClasses() []status.Object {
	return []status.Object{}
}

// RepairPolicies returns the repair policies for unhealthy nodes
func (c *CloudProvider) RepairPolicies() []cloudprovider.RepairPolicy {
	return []cloudprovider.RepairPolicy{
		{
			ConditionType:      corev1.NodeReady,
			ConditionStatus:    corev1.ConditionFalse,
			TolerationDuration: 5 * time.Minute,
		},
		{
			ConditionType:      corev1.NodeReady,
			ConditionStatus:    corev1.ConditionUnknown,
			TolerationDuration: 5 * time.Minute,
		},
	}
}

// filterInstanceTypes filters instance types based on NodeClaim requirements
func (c *CloudProvider) filterInstanceTypes(nodeClaim *karpv1.NodeClaim, instanceTypes []*cloudprovider.InstanceType) []*cloudprovider.InstanceType {
	requirements := scheduling.NewNodeSelectorRequirementsWithMinValues(nodeClaim.Spec.Requirements...)

	return lo.Filter(instanceTypes, func(it *cloudprovider.InstanceType, _ int) bool {
		return requirements.Compatible(it.Requirements, scheduling.AllowUndefinedWellKnownLabels) == nil
	})
}

// instanceToNodeClaim converts an Instance to a NodeClaim
func (c *CloudProvider) instanceToNodeClaim(inst *instance.Instance, instanceType *cloudprovider.InstanceType) *karpv1.NodeClaim {
	nodeClaim := &karpv1.NodeClaim{}

	labels := map[string]string{
		corev1.LabelTopologyZone:       inst.Zone,
		corev1.LabelInstanceTypeStable: inst.Type,
	}

	if instanceType != nil {
		labels[corev1.LabelArchStable] = "amd64"
		labels[corev1.LabelOSStable] = "linux"
		nodeClaim.Status.Capacity = instanceType.Capacity
		nodeClaim.Status.Allocatable = instanceType.Allocatable()
	}

	// Add tags as labels
	for k, v := range inst.Tags {
		labels[k] = v
	}

	nodeClaim.Labels = labels
	nodeClaim.CreationTimestamp = metav1.Time{Time: inst.CreationTime}
	nodeClaim.Status.ProviderID = fmt.Sprintf("cds://%s/%s", inst.Region, inst.ID)
	nodeClaim.Status.ImageID = inst.ImageID

	return nodeClaim
}

// LivenessProbe performs a liveness check
func (c *CloudProvider) LivenessProbe(req *http.Request) error {
	return c.instanceTypeProvider.LivenessProbe(req)
}

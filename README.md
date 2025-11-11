# Karpenter Provider CDS

A simplified Karpenter provider for CDS (Cloud Data Service) cloud platform.

## Overview

This is a Karpenter cloud provider implementation for CDS, following the architectural style of the Alibaba Cloud provider but with a simplified approach:

- **No complex spot pricing logic** - Simple on-demand instance provisioning
- **ConfigMap-based configuration** - No custom CRDs to maintain
- **Watches pending pods** - Automatically provisions nodes when needed
- **Clean and simple code** - Easy to understand and extend

## Architecture

```
karpenter-provider-cds/
├── cmd/controller/          # Main entry point
├── pkg/
│   ├── cloudprovider/      # CloudProvider interface implementation
│   ├── operator/           # Operator setup and initialization
│   ├── providers/
│   │   ├── instance/       # Instance management (create/delete VMs)
│   │   ├── instancetype/   # Instance type definitions
│   │   └── config/         # ConfigMap-based configuration
├── deploy/                 # Kubernetes manifests
└── examples/               # Example configurations
```

## Prerequisites

- Go 1.23+
- Kubernetes cluster (v1.26+)
- kubectl configured
- ko (for building images)

## Configuration

Configuration is stored in a ConfigMap instead of using custom CRDs. Edit `deploy/configmap.yaml`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: karpenter-cds-config
  namespace: karpenter
data:
  config: |
    # Security group ID for instances
    securityGroupId: "sg-xxxxx"
    
    # Subnet ID for instances
    subnetId: "subnet-xxxxx"
    
    # Image ID to use for instances
    imageId: "img-ubuntu2204"
    
    # SSH key pair name
    keyPairName: "my-keypair"
    
    # Tags to apply to all instances
    tags:
      Environment: "production"
      ManagedBy: "karpenter"
```

## Quick Start

### 1. Install Dependencies

```bash
make toolchain
```

### 2. Update Configuration

Edit `deploy/configmap.yaml` with your CDS environment details.

Edit `deploy/deployment.yaml` environment variables:
- `CLUSTER_NAME`: Your cluster name
- `CLUSTER_ID`: Your cluster ID
- `CDS_ENDPOINT`: CDS API endpoint
- `CDS_REGION`: CDS region

### 3. Deploy

```bash
# Build and deploy
make apply

# Or manually deploy
kubectl apply -f deploy/namespace.yaml
kubectl apply -f deploy/configmap.yaml
kubectl apply -f deploy/rbac.yaml
kubectl apply -f deploy/deployment.yaml
```

### 4. Create a NodePool

```bash
kubectl apply -f examples/nodepool.yaml
```

### 5. Test with a Sample Workload

```bash
# Deploy a test workload
kubectl apply -f examples/inflate-deployment.yaml

# Scale up to create demand
kubectl scale deployment/inflate --replicas=5

# Watch Karpenter provision nodes
kubectl get nodes -w

# Scale down to test deprovisioning
kubectl scale deployment/inflate --replicas=0
```

## Development

### Local Development

```bash
# Run locally against your cluster
make run

# Build image
make image

# Run tests
make test

# Generate coverage report
make coverage
```

### Project Structure

- `pkg/cloudprovider/` - Implements Karpenter's CloudProvider interface
- `pkg/providers/instance/` - Handles VM instance operations (placeholder for CDS SDK calls)
- `pkg/providers/instancetype/` - Defines available instance types
- `pkg/providers/config/` - Reads configuration from ConfigMap
- `pkg/operator/` - Operator initialization and setup

### Extending the Provider

#### Adding CDS SDK Integration

The current implementation has placeholder SDK calls. To integrate with real CDS API:

1. Add CDS SDK to `go.mod`:
```go
require github.com/your-org/cds-sdk v1.0.0
```

2. Update `pkg/operator/operator.go` to initialize CDS client:
```go
func NewCDSClient(ctx context.Context) *CDSClient {
    opts := options.FromContext(ctx)
    
    // Initialize real CDS SDK client
    client := cdssdk.NewClient(cdssdk.Config{
        Endpoint: opts.CDSEndpoint,
        Region:   opts.CDSRegion,
        // Add authentication
    })
    
    return &CDSClient{
        client: client,
        // ...
    }
}
```

3. Update `pkg/providers/instance/instance.go` to call real CDS APIs:
```go
func (p *DefaultProvider) Create(ctx context.Context, ...) (*Instance, error) {
    // Call CDS API to create instance
    resp, err := p.cdsClient.CreateInstance(&cds.CreateInstanceRequest{
        InstanceType: selectedType.Name,
        ImageId:      config.ImageID,
        SubnetId:     config.SubnetID,
        // ...
    })
    // ...
}
```

#### Adding More Instance Types

Edit `pkg/providers/instancetype/instancetype.go` to add more instance types:

```go
{
    Name: "ecs.g7.large",
    Requirements: scheduling.NewRequirements(
        // ... requirements ...
    ),
    Capacity: corev1.ResourceList{
        corev1.ResourceCPU:    resource.MustParse("2"),
        corev1.ResourceMemory: resource.MustParse("8Gi"),
        // ...
    },
}
```

## How It Works

1. **Pod Scheduling**: When a pod cannot be scheduled due to insufficient resources, Karpenter detects it
2. **Instance Selection**: Karpenter selects appropriate instance types based on pod requirements and NodePool constraints
3. **Provisioning**: The CDS provider creates a VM instance via CDS API
4. **Node Registration**: The new instance joins the cluster and the pod is scheduled
5. **Deprovisioning**: When nodes are underutilized, Karpenter consolidates workloads and removes unnecessary nodes

## Monitoring

View Karpenter logs:
```bash
kubectl logs -n karpenter -l app=karpenter -f
```

Check NodePool status:
```bash
kubectl get nodepools
```

Check NodeClaims:
```bash
kubectl get nodeclaims
```

## Troubleshooting

### Pods stuck in Pending

1. Check Karpenter logs for errors
2. Verify ConfigMap configuration is correct
3. Ensure NodePool requirements match pod requirements
4. Check CDS API connectivity and credentials

### Instances not being created

1. Verify CDS SDK integration is working
2. Check CDS API quotas and limits
3. Verify security group and subnet configuration
4. Check instance type availability in the region

## Contributing

This is a simplified starter implementation. To enhance it:

1. Implement real CDS SDK calls
2. Add support for spot instances if needed
3. Add more instance types
4. Implement better error handling
5. Add metrics and observability
6. Add integration tests

## License

Licensed under the Apache License, Version 2.0. See LICENSE file for details.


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

package operator

import (
	"context"

	coreoperator "sigs.k8s.io/karpenter/pkg/operator"

	"github.com/karpenter/karpenter-provider-cds/pkg/operator/options"
	"github.com/karpenter/karpenter-provider-cds/pkg/providers/config"
	"github.com/karpenter/karpenter-provider-cds/pkg/providers/instance"
	"github.com/karpenter/karpenter-provider-cds/pkg/providers/instancetype"
)

// Operator is the CDS Karpenter operator
type Operator struct {
	*coreoperator.Operator

	ConfigProvider       config.Provider
	InstanceProvider     instance.Provider
	InstanceTypeProvider instancetype.Provider
}

// NewOperator creates a new CDS operator
func NewOperator(operator *coreoperator.Operator) (context.Context, *Operator) {
	ctx := context.Background()

	// Parse options from environment variables
	ctx = options.ToContext(ctx, options.New())

	// Get CDS client configuration
	cdsClient := NewCDSClient(ctx)

	// Create providers
	configProvider := config.NewProvider(operator.GetClient())
	instanceProvider := instance.NewProvider(cdsClient)
	instanceTypeProvider := instancetype.NewProvider()

	return ctx, &Operator{
		Operator:             operator,
		ConfigProvider:       configProvider,
		InstanceProvider:     instanceProvider,
		InstanceTypeProvider: instanceTypeProvider,
	}
}

// NewCDSClient creates a new CDS API client
func NewCDSClient(ctx context.Context) *instance.CDSClient {
	opts := options.FromContext(ctx)

	return &instance.CDSClient{
		Endpoint: opts.CDSEndpoint,
		Region:   opts.CDSRegion,
		// Add authentication details here when available
	}
}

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

package main

import (
	"github.com/samber/lo"
	"sigs.k8s.io/karpenter/pkg/cloudprovider/metrics"
	corecontrollers "sigs.k8s.io/karpenter/pkg/controllers"
	"sigs.k8s.io/karpenter/pkg/controllers/state"
	coreoperator "sigs.k8s.io/karpenter/pkg/operator"

	"github.com/karpenter/karpenter-provider-cds/pkg/cloudprovider"
	"github.com/karpenter/karpenter-provider-cds/pkg/operator"
)

func main() {
	// Create the core operator first
	_, coreOp := coreoperator.NewOperator()

	// Create the CDS operator (which wraps the core operator)
	ctx, op := operator.NewOperator(coreOp)

	// Create the CDS cloud provider
	cdsCloudProvider := cloudprovider.New(
		op.GetClient(),
		op.EventRecorder,
		op.ConfigProvider,
		op.InstanceProvider,
		op.InstanceTypeProvider,
	)

	// Add liveness probe
	lo.Must0(op.AddHealthzCheck("cloud-provider", cdsCloudProvider.LivenessProbe))

	// Decorate with metrics
	cloudProvider := metrics.Decorate(cdsCloudProvider)

	// Create cluster state tracker
	clusterState := state.NewCluster(op.Clock, op.GetClient(), cloudProvider)

	// Register controllers and start the operator
	op.
		WithControllers(ctx, corecontrollers.NewControllers(
			ctx,
			op.Manager,
			op.Clock,
			op.GetClient(),
			op.EventRecorder,
			cloudProvider,
			clusterState,
		)...).
		Start(ctx)
}

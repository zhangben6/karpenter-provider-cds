#!/bin/bash
set -euo pipefail

echo "🚀 Installing Karpenter Provider CDS..."

# Step 1: Install Karpenter CRDs
echo "📦 Installing Karpenter CRDs..."
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodepools.yaml
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodeclaims.yaml

# Step 2: Create namespace
echo "📁 Creating namespace..."
kubectl apply -f namespace.yaml

# Step 3: Create RBAC
echo "🔐 Creating RBAC..."
kubectl apply -f rbac.yaml

# Step 4: Create ConfigMap
echo "⚙️  Creating ConfigMap..."
kubectl apply -f configmap.yaml

# Step 5: Deploy controller
echo "🎮 Deploying controller..."
kubectl apply -f deployment.yaml

echo "✅ Installation complete!"
echo ""
echo "Check status with:"
echo "  kubectl get pods -n karpenter"
echo "  kubectl logs -n karpenter -l app=karpenter -f"


# 快速构建和运行指南

## 本地构建并运行到 K8s 集群

### 方式一：使用 ko 本地构建（推荐）

```bash
# 1. 下载依赖
go mod download

# 2. 设置本地镜像仓库
export KO_DOCKER_REPO=ko.local

# 3. 构建镜像（会自动加载到 Docker）
make image

# 4. 安装 Karpenter CRDs
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodepools.yaml
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodeclaims.yaml

# 5. 修改配置
# 编辑 deploy/deployment.yaml - 修改环境变量
# 编辑 deploy/configmap.yaml - 修改 CDS 配置

# 6. 部署
kubectl apply -f deploy/

# 7. 查看日志
kubectl logs -n karpenter -l app=karpenter -f
```

### 方式二：使用 Docker 构建

```bash
# 1. 构建镜像
docker build -t karpenter-cds:dev .

# 2. 加载到 Kind/Minikube（如果使用本地集群）
kind load docker-image karpenter-cds:dev  # for Kind
# 或
minikube image load karpenter-cds:dev      # for Minikube

# 3. 修改 deploy/deployment.yaml 中的镜像
# image: karpenter-cds:dev
# imagePullPolicy: Never  # 使用本地镜像

# 4. 其余步骤同方式一
```

### 方式三：推送到远程镜像仓库

```bash
# 1. 登录镜像仓库
docker login your-registry.com

# 2. 构建并推送
docker build -t your-registry.com/karpenter-cds:v0.1.0 .
docker push your-registry.com/karpenter-cds:v0.1.0

# 3. 修改 deploy/deployment.yaml
# image: your-registry.com/karpenter-cds:v0.1.0

# 4. 部署
kubectl apply -f deploy/
```

## 配置检查清单

在运行前，确保修改了以下配置：

### 1. deploy/deployment.yaml

```yaml
env:
- name: CLUSTER_NAME
  value: "YOUR_CLUSTER_NAME"  # ← 改这里
- name: CLUSTER_ID
  value: "YOUR_CLUSTER_ID"    # ← 改这里
- name: CDS_ENDPOINT
  value: "https://YOUR_CDS_API"  # ← 改这里
- name: CDS_REGION
  value: "cn-beijing"  # ← 改这里
```

### 2. deploy/configmap.yaml

```yaml
data:
  config: |
    securityGroupId: "sg-xxxxxx"    # ← 改这里
    subnetId: "subnet-xxxxxx"       # ← 改这里
    imageId: "img-ubuntu2204"       # ← 改这里
    keyPairName: "your-keypair"     # ← 改这里
```

## 验证运行状态

```bash
# 检查 Pod 运行状态
kubectl get pods -n karpenter

# 预期输出：
# NAME                         READY   STATUS    RESTARTS   AGE
# karpenter-xxxxxxxxxx-xxxxx   1/1     Running   0          1m

# 查看日志（应该没有错误）
kubectl logs -n karpenter -l app=karpenter -f

# 检查 NodePool
kubectl get nodepools
```

## 测试

```bash
# 创建 NodePool
kubectl apply -f examples/nodepool.yaml

# 部署测试工作负载
kubectl apply -f examples/inflate-deployment.yaml

# 扩容（会看到日志，但不会创建实例）
kubectl scale deployment/inflate --replicas=5

# 观察日志
kubectl logs -n karpenter -l app=karpenter -f
# 会看到：Create instance called - not implemented, returning error
```

## 故障排查

```bash
# 查看详细 Pod 信息
kubectl describe pod -n karpenter -l app=karpenter

# 查看事件
kubectl get events -n karpenter --sort-by='.lastTimestamp'

# 检查 CRDs
kubectl get crds | grep karpenter

# 检查 RBAC
kubectl auth can-i --list --as=system:serviceaccount:karpenter:karpenter

# 重启控制器
kubectl rollout restart deployment/karpenter -n karpenter
```

## 清理

```bash
# 删除所有资源
kubectl delete -f examples/
kubectl delete -f deploy/
kubectl delete namespace karpenter

# （可选）删除 CRDs
kubectl delete crd nodepools.karpenter.sh
kubectl delete crd nodeclaims.karpenter.sh
```

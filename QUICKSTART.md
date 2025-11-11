# 快速开始指南

本指南将帮助你快速部署和测试 karpenter-provider-cds。

## 前置要求

- Kubernetes 集群（v1.26+）
- kubectl 已配置
- Go 1.23+（仅开发时需要）
- CDS 云平台账号和 API 访问权限

## 步骤 1: 克隆项目

```bash
git clone https://github.com/karpenter/karpenter-provider-cds.git
cd karpenter-provider-cds
```

## 步骤 2: 配置 CDS 环境

编辑 `deploy/configmap.yaml`，填入你的 CDS 环境信息：

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: karpenter-cds-config
  namespace: karpenter
data:
  config: |
    # 替换为你的安全组 ID
    securityGroupId: "sg-xxxxxx"
    
    # 替换为你的子网 ID
    subnetId: "subnet-xxxxxx"
    
    # 替换为你的镜像 ID（建议使用 Ubuntu 22.04 或 CentOS 7）
    imageId: "img-ubuntu2204"
    
    # 替换为你的 SSH 密钥对名称
    keyPairName: "your-keypair"
    
    # 可选：添加自定义标签
    tags:
      Environment: "test"
      Team: "platform"
```

## 步骤 3: 配置控制器

编辑 `deploy/deployment.yaml`，设置环境变量：

```yaml
env:
- name: CLUSTER_NAME
  value: "your-cluster-name"        # 替换为你的集群名称
- name: CLUSTER_ID
  value: "your-cluster-id"          # 替换为你的集群 ID
- name: CDS_ENDPOINT
  value: "https://api.cds.example.com"  # 替换为 CDS API 端点
- name: CDS_REGION
  value: "cn-beijing-1"             # 替换为你的区域
```

## 步骤 4: 部署 Karpenter

```bash
# 创建命名空间和 RBAC
kubectl apply -f deploy/namespace.yaml
kubectl apply -f deploy/rbac.yaml

# 部署配置
kubectl apply -f deploy/configmap.yaml

# 部署控制器
kubectl apply -f deploy/deployment.yaml
```

验证部署：

```bash
# 检查 Pod 状态
kubectl get pods -n karpenter

# 查看日志
kubectl logs -n karpenter -l app=karpenter -f
```

## 步骤 5: 创建 NodePool

```bash
kubectl apply -f examples/nodepool.yaml
```

查看 NodePool 状态：

```bash
kubectl get nodepools
kubectl describe nodepool default
```

## 步骤 6: 测试自动扩容

部署测试工作负载：

```bash
kubectl apply -f examples/inflate-deployment.yaml
```

扩容测试：

```bash
# 扩容到 5 个副本（每个需要 1 CPU + 1.5Gi 内存）
kubectl scale deployment/inflate --replicas=5

# 观察 Karpenter 创建新节点
kubectl get nodes -w

# 在另一个终端观察 Pod 状态
kubectl get pods -w
```

你应该看到：
1. Pods 最初处于 Pending 状态
2. Karpenter 检测到资源需求
3. Karpenter 创建新的 CDS 实例
4. 新节点加入集群
5. Pods 被调度到新节点

## 步骤 7: 测试自动缩容

```bash
# 缩容到 0 个副本
kubectl scale deployment/inflate --replicas=0

# 等待一段时间（默认 30 秒后），观察节点被删除
kubectl get nodes -w
```

## 常见问题排查

### 1. Pod 一直 Pending

检查 Karpenter 日志：
```bash
kubectl logs -n karpenter -l app=karpenter --tail=100
```

可能原因：
- ConfigMap 配置错误
- CDS API 连接失败
- 配额不足
- 实例类型不可用

### 2. 节点创建失败

检查：
```bash
kubectl describe nodepool default
kubectl get nodeclaims
kubectl describe nodeclaim <nodeclaim-name>
```

常见问题：
- 安全组配置错误
- 子网 ID 错误
- 镜像 ID 不存在
- 密钥对不存在

### 3. 查看详细日志

```bash
# Karpenter 控制器日志
kubectl logs -n karpenter -l app=karpenter -f

# 特定 Pod 的日志
kubectl logs -n karpenter <pod-name> -f
```

## 高级配置

### 自定义实例类型

编辑 `examples/nodepool.yaml` 中的 requirements：

```yaml
requirements:
  - key: node.kubernetes.io/instance-type
    operator: In
    values: 
      - "ecs.c7.large"      # 2C4G
      - "ecs.c7.xlarge"     # 4C8G
      - "ecs.c7.2xlarge"    # 8C16G
```

### 限制资源使用

```yaml
limits:
  cpu: "100"       # 最多 100 核
  memory: "200Gi"  # 最多 200GB 内存
```

### 添加节点标签

```yaml
template:
  spec:
    labels:
      environment: production
      team: platform
```

### 添加节点污点

```yaml
template:
  spec:
    taints:
      - key: dedicated
        value: ml-workload
        effect: NoSchedule
```

## 监控和观察

### 查看 Karpenter 管理的资源

```bash
# 查看 NodePools
kubectl get nodepools

# 查看 NodeClaims
kubectl get nodeclaims

# 查看节点
kubectl get nodes -l karpenter.sh/managed=true
```

### 查看事件

```bash
# NodePool 事件
kubectl describe nodepool default

# 集群事件
kubectl get events -n karpenter --sort-by='.lastTimestamp'
```

## 清理

```bash
# 删除测试工作负载
kubectl delete -f examples/inflate-deployment.yaml

# 删除 NodePool
kubectl delete -f examples/nodepool.yaml

# 等待节点被清理后，删除 Karpenter
kubectl delete -f deploy/

# 删除命名空间
kubectl delete namespace karpenter
```

## 下一步

1. 阅读 [ARCHITECTURE.md](ARCHITECTURE.md) 了解架构设计
2. 阅读 [README.md](README.md) 了解开发指南
3. 集成真实的 CDS SDK
4. 添加更多实例类型
5. 配置告警和监控

## 获取帮助

- 查看项目 Issues
- 阅读 Karpenter 官方文档：https://karpenter.sh
- 查看日志排查问题

## 生产环境建议

在生产环境使用前，请确保：

1. ✅ 已集成真实的 CDS SDK（当前是占位符实现）
2. ✅ 配置了合适的资源限制
3. ✅ 设置了监控和告警
4. ✅ 测试了故障恢复场景
5. ✅ 配置了合适的 PodDisruptionBudget
6. ✅ 设置了适当的节点驱逐策略
7. ✅ 配置了备份和恢复流程

祝你使用愉快！🚀


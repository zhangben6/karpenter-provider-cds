# 部署指南

## 前置条件

1. **Kubernetes 集群** (v1.26+)
2. **kubectl** 已配置并可以访问集群
3. **集群管理员权限**
4. **Go 1.23+** (用于构建镜像)

## 部署步骤

### 方式一：快速部署（使用脚本）

```bash
cd deploy
chmod +x install.sh
./install.sh
```

### 方式二：手动部署

#### 步骤 1: 安装 Karpenter CRDs

```bash
# 安装 NodePool CRD
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodepools.yaml

# 安装 NodeClaim CRD
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodeclaims.yaml

# 验证 CRD 安装
kubectl get crds | grep karpenter
```

预期输出：
```
nodeclaims.karpenter.sh
nodepools.karpenter.sh
```

#### 步骤 2: 配置环境变量

编辑 `deploy/deployment.yaml`，修改以下环境变量：

```yaml
- name: CLUSTER_NAME
  value: "your-cluster-name"     # 修改为你的集群名称

- name: CLUSTER_ID
  value: "your-cluster-id"       # 修改为你的集群 ID

- name: CDS_ENDPOINT
  value: "https://your-cds-api"  # 修改为 CDS API 端点

- name: CDS_REGION
  value: "cn-beijing"            # 修改为你的区域
```

#### 步骤 3: 配置 CDS 参数

编辑 `deploy/configmap.yaml`，填入你的 CDS 配置：

```yaml
data:
  config: |
    securityGroupId: "sg-xxxxxx"      # 你的安全组 ID
    subnetId: "subnet-xxxxxx"         # 你的子网 ID
    imageId: "img-ubuntu2204"         # 你的镜像 ID
    keyPairName: "your-keypair"       # 你的 SSH 密钥对
    tags:
      Environment: "production"
      Team: "your-team"
```

#### 步骤 4: 构建镜像

```bash
# 方式 A: 使用 ko (推荐)
export KO_DOCKER_REPO=your-registry.com/your-project
make image

# 方式 B: 使用 Docker
docker build -t your-registry.com/karpenter-cds:latest .
docker push your-registry.com/karpenter-cds:latest

# 更新 deployment.yaml 中的镜像地址
# image: your-registry.com/karpenter-cds:latest
```

#### 步骤 5: 部署到集群

```bash
# 创建命名空间
kubectl apply -f deploy/namespace.yaml

# 创建 RBAC
kubectl apply -f deploy/rbac.yaml

# 创建 ConfigMap
kubectl apply -f deploy/configmap.yaml

# 部署控制器
kubectl apply -f deploy/deployment.yaml
```

#### 步骤 6: 验证部署

```bash
# 检查 Pod 状态
kubectl get pods -n karpenter

# 预期输出：
# NAME                         READY   STATUS    RESTARTS   AGE
# karpenter-xxxxxxxxxx-xxxxx   1/1     Running   0          30s

# 查看日志
kubectl logs -n karpenter -l app=karpenter -f
```

预期看到日志：
```
INFO    Starting controller...
INFO    Initialized CDS provider
INFO    Registered cloud provider: cds
```

## 配置说明

### 必需的环境变量

| 变量名 | 说明 | 示例 |
|--------|------|------|
| CLUSTER_NAME | Kubernetes 集群名称 | my-k8s-cluster |
| CLUSTER_ID | 集群唯一标识符 | cluster-12345 |
| CDS_ENDPOINT | CDS API 端点 | https://api.cds.example.com |
| CDS_REGION | CDS 区域 | cn-beijing |

### ConfigMap 配置项

| 配置项 | 说明 | 必需 |
|--------|------|------|
| securityGroupId | 安全组 ID | 是 |
| subnetId | 子网 ID | 是 |
| imageId | 镜像 ID | 是 |
| keyPairName | SSH 密钥对名称 | 是 |
| userData | 用户数据脚本 | 否 |
| tags | 实例标签 | 否 |

## 创建 NodePool

部署完成后，创建 NodePool 来启用自动扩缩容：

```bash
kubectl apply -f examples/nodepool.yaml
```

查看 NodePool 状态：

```bash
kubectl get nodepools
kubectl describe nodepool default
```

## 测试自动扩容

1. 部署测试工作负载：

```bash
kubectl apply -f examples/inflate-deployment.yaml
```

2. 扩容测试：

```bash
# 扩容到 5 个副本
kubectl scale deployment/inflate --replicas=5

# 观察日志（当前实现会返回 insufficient capacity error）
kubectl logs -n karpenter -l app=karpenter -f
```

**注意**：当前实现的 provider 接口返回 nil/error，不会实际创建实例。你会在日志中看到：

```
INFO    Create instance called - not implemented, returning error
ERROR   CDS provider not fully implemented - instance creation disabled
```

## 故障排查

### Pod 无法启动

```bash
# 检查 Pod 状态
kubectl describe pod -n karpenter -l app=karpenter

# 常见问题：
# 1. 镜像拉取失败 - 检查镜像地址和镜像仓库权限
# 2. CRD 未安装 - 确认 Karpenter CRDs 已安装
# 3. RBAC 权限不足 - 检查 ServiceAccount 权限
```

### 查看详细日志

```bash
# 控制器日志
kubectl logs -n karpenter deployment/karpenter -f

# 如果有多个副本
kubectl logs -n karpenter -l app=karpenter --all-containers=true -f
```

### ConfigMap 配置错误

```bash
# 查看 ConfigMap
kubectl get configmap -n karpenter karpenter-cds-config -o yaml

# 编辑 ConfigMap
kubectl edit configmap -n karpenter karpenter-cds-config

# 重启控制器使配置生效
kubectl rollout restart deployment/karpenter -n karpenter
```

### CRD 未安装

```bash
# 检查 CRD
kubectl get crds | grep karpenter

# 如果没有输出，重新安装 CRDs
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodepools.yaml
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodeclaims.yaml
```

## 监控和观察

### 检查资源状态

```bash
# NodePools
kubectl get nodepools -o wide

# NodeClaims
kubectl get nodeclaims -o wide

# Nodes
kubectl get nodes -l karpenter.sh/managed=true

# Events
kubectl get events -n karpenter --sort-by='.lastTimestamp'
```

### 常用命令

```bash
# 查看控制器日志
kubectl logs -n karpenter -l app=karpenter -f

# 重启控制器
kubectl rollout restart deployment/karpenter -n karpenter

# 查看控制器状态
kubectl get deployment -n karpenter

# 查看 Pod 详情
kubectl describe pod -n karpenter -l app=karpenter
```

## 卸载

```bash
# 删除测试工作负载
kubectl delete -f examples/inflate-deployment.yaml

# 删除 NodePool
kubectl delete -f examples/nodepool.yaml

# 删除控制器
kubectl delete -f deploy/deployment.yaml
kubectl delete -f deploy/configmap.yaml
kubectl delete -f deploy/rbac.yaml
kubectl delete -f deploy/namespace.yaml

# （可选）删除 CRDs
kubectl delete -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodepools.yaml
kubectl delete -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodeclaims.yaml
```

## 下一步

当前部署的 provider 只是一个框架，不会实际创建 CDS 实例。要让它真正工作，你需要：

1. **集成 CDS SDK**
   - 在 `pkg/operator/operator.go` 中初始化真实的 CDS 客户端
   - 添加 CDS SDK 依赖到 `go.mod`

2. **实现 API 调用**
   - 修改 `pkg/providers/instance/instance.go` 中的方法
   - 实现真实的 Create、Get、List、Delete 操作

3. **测试验证**
   - 创建测试用例
   - 在开发环境验证功能
   - 逐步在生产环境部署

参考文档：
- [ARCHITECTURE.md](../ARCHITECTURE.md) - 架构设计
- [PROJECT_STRUCTURE.md](../PROJECT_STRUCTURE.md) - 项目结构
- [README.md](../README.md) - 项目说明

## 获取帮助

如果遇到问题：
1. 检查日志：`kubectl logs -n karpenter -l app=karpenter -f`
2. 查看事件：`kubectl get events -n karpenter`
3. 验证配置：`kubectl get configmap -n karpenter karpenter-cds-config -o yaml`
4. 检查 CRD：`kubectl get crds | grep karpenter`


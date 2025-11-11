# 部署前检查清单

## ✅ 在 K8s 集群中运行前的配置清单

### 1. 集群准备

- [ ] 确认 Kubernetes 集群版本 >= 1.26
- [ ] 确认 kubectl 可以访问集群
- [ ] 确认有集群管理员权限
- [ ] 安装 Karpenter CRDs（NodePool, NodeClaim）

```bash
# 安装 CRDs
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodepools.yaml
kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/karpenter/v1.2.0/pkg/apis/crds/karpenter.sh_nodeclaims.yaml

# 验证
kubectl get crds | grep karpenter
```

### 2. 构建和推送镜像

- [ ] 安装 Go 1.23+
- [ ] 下载依赖：`go mod download`
- [ ] 构建镜像

**方式 A: 使用 ko (推荐)**
```bash
export KO_DOCKER_REPO=your-registry.com/your-project
make image
```

**方式 B: 使用 Docker**
```bash
docker build -t your-registry.com/karpenter-cds:v0.1.0 .
docker push your-registry.com/karpenter-cds:v0.1.0
```

**方式 C: 本地测试（无需推送）**
```bash
export KO_DOCKER_REPO=ko.local
make image
# 镜像会加载到本地 Docker
```

- [ ] 更新 `deploy/deployment.yaml` 中的镜像地址

### 3. 配置环境变量

编辑 `deploy/deployment.yaml`，修改以下配置：

- [ ] `CLUSTER_NAME` - 你的集群名称（必需）
  ```yaml
  - name: CLUSTER_NAME
    value: "my-k8s-cluster"  # 改成你的集群名
  ```

- [ ] `CLUSTER_ID` - 你的集群 ID（必需）
  ```yaml
  - name: CLUSTER_ID
    value: "cluster-12345"  # 改成你的集群 ID
  ```

- [ ] `CDS_ENDPOINT` - CDS API 端点（必需）
  ```yaml
  - name: CDS_ENDPOINT
    value: "https://api.cds.example.com"  # 改成你的 API 端点
  ```

- [ ] `CDS_REGION` - CDS 区域（必需）
  ```yaml
  - name: CDS_REGION
    value: "cn-beijing"  # 改成你的区域
  ```

### 4. 配置 ConfigMap

编辑 `deploy/configmap.yaml`，填入你的 CDS 配置：

- [ ] `securityGroupId` - 安全组 ID
  ```yaml
  securityGroupId: "sg-xxxxxx"
  ```

- [ ] `subnetId` - 子网 ID
  ```yaml
  subnetId: "subnet-xxxxxx"
  ```

- [ ] `imageId` - 镜像 ID（建议 Ubuntu 22.04 或 CentOS 7）
  ```yaml
  imageId: "img-ubuntu2204"
  ```

- [ ] `keyPairName` - SSH 密钥对名称
  ```yaml
  keyPairName: "your-keypair-name"
  ```

- [ ] （可选）`userData` - 用户数据脚本
- [ ] （可选）`tags` - 实例标签

### 5. 部署到集群

- [ ] 创建命名空间
  ```bash
  kubectl apply -f deploy/namespace.yaml
  ```

- [ ] 创建 RBAC
  ```bash
  kubectl apply -f deploy/rbac.yaml
  ```

- [ ] 创建 ConfigMap
  ```bash
  kubectl apply -f deploy/configmap.yaml
  ```

- [ ] 部署控制器
  ```bash
  kubectl apply -f deploy/deployment.yaml
  ```

### 6. 验证部署

- [ ] 检查 Pod 状态
  ```bash
  kubectl get pods -n karpenter
  # 应该看到: karpenter-xxx Running
  ```

- [ ] 查看日志
  ```bash
  kubectl logs -n karpenter -l app=karpenter -f
  ```

  预期日志（部分）：
  ```
  INFO    Starting controller...
  INFO    Initialized CDS provider
  INFO    Registered cloud provider: cds
  ```

- [ ] 检查健康状态
  ```bash
  kubectl get pods -n karpenter -o wide
  # READY 应该是 1/1
  ```

### 7. 创建 NodePool

- [ ] 创建 NodePool
  ```bash
  kubectl apply -f examples/nodepool.yaml
  ```

- [ ] 验证 NodePool
  ```bash
  kubectl get nodepools
  kubectl describe nodepool default
  ```

### 8. 测试（可选）

⚠️ **注意**: 当前实现的 provider 不会实际创建实例，只是返回错误日志。

- [ ] 部署测试工作负载
  ```bash
  kubectl apply -f examples/inflate-deployment.yaml
  ```

- [ ] 扩容测试
  ```bash
  kubectl scale deployment/inflate --replicas=5
  ```

- [ ] 观察日志（会看到 "not implemented" 错误）
  ```bash
  kubectl logs -n karpenter -l app=karpenter -f
  ```

## 🔧 常见问题

### Q1: Pod 一直 Pending / ImagePullBackOff

**原因**: 镜像拉取失败

**解决**:
1. 检查镜像地址是否正确
2. 确认镜像仓库权限（可能需要 imagePullSecrets）
3. 如果使用 ko.local，确保在集群节点上能访问本地镜像

### Q2: CrashLoopBackOff

**原因**: 程序启动失败

**解决**:
1. 查看日志：`kubectl logs -n karpenter -l app=karpenter`
2. 检查环境变量配置是否正确
3. 确认 CRDs 已安装

### Q3: RBAC 权限错误

**原因**: ServiceAccount 权限不足

**解决**:
```bash
# 检查 RBAC
kubectl get clusterrolebinding karpenter -o yaml
kubectl get clusterrole karpenter -o yaml

# 重新应用
kubectl apply -f deploy/rbac.yaml
```

### Q4: ConfigMap 找不到

**原因**: ConfigMap 未创建或命名空间错误

**解决**:
```bash
# 检查 ConfigMap
kubectl get configmap -n karpenter

# 重新创建
kubectl apply -f deploy/configmap.yaml
```

## 📋 快速命令参考

```bash
# 查看所有资源
kubectl get all -n karpenter

# 查看日志
kubectl logs -n karpenter -l app=karpenter -f

# 重启控制器
kubectl rollout restart deployment/karpenter -n karpenter

# 查看 ConfigMap
kubectl get configmap -n karpenter karpenter-cds-config -o yaml

# 编辑 ConfigMap
kubectl edit configmap -n karpenter karpenter-cds-config

# 查看 NodePools
kubectl get nodepools -o wide

# 查看 NodeClaims
kubectl get nodeclaims -o wide

# 查看事件
kubectl get events -n karpenter --sort-by='.lastTimestamp'

# 完全清理
kubectl delete -f deploy/
kubectl delete namespace karpenter
```

## 🎯 下一步

完成部署后：

1. ✅ 验证控制器正常运行
2. ⏳ 集成 CDS SDK（参考 README.md）
3. ⏳ 实现 API 调用（参考 ARCHITECTURE.md）
4. ⏳ 测试实例创建和删除
5. ⏳ 添加监控和告警

## 📚 相关文档

- [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md) - 详细部署指南
- [README.md](README.md) - 项目说明
- [ARCHITECTURE.md](ARCHITECTURE.md) - 架构设计
- [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) - 项目结构


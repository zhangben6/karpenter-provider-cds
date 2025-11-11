# Architecture Overview

## 设计理念

karpenter-provider-cds 是一个简化的 Karpenter 云厂商提供程序，专为 CDS 云平台设计。相比完整的 Karpenter 提供程序（如 AWS、阿里云等），本项目采用更简洁的设计：

- **无 CRD 依赖**：使用 ConfigMap 存储配置，无需维护自定义资源定义
- **简化的实例管理**：只支持按需实例，不涉及竞价实例的复杂逻辑
- **清晰的代码结构**：易于理解和扩展

## 核心组件

### 1. CloudProvider (`pkg/cloudprovider/`)

CloudProvider 是 Karpenter 核心接口的实现，负责：

- **Create**: 根据 NodeClaim 创建云主机实例
- **List**: 列出所有由 Karpenter 管理的实例
- **Get**: 获取单个实例的信息
- **Delete**: 删除实例
- **GetInstanceTypes**: 返回可用的实例类型
- **IsDrifted**: 检查节点是否漂移（本实现中简化为不检查）

### 2. Instance Provider (`pkg/providers/instance/`)

Instance Provider 封装了与 CDS API 的交互：

```go
type Provider interface {
    Create(context.Context, *karpv1.NodeClaim, []*cloudprovider.InstanceType) (*Instance, error)
    Get(context.Context, string) (*Instance, error)
    List(context.Context) ([]*Instance, error)
    Delete(context.Context, string) error
}
```

当前实现包含占位符代码，需要替换为实际的 CDS SDK 调用。

### 3. InstanceType Provider (`pkg/providers/instancetype/`)

提供可用的实例类型信息：

- 实例类型规格（CPU、内存、网络等）
- 可用区信息
- 价格信息
- 实例的 Requirements（用于调度匹配）

当前实现返回静态的实例类型列表，生产环境应从 CDS API 动态获取。

### 4. Config Provider (`pkg/providers/config/`)

从 ConfigMap 读取配置：

```yaml
securityGroupId: "sg-xxxxx"
subnetId: "subnet-xxxxx"
imageId: "img-ubuntu2204"
keyPairName: "my-keypair"
tags:
  Environment: "production"
```

### 5. Operator (`pkg/operator/`)

负责初始化和启动 Karpenter 控制器：

- 解析环境变量配置
- 初始化 CDS 客户端
- 创建各个 Provider
- 注册健康检查

## 工作流程

### 节点创建流程

```
1. Pod 无法调度（Pending）
   ↓
2. Karpenter 检测到资源不足
   ↓
3. Karpenter 调用 CloudProvider.Create()
   ↓
4. CloudProvider 选择合适的实例类型
   ↓
5. Instance Provider 调用 CDS API 创建虚拟机
   ↓
6. 虚拟机启动并加入集群
   ↓
7. Pod 被调度到新节点
```

### 节点删除流程

```
1. 节点空闲超过阈值或被标记为可删除
   ↓
2. Karpenter 调用 CloudProvider.Delete()
   ↓
3. Instance Provider 调用 CDS API 删除虚拟机
   ↓
4. 节点从集群中移除
```

## 配置说明

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| CLUSTER_NAME | 集群名称 | "" |
| CLUSTER_ID | 集群 ID | "" |
| CDS_ENDPOINT | CDS API 端点 | "https://cds-api.example.com" |
| CDS_REGION | CDS 区域 | "cn-hangzhou" |
| CONFIG_MAP_NAME | ConfigMap 名称 | "karpenter-cds-config" |
| CONFIG_MAP_NAMESPACE | ConfigMap 命名空间 | "karpenter" |

### ConfigMap 配置

参见 `deploy/configmap.yaml`。

### NodePool 配置

参见 `examples/nodepool.yaml`。

## 扩展指南

### 集成 CDS SDK

1. 在 `go.mod` 中添加 CDS SDK 依赖
2. 在 `pkg/operator/operator.go` 中初始化 CDS 客户端
3. 在 `pkg/providers/instance/instance.go` 中实现实际的 API 调用

### 添加更多实例类型

在 `pkg/providers/instancetype/instancetype.go` 中的 `getStaticInstanceTypes()` 函数添加：

```go
{
    Name: "ecs.g7.large",
    Requirements: scheduling.NewRequirements(
        scheduling.NewRequirement(corev1.LabelInstanceTypeStable, corev1.NodeSelectorOpIn, "ecs.g7.large"),
        scheduling.NewRequirement(corev1.LabelArchStable, corev1.NodeSelectorOpIn, "amd64"),
        scheduling.NewRequirement(corev1.LabelOSStable, corev1.NodeSelectorOpIn, "linux"),
    ),
    Offerings: []cloudprovider.Offering{
        {
            Requirements: scheduling.NewRequirements(
                scheduling.NewRequirement(corev1.LabelTopologyZone, corev1.NodeSelectorOpIn, "zone-a"),
            ),
            Price:     0.15,
            Available: true,
        },
    },
    Capacity: corev1.ResourceList{
        corev1.ResourceCPU:    resource.MustParse("2"),
        corev1.ResourceMemory: resource.MustParse("8Gi"),
        corev1.ResourcePods:   resource.MustParse("110"),
    },
    Overhead: &cloudprovider.InstanceTypeOverhead{
        KubeReserved: corev1.ResourceList{
            corev1.ResourceCPU:    resource.MustParse("100m"),
            corev1.ResourceMemory: resource.MustParse("500Mi"),
        },
    },
}
```

### 支持竞价实例

如果需要支持竞价实例（Spot），可以参考阿里云 provider 的实现：

1. 在 InstanceType 的 Offerings 中添加 spot 类型
2. 在 Instance Provider 的 Create 方法中根据 capacityType 调用不同的 API
3. 添加价格历史跟踪和可用性缓存

## 测试

### 单元测试

```bash
make test
```

### 本地运行

```bash
# 配置环境变量
export CLUSTER_NAME=my-cluster
export CDS_ENDPOINT=https://cds-api.example.com
export CDS_REGION=cn-hangzhou

# 运行
make run
```

### 部署到集群

```bash
# 构建镜像并部署
make apply

# 查看日志
kubectl logs -n karpenter -l app=karpenter -f
```

## 依赖关系

```
cmd/controller
    ↓
pkg/operator
    ↓
pkg/cloudprovider
    ↓
pkg/providers/{instance,instancetype,config}
```

## 最佳实践

1. **错误处理**：所有 CDS API 调用都应有适当的错误处理和重试机制
2. **日志记录**：使用结构化日志，便于问题排查
3. **指标收集**：暴露 Prometheus 指标，监控创建/删除操作
4. **资源标签**：为所有创建的资源打上 Karpenter 管理标签
5. **幂等性**：确保操作的幂等性，避免重复创建

## 与阿里云 Provider 的主要区别

| 特性 | 阿里云 Provider | CDS Provider |
|-----|----------------|-------------|
| 配置存储 | ECSNodeClass CRD | ConfigMap |
| 实例类型 | 动态从 API 获取 | 静态配置（可扩展） |
| 竞价实例 | 支持 | 不支持（简化） |
| 镜像管理 | 复杂的镜像家族 | 简单的镜像 ID |
| 网络配置 | VSwitch 选择器 | 单一 SubnetID |
| 安全组 | 多安全组支持 | 单一安全组 |

## 未来改进

1. 添加 CDS SDK 集成
2. 支持更多实例类型
3. 添加指标和监控
4. 实现健康检查机制
5. 添加集成测试
6. 支持多可用区
7. 优化实例选择算法


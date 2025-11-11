# 项目结构说明

## 目录结构

```
karpenter-provider-cds/
├── cmd/                            # 命令行入口
│   └── controller/                 # 控制器主程序
│       └── main.go                 # 程序入口，初始化并启动控制器
│
├── pkg/                            # 核心代码包
│   ├── cloudprovider/             # CloudProvider 实现
│   │   └── cloudprovider.go       # 实现 Karpenter 的 CloudProvider 接口
│   │
│   ├── operator/                  # Operator 初始化
│   │   ├── operator.go            # Operator 主逻辑，初始化各个组件
│   │   └── options/               # 配置选项
│   │       └── options.go         # 从环境变量读取配置
│   │
│   └── providers/                 # 各种 Provider 实现
│       ├── instance/              # 实例管理
│       │   └── instance.go        # 创建、删除、查询 CDS 虚拟机实例
│       │
│       ├── instancetype/          # 实例类型
│       │   └── instancetype.go    # 定义可用的实例类型（CPU、内存等）
│       │
│       └── config/                # 配置管理
│           └── configmap.go       # 从 ConfigMap 读取配置
│
├── deploy/                         # Kubernetes 部署清单
│   ├── namespace.yaml              # 命名空间定义
│   ├── rbac.yaml                   # 服务账号和权限配置
│   ├── configmap.yaml              # CDS 配置（安全组、子网、镜像等）
│   └── deployment.yaml             # Karpenter 控制器部署
│
├── examples/                       # 示例配置
│   ├── nodepool.yaml               # NodePool 示例（定义节点池）
│   └── inflate-deployment.yaml     # 测试工作负载（用于验证自动扩容）
│
├── hack/                           # 开发脚本
│   ├── boilerplate.go.txt          # Go 文件头部模板
│   ├── boilerplate.sh              # 添加文件头部的脚本
│   └── toolchain.sh                # 安装开发工具链
│
├── go.mod                          # Go 模块定义
├── go.sum                          # Go 依赖锁定
├── Makefile                        # 构建和部署命令
├── Dockerfile                      # Docker 镜像构建
├── .gitignore                      # Git 忽略文件
├── .golangci.yml                   # Linter 配置
├── LICENSE                         # Apache 2.0 许可证
├── README.md                       # 项目说明（英文）
├── ARCHITECTURE.md                 # 架构设计文档
├── QUICKSTART.md                   # 快速开始指南
└── PROJECT_STRUCTURE.md            # 本文件
```

## 核心文件详解

### 1. `cmd/controller/main.go`

程序入口，负责：
- 创建 Karpenter 核心 Operator
- 创建 CDS CloudProvider
- 注册健康检查
- 启动控制器

**关键代码：**
```go
ctx, op := operator.NewOperator(coreoperator.NewOperator())
cdsCloudProvider := cloudprovider.New(...)
op.WithControllers(...).Start(ctx)
```

### 2. `pkg/operator/operator.go`

Operator 初始化逻辑：
- 解析环境变量配置
- 创建 CDS 客户端（占位符）
- 初始化各个 Provider
- 返回配置好的 Operator

**需要扩展的地方：**
```go
// TODO: 替换为真实的 CDS SDK 客户端
func NewCDSClient(ctx context.Context) *CDSClient {
    // 这里需要集成真实的 CDS SDK
}
```

### 3. `pkg/cloudprovider/cloudprovider.go`

实现 Karpenter 的 CloudProvider 接口：

| 方法 | 说明 |
|-----|------|
| `Create()` | 根据 NodeClaim 创建 CDS 实例 |
| `List()` | 列出所有 Karpenter 管理的实例 |
| `Get()` | 获取单个实例信息 |
| `Delete()` | 删除实例 |
| `GetInstanceTypes()` | 获取可用实例类型 |
| `IsDrifted()` | 检查节点配置漂移 |

### 4. `pkg/providers/instance/instance.go`

实例管理核心逻辑：

```go
type Provider interface {
    Create(ctx, nodeClaim, instanceTypes) (*Instance, error)
    Get(ctx, id) (*Instance, error)
    List(ctx) ([]*Instance, error)
    Delete(ctx, id) error
}
```

**当前状态：**
- ✅ 接口定义完整
- ⚠️ 实现为占位符，返回模拟数据
- ❌ 需要集成 CDS SDK

### 5. `pkg/providers/instancetype/instancetype.go`

定义可用的实例类型：

```go
{
    Name: "ecs.c7.large",
    Capacity: {
        CPU:    "2",
        Memory: "4Gi",
        Pods:   "110",
    },
    Offerings: [...],  // 可用区和价格
}
```

**扩展方法：**
- 添加更多实例类型到 `getStaticInstanceTypes()`
- 或从 CDS API 动态获取

### 6. `pkg/providers/config/configmap.go`

从 ConfigMap 读取配置：

```go
type Config struct {
    SecurityGroupID string
    SubnetID        string
    ImageID         string
    KeyPairName     string
    UserData        string
    Tags            map[string]string
}
```

配置来源：`deploy/configmap.yaml`

### 7. `deploy/` 目录

Kubernetes 部署清单：

| 文件 | 说明 |
|-----|------|
| `namespace.yaml` | 创建 `karpenter` 命名空间 |
| `rbac.yaml` | 服务账号、ClusterRole、ClusterRoleBinding |
| `configmap.yaml` | CDS 配置（需要自定义） |
| `deployment.yaml` | Karpenter 控制器部署（需要自定义环境变量） |

### 8. `examples/` 目录

示例配置文件：

| 文件 | 说明 |
|-----|------|
| `nodepool.yaml` | NodePool 定义（节点池配置） |
| `inflate-deployment.yaml` | 测试工作负载（用于触发自动扩容） |

## 工作流程图

```
┌─────────────────┐
│  Pending Pods   │  Pod 无法调度
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   Karpenter     │  检测资源需求
│   Controller    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  CloudProvider  │  选择实例类型
│  .Create()      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Instance       │  调用 CDS API
│  Provider       │  创建虚拟机
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  CDS Instance   │  实例启动
│  (Running)      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Node Joins     │  节点加入集群
│  Cluster        │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Pod Scheduled  │  Pod 被调度
└─────────────────┘
```

## 配置流程

### 1. 环境变量 → Options

`deploy/deployment.yaml` 中的环境变量通过 `pkg/operator/options/options.go` 解析：

```
CLUSTER_NAME → options.ClusterName
CDS_ENDPOINT → options.CDSEndpoint
CDS_REGION   → options.CDSRegion
```

### 2. ConfigMap → Config

`deploy/configmap.yaml` 中的配置通过 `pkg/providers/config/configmap.go` 读取：

```yaml
securityGroupId → config.SecurityGroupID
subnetId        → config.SubnetID
imageId         → config.ImageID
```

## 扩展点

### 1. 集成 CDS SDK

**文件：** `pkg/operator/operator.go`

```go
import "github.com/your-company/cds-sdk-go"

func NewCDSClient(ctx context.Context) *CDSClient {
    opts := options.FromContext(ctx)
    
    client, err := cdssdk.NewClient(&cdssdk.Config{
        Endpoint:  opts.CDSEndpoint,
        Region:    opts.CDSRegion,
        AccessKey: opts.CDSAccessKey,
        SecretKey: opts.CDSSecretKey,
    })
    
    return &CDSClient{client: client}
}
```

### 2. 实现 API 调用

**文件：** `pkg/providers/instance/instance.go`

```go
func (p *DefaultProvider) Create(ctx, nodeClaim, instanceTypes) (*Instance, error) {
    // 调用 CDS API
    resp, err := p.cdsClient.CreateInstance(&cds.CreateInstanceRequest{
        InstanceType:    selectedType.Name,
        ImageId:         config.ImageID,
        SecurityGroupId: config.SecurityGroupID,
        SubnetId:        config.SubnetID,
        UserData:        config.UserData,
        Tags:            config.Tags,
    })
    
    // 转换为 Instance 对象
    return &Instance{
        ID:     resp.InstanceId,
        Type:   selectedType.Name,
        Status: resp.Status,
        // ...
    }, nil
}
```

### 3. 添加实例类型

**文件：** `pkg/providers/instancetype/instancetype.go`

在 `getStaticInstanceTypes()` 函数中添加：

```go
{
    Name: "ecs.g7.4xlarge",
    Capacity: corev1.ResourceList{
        corev1.ResourceCPU:    resource.MustParse("16"),
        corev1.ResourceMemory: resource.MustParse("64Gi"),
        corev1.ResourcePods:   resource.MustParse("110"),
    },
    // ...
}
```

## 开发命令

```bash
# 安装工具链
make toolchain

# 本地运行
make run

# 构建镜像
make image

# 部署到集群
make apply

# 运行测试
make test

# 代码检查
make verify

# 清理
make delete
```

## 依赖关系图

```
cmd/controller/main.go
    ↓
pkg/operator/operator.go
    ↓
    ├── pkg/cloudprovider/cloudprovider.go
    │       ↓
    │       ├── pkg/providers/instance/instance.go
    │       └── pkg/providers/instancetype/instancetype.go
    │
    └── pkg/operator/options/options.go
            ↓
            └── pkg/providers/config/configmap.go
```

## 与阿里云 Provider 的对比

| 组件 | 阿里云 Provider | CDS Provider | 说明 |
|-----|----------------|-------------|------|
| 配置 | ECSNodeClass CRD | ConfigMap | CDS 使用 ConfigMap 简化配置 |
| 实例类型 | 动态 API 查询 | 静态列表 | CDS 可扩展为动态查询 |
| SDK | 阿里云 SDK | 占位符 | 需要集成 CDS SDK |
| 网络 | VSwitch 选择器 | 单一 SubnetID | CDS 简化网络配置 |
| 镜像 | 镜像家族 | 单一镜像 ID | CDS 简化镜像管理 |

## 下一步

1. ✅ 项目框架已搭建
2. ⏳ 需要集成 CDS SDK
3. ⏳ 需要实现真实的 API 调用
4. ⏳ 需要添加更多实例类型
5. ⏳ 需要添加测试用例

## 获取帮助

- 阅读 [README.md](README.md) - 完整的项目说明
- 阅读 [ARCHITECTURE.md](ARCHITECTURE.md) - 架构设计文档
- 阅读 [QUICKSTART.md](QUICKSTART.md) - 快速开始指南
- 查看 [Karpenter 官方文档](https://karpenter.sh)


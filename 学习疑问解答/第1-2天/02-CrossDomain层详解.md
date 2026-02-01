# CrossDomain 层详解

## 📚 什么是 CrossDomain？

**CrossDomain（跨领域）** 是 DDD 架构中的一个设计模式，用于解决**同级别 Domain 之间的调用问题**。

### 问题背景

在 DDD 架构中，Domain 层应该保持独立，不应该直接依赖其他 Domain。但是，在实际业务中，Domain A 经常需要调用 Domain B 的功能。

**传统方式（有问题）：**
```
Domain A (Conversation)
    ↓ 直接依赖
Domain B (Agent)
```
❌ 问题：会产生循环依赖，破坏领域边界

**CrossDomain 方式（正确）：**
```
Domain A (Conversation)
    ↓ 通过接口调用
CrossDomain (Agent Interface)
    ↓ 实现
Domain B (Agent)
```
✅ 好处：解耦、避免循环依赖、保持领域边界

---

## 🏗️ CrossDomain 的架构

### 三层结构

```
crossdomain/{domain}/
├── contract.go    # 接口定义（契约）
├── model/         # 模型定义（DTO）
└── impl/          # 接口实现（适配器）
```

### 核心组件

1. **Contract（契约）** - `contract.go`
   - 定义接口
   - 提供全局访问方法（`DefaultSVC()`、`SetDefaultSVC()`）

2. **Model（模型）** - `model/`
   - 定义跨领域的数据模型
   - 不依赖 Domain 层的 Entity

3. **Impl（实现）** - `impl/`
   - 实现接口
   - 将 Domain Service 适配为 CrossDomain 接口

---

## 🔄 工作原理

### 1. 初始化阶段（应用启动时）

```
应用启动
    ↓
application.Init()
    ↓
初始化所有 Domain Service
    ↓
将 Domain Service 注册到 CrossDomain
    ↓
CrossDomain.SetDefaultSVC(impl)
```

**代码位置：** `application/application.go`

```go
// 初始化智能体服务
singleAgentSVC, err := singleagent.InitService(...)

// 将智能体服务注册到 CrossDomain
crossagent.SetDefaultSVC(
    singleagentImpl.InitDomainService(singleAgentSVC.DomainSVC)
)
```

**关键点：**
- 在应用启动时，所有 Domain Service 初始化完成后
- 将每个 Domain Service 包装成 CrossDomain 接口
- 通过 `SetDefaultSVC()` 注册到全局变量

### 2. 使用阶段（运行时）

```
Domain A 需要调用 Domain B
    ↓
通过 CrossDomain.DefaultSVC() 获取接口
    ↓
调用接口方法
    ↓
CrossDomain Impl 转发到 Domain B Service
    ↓
Domain B Service 执行逻辑
```

**代码示例：** `domain/conversation/agentrun/internal/singleagent_run.go`

```go
// Conversation Domain 需要调用 Agent Domain
func (art *AgentRuntime) AgentStreamExecute(ctx context.Context) error {
    // 1. 构建请求参数（使用 CrossDomain 的模型）
    ar := &crossagent.AgentRuntime{
        AgentID:    art.GetRunMeta().AgentID,
        UserID:     art.GetRunMeta().UserID,
        // ...
    }
    
    // 2. 通过 CrossDomain 调用 Agent Domain
    streamer, err := crossagent.DefaultSVC().StreamExecute(ctx, ar)
    if err != nil {
        return err
    }
    
    // 3. 处理返回结果
    // ...
}
```

---

## 📊 完整流程图

### 初始化流程

```
┌─────────────────────────────────────┐
│   application.Init()                 │
│   应用初始化                          │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│   initComplexServices()              │
│   初始化复杂服务                       │
│   - singleAgentSVC                   │
│   - conversationSVC                  │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│   crossagent.SetDefaultSVC()         │
│   注册到 CrossDomain                 │
│                                      │
│   singleagentImpl.InitDomainService │
│   (将 Domain Service 包装成接口)     │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│   CrossDomain 全局变量               │
│   defaultSVC = &impl{                │
│       DomainSVC: singleAgentSVC      │
│   }                                  │
└─────────────────────────────────────┘
```

### 调用流程

```
┌─────────────────────────────────────┐
│  Domain A (Conversation)           │
│  需要调用 Agent 功能                 │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│  crossagent.DefaultSVC()            │
│  获取 CrossDomain 接口               │
│  (返回全局注册的 defaultSVC)         │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│  CrossDomain Impl                   │
│  (impl.StreamExecute)               │
│  1. 转换参数（CrossDomain Model →   │
│     Domain Entity）                  │
│  2. 调用 Domain Service             │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│  Domain B Service (Agent)            │
│  执行实际业务逻辑                      │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│  返回结果                             │
│  (Domain Entity → CrossDomain Model) │
└─────────────────────────────────────┘
```

---

## 💻 代码详解

### 1. Contract（接口定义）

**文件：** `crossdomain/agent/contract.go`

```go
package agent

// SingleAgent 接口定义
// 注意：这个接口不依赖任何 Domain 层的类型
type SingleAgent interface {
    StreamExecute(ctx context.Context, agentRuntime *AgentRuntime) (*schema.StreamReader[*model.AgentEvent], error)
    ObtainAgentByIdentity(ctx context.Context, identity *model.AgentIdentity) (*model.SingleAgent, error)
    GetSingleAgentDraft(ctx context.Context, agentID int64) (*model.SingleAgent, error)
}

// 全局变量，存储默认实现
var defaultSVC SingleAgent

// DefaultSVC 获取默认实现
// 其他 Domain 通过这个函数获取接口
func DefaultSVC() SingleAgent {
    return defaultSVC
}

// SetDefaultSVC 设置默认实现
// 在应用初始化时调用
func SetDefaultSVC(svc SingleAgent) {
    defaultSVC = svc
}
```

**关键点：**
- 接口定义在 `crossdomain` 包中，不依赖 Domain 层
- 使用全局变量 `defaultSVC` 存储实现
- 提供 `DefaultSVC()` 供其他 Domain 调用
- 提供 `SetDefaultSVC()` 供应用初始化时注册

### 2. Impl（接口实现）

**文件：** `crossdomain/agent/impl/single_agent.go`

```go
package impl

import (
    crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
    singleagent "github.com/coze-dev/coze-studio/backend/domain/agent/singleagent/service"
)

// impl 实现 CrossDomain 接口
type impl struct {
    DomainSVC singleagent.SingleAgent  // 实际的 Domain Service
}

// InitDomainService 初始化 CrossDomain 服务
// 将 Domain Service 包装成 CrossDomain 接口
func InitDomainService(c singleagent.SingleAgent) crossagent.SingleAgent {
    return &impl{
        DomainSVC: c,  // 保存 Domain Service 的引用
    }
}

// StreamExecute 实现 CrossDomain 接口
func (c *impl) StreamExecute(ctx context.Context, agentRuntime *crossagent.AgentRuntime) (*schema.StreamReader[*model.AgentEvent], error) {
    // 1. 转换参数（CrossDomain Model → Domain Entity）
    singleAgentStreamExecReq := c.buildSingleAgentStreamExecuteReq(ctx, agentRuntime)
    
    // 2. 调用实际的 Domain Service
    streamEvent, err := c.DomainSVC.StreamExecute(ctx, singleAgentStreamExecReq)
    
    // 3. 返回结果（Domain Entity → CrossDomain Model）
    return streamEvent, err
}
```

**关键点：**
- `impl` 结构体持有 Domain Service 的引用
- 实现 CrossDomain 接口的所有方法
- 在方法中转换参数和返回值（适配器模式）

### 3. 使用示例

**文件：** `domain/conversation/agentrun/internal/singleagent_run.go`

```go
package internal

import (
    crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
)

func (art *AgentRuntime) AgentStreamExecute(ctx context.Context) error {
    // 1. 构建请求参数（使用 CrossDomain 的模型）
    ar := &crossagent.AgentRuntime{
        AgentID:    art.GetRunMeta().AgentID,
        UserID:     art.GetRunMeta().UserID,
        // ...
    }
    
    // 2. 通过 CrossDomain 调用 Agent Domain
    // 注意：这里只依赖 crossdomain 包，不直接依赖 domain/agent 包
    streamer, err := crossagent.DefaultSVC().StreamExecute(ctx, ar)
    if err != nil {
        return err
    }
    
    // 3. 处理返回结果
    // ...
}
```

**关键点：**
- Conversation Domain 只依赖 `crossdomain/agent` 包
- 不直接依赖 `domain/agent` 包
- 通过 `DefaultSVC()` 获取接口并调用

---

## 🎯 为什么需要 CrossDomain？

### 问题1：循环依赖

**场景：** Conversation Domain 需要调用 Agent Domain，Agent Domain 也需要调用 Conversation Domain

**没有 CrossDomain：**
```
Conversation Domain
    ↓ 依赖
Agent Domain
    ↓ 依赖
Conversation Domain  ❌ 循环依赖！
```

**有 CrossDomain：**
```
Conversation Domain
    ↓ 依赖
CrossDomain (Agent Interface)
    ↓ 实现
Agent Domain
    ↓ 依赖
CrossDomain (Conversation Interface)
    ↓ 实现
Conversation Domain  ✅ 无循环依赖！
```

### 问题2：领域边界

**DDD 原则：** Domain 层应该保持独立，不应该直接依赖其他 Domain

**没有 CrossDomain：**
```go
// Conversation Domain 直接依赖 Agent Domain
import "domain/agent/singleagent/service"

func Run() {
    agentSVC := singleagent.NewService()  // ❌ 直接依赖
    agentSVC.Execute()
}
```

**有 CrossDomain：**
```go
// Conversation Domain 只依赖 CrossDomain
import "crossdomain/agent"

func Run() {
    agentSVC := crossagent.DefaultSVC()  // ✅ 通过接口调用
    agentSVC.Execute()
}
```

### 问题3：测试困难

**没有 CrossDomain：**
- 测试 Conversation Domain 需要真实初始化 Agent Domain
- 测试复杂，耦合度高

**有 CrossDomain：**
- 可以 Mock CrossDomain 接口
- 测试简单，解耦

---

## 🔍 实际应用场景

### 场景1：Conversation 调用 Agent

**需求：** 对话服务需要执行智能体

**代码位置：**
- 调用方：`domain/conversation/agentrun/internal/singleagent_run.go`
- 接口定义：`crossdomain/agent/contract.go`
- 接口实现：`crossdomain/agent/impl/single_agent.go`
- 实际服务：`domain/agent/singleagent/service/`

**调用流程：**
```
Conversation Domain
    ↓ crossagent.DefaultSVC().StreamExecute()
CrossDomain (Agent Interface)
    ↓ impl.StreamExecute()
Agent Domain Service
    ↓ 执行智能体逻辑
返回结果
```

### 场景2：Workflow 调用 Plugin

**需求：** 工作流需要执行插件工具

**代码位置：**
- 调用方：`domain/workflow/plugin/plugin.go`
- 接口定义：`crossdomain/plugin/contract.go`
- 接口实现：`crossdomain/plugin/impl/plugin.go`
- 实际服务：`domain/plugin/service/`

**调用示例：**
```go
// Workflow Domain 中
tools, plugin, err := crossplugin.DefaultSVC().BatchGetSaasPluginToolsInfo(ctx, []int64{pluginID})
```

### 场景3：Agent 调用 Plugin

**需求：** 智能体需要调用插件工具

**实现方式：**
- Agent Domain 通过 CrossDomain 调用 Plugin Domain
- 保持领域边界清晰

---

## 📝 设计模式

CrossDomain 使用了以下设计模式：

### 1. 适配器模式（Adapter Pattern）

```
CrossDomain Impl 作为适配器
    ↓
将 CrossDomain 接口适配到 Domain Service
```

### 2. 依赖倒置原则（DIP）

```
高层模块（Conversation Domain）
    ↓ 依赖抽象（CrossDomain Interface）
低层模块（Agent Domain）
```

### 3. 服务定位器模式（Service Locator）

```
通过 DefaultSVC() 全局获取服务
```

---

## 🎓 关键理解点

### 1. 为什么用全局变量？

**问题：** 为什么不使用依赖注入？

**答案：**
- 简化使用：Domain 层不需要传递依赖
- 避免循环依赖：如果通过参数传递，可能产生循环
- 全局单例：整个应用只有一个实现实例

**注意：**
- 全局变量在应用启动时初始化
- 一旦设置，不应该再修改

### 2. 为什么需要 Model 层？

**问题：** 为什么不直接使用 Domain Entity？

**答案：**
- 解耦：CrossDomain Model 不依赖 Domain Entity
- 版本兼容：可以独立演化
- 接口稳定：Domain Entity 变化不影响接口

### 3. 如何避免循环依赖？

**关键：**
- Domain A 依赖 CrossDomain B（接口）
- Domain B 依赖 CrossDomain A（接口）
- CrossDomain 之间不互相依赖
- 形成有向无环图（DAG）

---

## 🔧 如何添加新的 CrossDomain

### 步骤1：定义接口

**文件：** `crossdomain/{domain}/contract.go`

```go
package {domain}

type Service interface {
    Method1(ctx context.Context, req *Model.Request) (*Model.Response, error)
    Method2(ctx context.Context, id int64) (*Model.Data, error)
}

var defaultSVC Service

func DefaultSVC() Service {
    return defaultSVC
}

func SetDefaultSVC(svc Service) {
    defaultSVC = svc
}
```

### 步骤2：定义模型

**文件：** `crossdomain/{domain}/model/`

```go
package model

type Request struct {
    ID int64
    // ...
}

type Response struct {
    Data string
    // ...
}
```

### 步骤3：实现接口

**文件：** `crossdomain/{domain}/impl/{domain}_impl.go`

```go
package impl

import (
    crossdomain "github.com/coze-dev/coze-studio/backend/crossdomain/{domain}"
    domain "github.com/coze-dev/coze-studio/backend/domain/{domain}/service"
)

type impl struct {
    DomainSVC domain.Service
}

func InitDomainService(c domain.Service) crossdomain.Service {
    return &impl{
        DomainSVC: c,
    }
}

func (i *impl) Method1(ctx context.Context, req *model.Request) (*model.Response, error) {
    // 转换参数
    domainReq := convertToDomainReq(req)
    
    // 调用 Domain Service
    domainResp, err := i.DomainSVC.Method1(ctx, domainReq)
    if err != nil {
        return nil, err
    }
    
    // 转换返回值
    return convertToCrossDomainResp(domainResp), nil
}
```

### 步骤4：注册服务

**文件：** `application/application.go`

```go
// 在 Init() 函数中
crossdomain.SetDefaultSVC(
    impl.InitDomainService(domainSVC.DomainSVC)
)
```

---

## 📊 总结

### CrossDomain 的优势

1. **解耦**：Domain 之间不直接依赖
2. **避免循环依赖**：通过接口解耦
3. **保持领域边界**：符合 DDD 原则
4. **易于测试**：可以 Mock 接口
5. **接口稳定**：Domain 变化不影响接口

### 核心机制

1. **全局注册**：应用启动时注册所有 CrossDomain 服务
2. **接口调用**：Domain 通过 `DefaultSVC()` 获取接口
3. **适配器模式**：Impl 层适配 Domain Service 到接口
4. **模型转换**：CrossDomain Model 与 Domain Entity 转换

### 使用原则

1. ✅ Domain 之间通过 CrossDomain 调用
2. ✅ CrossDomain 只定义接口，不包含业务逻辑
3. ✅ 使用 CrossDomain Model，不使用 Domain Entity
4. ❌ Domain 之间不直接依赖
5. ❌ CrossDomain 之间不互相依赖

---

## 🔗 相关文件

- `application/application.go` - CrossDomain 服务注册
- `crossdomain/{domain}/contract.go` - 接口定义
- `crossdomain/{domain}/impl/` - 接口实现
- `domain/{domain}/` - 实际 Domain Service

---

**希望这个解释能帮助你理解 CrossDomain 层！如果还有疑问，欢迎继续提问。** 🚀


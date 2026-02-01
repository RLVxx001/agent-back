# Domain 和 CrossDomain 的关系详解

## 🤔 你的困惑

你可能看到了：
- Domain Entity 使用了 CrossDomain Model
- Domain Service 调用了 CrossDomain 接口
- CrossDomain Impl 调用了 Domain Service

感觉像是"互相调用"，但实际上它们的关系是**单向的、有层次的**。

---

## 📊 核心关系图

```
┌─────────────────────────────────────────────────────────┐
│                    Domain 层                             │
│                                                          │
│  ┌──────────────────┐      ┌──────────────────┐       │
│  │ Domain A          │      │ Domain B          │       │
│  │ (Conversation)    │      │ (Agent)           │       │
│  │                   │      │                   │       │
│  │ Entity            │      │ Entity            │       │
│  │ - 使用 Model      │      │ - 使用 Model      │       │
│  │   (来自 Cross)    │      │   (来自 Cross)    │       │
│  │                   │      │                   │       │
│  │ Service           │      │ Service           │       │
│  │ - 调用 CrossDomain│      │ - 实现业务逻辑     │       │
│  │   接口            │      │                   │       │
│  └─────────┬─────────┘      └─────────┬─────────┘       │
│            │                          │                 │
│            │ 调用                      │ 被调用          │
│            ↓                          ↑                 │
└────────────┼──────────────────────────┼─────────────────┘
             │                          │
             │                          │
┌────────────┼──────────────────────────┼─────────────────┐
│            │                          │                 │
│  ┌─────────▼──────────┐   ┌──────────▼─────────┐      │
│  │ CrossDomain        │   │ CrossDomain        │      │
│  │ (Agent Interface)  │   │ (Agent Impl)       │      │
│  │                    │   │                    │      │
│  │ - 定义接口         │   │ - 实现接口         │      │
│  │ - 提供 Model       │   │ - 调用 Domain      │      │
│  │ - DefaultSVC()     │   │   Service          │      │
│  └────────────────────┘   └────────────────────┘      │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

---

## 🔍 三种关系详解

### 关系1：Domain Entity 使用 CrossDomain Model

**位置：** `domain/agent/singleagent/entity/single_agent.go`

```go
package entity

import (
    model "github.com/coze-dev/coze-studio/backend/crossdomain/agent/model"
)

// Domain Entity 嵌入了 CrossDomain Model
type SingleAgent struct {
    *model.SingleAgent  // ← 使用 CrossDomain Model
}
```

**为什么这样设计？**

1. **共享数据结构**：Model 是跨领域共享的数据结构
2. **避免重复定义**：不需要在 Domain 中重复定义相同的数据结构
3. **保持一致性**：确保跨领域传递的数据结构一致

**关键理解：**
- ✅ Domain Entity **可以使用** CrossDomain Model（因为 Model 只是数据结构）
- ❌ Domain Entity **不应该依赖** CrossDomain 的接口（接口是用于调用的）

---

### 关系2：Domain Service 调用 CrossDomain 接口

**位置：** `domain/conversation/agentrun/internal/agent_info.go`

```go
package internal

import (
    crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
    singleagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent/model"
)

// Conversation Domain 调用 Agent Domain
func getAgentInfo(ctx context.Context, agentID int64) (*singleagent.SingleAgent, error) {
    // 通过 CrossDomain 接口调用
    agentInfo, err := crossagent.DefaultSVC().ObtainAgentByIdentity(ctx, &singleagent.AgentIdentity{
        AgentID: agentID,
        // ...
    })
    return agentInfo, err
}
```

**调用流程：**
```
Conversation Domain Service
    ↓ 调用
CrossDomain Interface (Agent)
    ↓ 转发
CrossDomain Impl
    ↓ 调用
Agent Domain Service
```

**关键理解：**
- ✅ Domain A 通过 CrossDomain 接口调用 Domain B
- ✅ 这样 Domain A 不直接依赖 Domain B
- ✅ 避免了循环依赖

---

### 关系3：CrossDomain Impl 调用 Domain Service

**位置：** `crossdomain/agent/impl/single_agent.go`

```go
package impl

import (
    crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
    singleagent "github.com/coze-dev/coze-studio/backend/domain/agent/singleagent/service"
)

type impl struct {
    DomainSVC singleagent.SingleAgent  // ← 持有 Domain Service 的引用
}

// 实现 CrossDomain 接口
func (c *impl) StreamExecute(ctx context.Context, agentRuntime *crossagent.AgentRuntime) error {
    // 转换参数
    req := c.buildSingleAgentStreamExecuteReq(ctx, agentRuntime)
    
    // 调用实际的 Domain Service
    streamEvent, err := c.DomainSVC.StreamExecute(ctx, req)  // ← 调用 Domain Service
    
    return streamEvent, err
}
```

**关键理解：**
- ✅ CrossDomain Impl **持有** Domain Service 的引用
- ✅ CrossDomain Impl **调用** Domain Service（适配器模式）
- ✅ 这是**单向依赖**：CrossDomain → Domain

---

## 🎯 完整调用链示例

### 场景：Conversation 需要执行 Agent

```
步骤1: Conversation Domain Service
┌─────────────────────────────────────┐
│ domain/conversation/agentrun/       │
│ internal/singleagent_run.go         │
│                                     │
│ func AgentStreamExecute() {         │
│     // 构建请求参数                  │
│     ar := &crossagent.AgentRuntime{│
│         AgentID: agentID,           │
│         ...                         │
│     }                               │
│                                     │
│     // 调用 CrossDomain 接口        │
│     streamer, err :=                │
│         crossagent.DefaultSVC()     │ ← 步骤2
│         .StreamExecute(ctx, ar)     │
│ }                                   │
└─────────────────────────────────────┘
              │
              ↓
步骤2: CrossDomain Interface
┌─────────────────────────────────────┐
│ crossdomain/agent/contract.go       │
│                                     │
│ func DefaultSVC() SingleAgent {     │
│     return defaultSVC  // 返回全局注册的实现
│ }                                   │
└─────────────────────────────────────┘
              │
              ↓
步骤3: CrossDomain Impl
┌─────────────────────────────────────┐
│ crossdomain/agent/impl/            │
│ single_agent.go                     │
│                                     │
│ func (c *impl) StreamExecute(...) { │
│     // 转换参数                     │
│     req := c.buildRequest(...)      │
│                                     │
│     // 调用 Domain Service          │ ← 步骤4
│     return c.DomainSVC              │
│         .StreamExecute(ctx, req)    │
│ }                                   │
└─────────────────────────────────────┘
              │
              ↓
步骤4: Agent Domain Service
┌─────────────────────────────────────┐
│ domain/agent/singleagent/service/  │
│ single_agent.go                     │
│                                     │
│ func (s *service) StreamExecute(...)│
│     // 执行实际的业务逻辑            │
│     // 调用 LLM、工具等              │
│     return events, nil              │
│ }                                   │
└─────────────────────────────────────┘
```

---

## 🔄 依赖方向（重要！）

### 正确的依赖方向

```
Domain A (Conversation)
    ↓ 依赖（调用）
CrossDomain (Agent Interface)
    ↓ 依赖（实现）
CrossDomain Impl
    ↓ 依赖（调用）
Domain B (Agent Service)
```

**关键点：**
1. **Domain → CrossDomain**：Domain 依赖 CrossDomain 接口（单向）
2. **CrossDomain Impl → Domain**：Impl 依赖 Domain Service（单向）
3. **Domain → Domain**：Domain 之间**不直接依赖**（通过 CrossDomain）

### 错误的依赖方向（避免！）

```
❌ Domain A 直接依赖 Domain B
❌ CrossDomain 依赖其他 CrossDomain
❌ Domain Entity 依赖 CrossDomain 接口（应该只使用 Model）
```

---

## 💡 为什么看起来像"互相调用"？

### 你的困惑来源

你可能看到了：

1. **Domain Entity 使用 CrossDomain Model**
   ```go
   // Domain Entity
   type SingleAgent struct {
       *model.SingleAgent  // ← 使用了 CrossDomain Model
   }
   ```
   **这不是调用，只是使用数据结构！**

2. **Domain Service 调用 CrossDomain**
   ```go
   // Conversation Domain
   crossagent.DefaultSVC().StreamExecute(...)  // ← 调用 CrossDomain
   ```
   **这是调用，但方向是：Domain → CrossDomain**

3. **CrossDomain Impl 调用 Domain Service**
   ```go
   // CrossDomain Impl
   c.DomainSVC.StreamExecute(...)  // ← 调用 Domain Service
   ```
   **这也是调用，但方向是：CrossDomain → Domain**

### 实际上不是"互相调用"

**正确的理解：**

```
Domain A (Conversation)
    ↓ 调用（需要 Agent 功能）
CrossDomain (Agent Interface)
    ↓ 转发（适配器）
CrossDomain Impl
    ↓ 调用（执行实际逻辑）
Domain B (Agent Service)
```

**这是单向的调用链，不是互相调用！**

---

## 📝 三种关系的总结

### 1. Domain Entity 使用 CrossDomain Model

**关系类型：** 使用（Use）

**方向：** Domain Entity → CrossDomain Model

**目的：** 共享数据结构，避免重复定义

**代码示例：**
```go
// Domain Entity
type SingleAgent struct {
    *model.SingleAgent  // 使用 Model
}
```

### 2. Domain Service 调用 CrossDomain 接口

**关系类型：** 依赖（Depend）

**方向：** Domain Service → CrossDomain Interface

**目的：** 调用其他 Domain 的功能，避免直接依赖

**代码示例：**
```go
// Domain Service
agentInfo, err := crossagent.DefaultSVC().ObtainAgentByIdentity(...)
```

### 3. CrossDomain Impl 调用 Domain Service

**关系类型：** 实现（Implement）

**方向：** CrossDomain Impl → Domain Service

**目的：** 将 Domain Service 适配为 CrossDomain 接口

**代码示例：**
```go
// CrossDomain Impl
func (c *impl) StreamExecute(...) {
    return c.DomainSVC.StreamExecute(...)  // 调用 Domain Service
}
```

---

## 🎓 关键理解点

### 1. Domain 和 CrossDomain 不是同级关系

**错误理解：**
```
Domain ←→ CrossDomain  (同级，互相调用)
```

**正确理解：**
```
Domain (业务逻辑层)
    ↓
CrossDomain (接口适配层)
    ↓
Domain (业务逻辑层)
```

CrossDomain 是**中间层**，用于连接不同的 Domain。

### 2. 依赖是单向的

**依赖方向：**
```
Domain A → CrossDomain → Domain B
```

**不是：**
```
Domain A ←→ Domain B  (互相依赖，会产生循环依赖)
```

### 3. Model 只是数据结构

**Model 的作用：**
- 定义跨领域共享的数据结构
- 不包含业务逻辑
- 可以被 Domain Entity 使用

**Model 不是接口：**
- Domain Entity 可以使用 Model（数据结构）
- Domain Service 调用 Interface（接口）

---

## 🔍 实际代码示例

### 示例1：Domain Entity 使用 Model

**文件：** `domain/agent/singleagent/entity/single_agent.go`

```go
package entity

import (
    model "github.com/coze-dev/coze-studio/backend/crossdomain/agent/model"
)

// Domain Entity 使用 CrossDomain Model
type SingleAgent struct {
    *model.SingleAgent  // 嵌入 Model，复用数据结构
}

// 类型别名，直接使用 Model 中的类型
type AgentIdentity = model.AgentIdentity
type ExecuteRequest = model.ExecuteRequest
```

**理解：**
- ✅ Entity 使用 Model 作为数据结构
- ✅ 这是**使用关系**，不是调用关系
- ✅ Model 只是数据，没有业务逻辑

### 示例2：Domain Service 调用 CrossDomain

**文件：** `domain/conversation/agentrun/internal/agent_info.go`

```go
package internal

import (
    crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
    singleagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent/model"
)

// Conversation Domain 调用 Agent Domain
func getAgentInfo(ctx context.Context, agentID int64) (*singleagent.SingleAgent, error) {
    // 通过 CrossDomain 接口调用
    agentInfo, err := crossagent.DefaultSVC().ObtainAgentByIdentity(ctx, &singleagent.AgentIdentity{
        AgentID: agentID,
    })
    return agentInfo, err
}
```

**理解：**
- ✅ Conversation Domain 通过 CrossDomain 调用 Agent Domain
- ✅ 不直接依赖 `domain/agent` 包
- ✅ 只依赖 `crossdomain/agent` 包（接口）

### 示例3：CrossDomain Impl 调用 Domain Service

**文件：** `crossdomain/agent/impl/single_agent.go`

```go
package impl

import (
    crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
    singleagent "github.com/coze-dev/coze-studio/backend/domain/agent/singleagent/service"
)

type impl struct {
    DomainSVC singleagent.SingleAgent  // 持有 Domain Service
}

// 实现 CrossDomain 接口
func (c *impl) StreamExecute(ctx context.Context, agentRuntime *crossagent.AgentRuntime) (*schema.StreamReader[*model.AgentEvent], error) {
    // 转换参数（CrossDomain Model → Domain Entity）
    req := c.buildSingleAgentStreamExecuteReq(ctx, agentRuntime)
    
    // 调用 Domain Service
    streamEvent, err := c.DomainSVC.StreamExecute(ctx, req)
    
    return streamEvent, err
}
```

**理解：**
- ✅ CrossDomain Impl 持有 Domain Service 的引用
- ✅ Impl 实现 CrossDomain 接口
- ✅ Impl 调用 Domain Service 执行实际逻辑

---

## 📊 关系总结表

| 关系 | 方向 | 类型 | 目的 | 示例 |
|------|------|------|------|------|
| Entity 使用 Model | Entity → Model | 使用 | 共享数据结构 | `type SingleAgent struct { *model.SingleAgent }` |
| Service 调用 Interface | Service → Interface | 依赖 | 调用其他 Domain | `crossagent.DefaultSVC().StreamExecute()` |
| Impl 调用 Service | Impl → Service | 实现 | 适配 Domain Service | `c.DomainSVC.StreamExecute()` |

---

## 🎯 记忆口诀

1. **Entity 用 Model**：Domain Entity 使用 CrossDomain Model（数据结构）
2. **Service 调 Interface**：Domain Service 调用 CrossDomain Interface（接口）
3. **Impl 调 Service**：CrossDomain Impl 调用 Domain Service（实现）

**依赖方向：**
```
Domain → CrossDomain → Domain
（单向，不循环）
```

---

## 💡 常见误解

### 误解1：Domain 和 CrossDomain 互相调用

**错误理解：**
```
Domain ←→ CrossDomain
```

**正确理解：**
```
Domain A → CrossDomain → Domain B
（单向调用链）
```

### 误解2：Entity 调用 CrossDomain

**错误理解：**
```
Entity → CrossDomain Interface
```

**正确理解：**
```
Entity → CrossDomain Model (只是使用数据结构)
Service → CrossDomain Interface (调用接口)
```

### 误解3：CrossDomain 是独立的 Domain

**错误理解：**
```
Domain A
Domain B
CrossDomain (独立的 Domain)
```

**正确理解：**
```
Domain A
    ↓
CrossDomain (接口适配层)
    ↓
Domain B
```

---

## 🔗 相关文件

- `domain/agent/singleagent/entity/single_agent.go` - Entity 使用 Model
- `domain/conversation/agentrun/internal/agent_info.go` - Service 调用 Interface
- `crossdomain/agent/impl/single_agent.go` - Impl 调用 Service
- `crossdomain/agent/contract.go` - 接口定义
- `crossdomain/agent/model/single_agent.go` - Model 定义

---

**希望这个解释能帮你理清 Domain 和 CrossDomain 的关系！如果还有疑问，欢迎继续提问。** 🚀


# 扣子后端架构快速参考

## 🏗️ 项目架构图

```
┌─────────────────────────────────────────────────────────┐
│                    API Layer (api/)                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │ Handler  │  │  Model   │  │  Router  │              │
│  └──────────┘  └──────────┘  └──────────┘              │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│            Application Layer (application/)              │
│  ┌──────────────┐  ┌──────────────┐                     │
│  │ Conversation │  │ SingleAgent  │  ...                │
│  └──────────────┘  └──────────────┘                     │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│              Domain Layer (domain/)                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │ Entity   │  │ Service  │  │Repository│              │
│  └──────────┘  └──────────┘  └──────────┘              │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│        Infrastructure Layer (infra/)                     │
│  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐                 │
│  │  DB  │  │Redis │  │  ES  │  │ MQ   │  ...            │
│  └──────┘  └──────┘  └──────┘  └──────┘                 │
└─────────────────────────────────────────────────────────┘
```

## 📁 目录结构说明

### 1. API 层 (`api/`)
```
api/
├── handler/coze/        # HTTP 处理器（类似 Controller）
├── model/              # API 请求/响应模型
├── router/             # 路由注册
└── middleware/         # 中间件（认证、日志等）
```

**职责：**
- 接收 HTTP 请求
- 参数验证和转换
- 调用 Application 层
- 返回 HTTP 响应

### 2. Application 层 (`application/`)
```
application/
├── conversation/       # 对话应用服务
├── singleagent/        # 智能体应用服务
├── workflow/           # 工作流应用服务
├── plugin/             # 插件应用服务
├── knowledge/          # 知识库应用服务
└── memory/             # 记忆应用服务
```

**职责：**
- 协调多个 Domain 服务
- 事务管理
- 业务流程编排
- 数据转换（DTO ↔ Entity）

### 3. Domain 层 (`domain/`)
```
domain/
├── agent/singleagent/     # 智能体领域
│   ├── entity/            # 实体（业务对象）
│   ├── service/           # 领域服务
│   └── repository/        # 仓储接口
├── conversation/          # 对话领域
│   ├── agentrun/          # Agent 运行
│   ├── conversation/      # 对话会话
│   └── message/           # 消息
├── plugin/                 # 插件领域
├── workflow/               # 工作流领域
└── knowledge/              # 知识库领域
```

**职责：**
- 核心业务逻辑
- 领域模型定义
- 业务规则实现

### 4. Infrastructure 层 (`infra/`)
```
infra/
├── rdb/              # 关系数据库
├── cache/            # 缓存
├── es/               # Elasticsearch
├── embedding/        # 向量化
├── eventbus/         # 事件总线
└── storage/          # 对象存储
```

**职责：**
- 技术实现细节
- 外部服务集成
- 数据持久化

### 5. CrossDomain 层 (`crossdomain/`)
```
crossdomain/
├── agent/            # 智能体跨领域接口
├── conversation/     # 对话跨领域接口
└── plugin/           # 插件跨领域接口
```

**职责：**
- 领域间解耦
- 接口契约定义

---

## 🔄 典型调用流程

### 示例：用户发送消息

```
1. HTTP Request
   POST /api/conversation/chat
   ↓
2. Handler (api/handler/coze/agent_run.go)
   - 解析请求参数
   - 参数验证
   ↓
3. Application (application/conversation/openapi_agent_run.go)
   - 检查 Agent 和 Conversation
   - 构建 AgentRunRequest
   ↓
4. Domain Service (domain/conversation/agentrun/service/)
   - 执行 Agent 运行逻辑
   - 调用 SingleAgent Service
   ↓
5. Domain Service (domain/agent/singleagent/service/)
   - 获取 Agent 配置
   - 调用 Plugin Service
   ↓
6. Domain Service (domain/plugin/service/)
   - 执行工具调用
   ↓
7. Repository (domain/*/repository/)
   - 数据持久化
   ↓
8. Infrastructure (infra/)
   - 数据库操作
   - 缓存操作
```

---

## 🎯 核心模块关系

```
┌─────────────┐
│   Agent     │◄──┐
│ (智能体)     │   │
└─────────────┘   │
      │           │
      │ uses      │
      ▼           │
┌─────────────┐   │
│  Plugin     │───┘
│  (工具)      │
└─────────────┘
      │
      │ uses
      ▼
┌─────────────┐
│ Knowledge   │
│ (知识库)     │
└─────────────┘
      │
      │ uses
      ▼
┌─────────────┐
│  Memory     │
│  (记忆)      │
└─────────────┘
```

---

## 🔑 关键概念

### Agent (智能体)
- **位置**: `domain/agent/singleagent/`
- **职责**: 智能体的核心配置和逻辑
- **包含**: 提示词、工具列表、知识库列表、工作流等

### Conversation (对话)
- **位置**: `domain/conversation/`
- **职责**: 管理对话会话和消息
- **包含**: 
  - `conversation/` - 对话会话实体
  - `message/` - 消息实体
  - `agentrun/` - Agent 运行记录

### Plugin (插件/工具)
- **位置**: `domain/plugin/`
- **职责**: 插件管理和执行
- **包含**: API 工具、OAuth 认证、工具执行

### Workflow (工作流)
- **位置**: `domain/workflow/`
- **职责**: 工作流编排和执行
- **包含**: 节点定义、执行引擎、画布管理

### Knowledge (知识库)
- **位置**: `domain/knowledge/`
- **职责**: 知识库管理和检索
- **包含**: 文档处理、向量化、检索逻辑

### Memory (记忆)
- **位置**: `domain/memory/`
- **职责**: 数据库和变量管理
- **包含**: 
  - `database/` - 数据库连接和查询
  - `variables/` - 变量存储

---

## 📊 数据流向

### 写入流程
```
API Request
  → Handler (参数解析)
  → Application (业务编排)
  → Domain Service (业务逻辑)
  → Repository (数据访问)
  → Infrastructure (数据库/缓存)
```

### 读取流程
```
API Request
  → Handler
  → Application
  → Domain Service
  → Repository
  → Infrastructure (数据库/缓存/ES)
  → Domain Entity
  → Application DTO
  → Handler Response
```

---

## 🛠️ 技术栈速查

| 技术 | 用途 | 位置 |
|------|------|------|
| Hertz | Web 框架 | `main.go`, `api/router/` |
| GORM | ORM | `infra/rdb/` |
| Redis | 缓存 | `infra/cache/` |
| Elasticsearch | 搜索 | `infra/es/` |
| Milvus | 向量数据库 | `infra/embedding/` |
| RocketMQ | 消息队列 | `infra/eventbus/` |

---

## 💡 快速定位代码

### 想找某个 API 的实现？
1. 查看 `api/router/coze/api.go` 找到路由
2. 找到对应的 Handler（`api/handler/coze/`）
3. 追踪到 Application Service
4. 追踪到 Domain Service

### 想找某个业务逻辑？
1. 确定所属领域（Agent/Conversation/Plugin等）
2. 查看 `domain/{domain}/service/`
3. 查看相关的 Entity 和 Repository

### 想找数据库操作？
1. 查看 `domain/{domain}/repository/`
2. 查看 `domain/{domain}/internal/dal/`（数据访问层）

---

## 🎓 学习路径速查

1. **入门** → `main.go` → `application/application.go`
2. **对话流程** → `application/conversation/` → `domain/conversation/`
3. **Agent 管理** → `application/singleagent/` → `domain/agent/`
4. **插件系统** → `application/plugin/` → `domain/plugin/`
5. **工作流** → `application/workflow/` → `domain/workflow/`
6. **知识库** → `application/knowledge/` → `domain/knowledge/`

---

## 📝 常用命令

```bash
# 运行项目
go run main.go

# 查看依赖
go mod graph

# 运行测试
go test ./...

# 格式化代码
go fmt ./...
```

---

快速参考完成！建议结合 `LEARNING_GUIDE.md` 一起使用。


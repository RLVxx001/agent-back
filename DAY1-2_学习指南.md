# 第1-2天学习指南：理解项目架构和入口

## 📋 学习目标

通过这两天的学习，你需要：
1. ✅ 理解项目的整体架构（DDD 分层架构）
2. ✅ 理解应用的启动流程
3. ✅ 理解服务的初始化顺序和依赖关系
4. ✅ 理解路由注册和中间件机制
5. ✅ 能够追踪一个简单 API 的完整调用链

---

## 📚 第一天：项目入口和启动流程

### 1. 阅读 `main.go`（已添加中文注释）

**文件位置：** `main.go`

**学习重点：**
- 应用的启动流程
- 环境变量加载
- 日志级别设置
- HTTP 服务器启动
- 中间件链的执行顺序

**关键代码流程：**
```
main()
  ├─ setCrashOutput()          # 设置崩溃日志
  ├─ loadEnv()                  # 加载环境变量
  ├─ setLogLevel()              # 设置日志级别
  ├─ application.Init()         # 初始化应用服务（核心！）
  └─ startHttpServer()          # 启动 HTTP 服务器
      ├─ 配置服务器选项
      ├─ 注册中间件（注意顺序！）
      └─ 注册路由
```

**中间件执行顺序（重要！）：**
1. `ContextCacheMW()` - 上下文缓存（必须在最前面）
2. `RequestInspectorMW()` - 请求检查（必须在第二位）
3. `SetHostMW()` - 设置 Host
4. `SetLogIDMW()` - 设置日志 ID
5. `corsHandler` - CORS 处理
6. `AccessLogMW()` - 访问日志
7. `OpenapiAuthMW()` - OpenAPI 认证
8. `SessionAuthMW()` - Session 认证
9. `I18nMW()` - 国际化（必须在 SessionAuthMW 之后）

**实践建议：**
- 运行项目，观察启动日志
- 尝试修改日志级别，看看日志输出的变化
- 查看 `crash.log` 文件（如果程序崩溃）

---

### 2. 阅读 `application/application.go`（已添加中文注释）

**文件位置：** `application/application.go`

**学习重点：**
- 服务的分层初始化
- 依赖注入模式
- 服务之间的依赖关系

**服务初始化顺序（三层架构）：**

```
第1层：基础设施（Infrastructure）
  └─ appinfra.Init()
      ├─ 数据库（MySQL）
      ├─ 缓存（Redis）
      ├─ 对象存储（OSS）
      ├─ 搜索引擎（Elasticsearch）
      ├─ 向量数据库（Milvus）
      └─ 消息队列（RocketMQ）

第2层：基础服务（Basic Services）
  └─ initBasicServices()
      ├─ 用户服务（User）
      ├─ 上传服务（Upload）
      ├─ 提示词服务（Prompt）
      ├─ 模板服务（Template）
      ├─ 连接器服务（Connector）
      ├─ 模型管理服务（ModelMgr）
      ├─ OpenAPI 认证服务（OpenAuth）
      └─ 权限服务（Permission）

第3层：主要服务（Primary Services）
  └─ initPrimaryServices()
      ├─ 插件服务（Plugin）
      ├─ 记忆服务（Memory）
      ├─ 知识库服务（Knowledge）
      ├─ 工作流服务（Workflow）
      ├─ 快捷命令服务（Shortcut）
      └─ 应用服务（App）

第4层：复杂服务（Complex Services）
  └─ initComplexServices()
      ├─ 智能体服务（SingleAgent）
      ├─ 搜索服务（Search）
      └─ 对话服务（Conversation）
```

**依赖关系图：**
```
基础设施（Infra）
    ↓
基础服务（Basic Services）
    ↓
主要服务（Primary Services）
    ↓
复杂服务（Complex Services）
```

**关键理解点：**
1. **为什么分层？**
   - 基础服务只依赖基础设施，不依赖其他业务服务
   - 主要服务依赖基础服务
   - 复杂服务依赖主要服务
   - 这样可以避免循环依赖，保证初始化顺序

2. **依赖注入模式：**
   - 每个服务通过 `ServiceComponents` 结构体接收依赖
   - 例如：`toPluginServiceComponents()` 方法组装插件服务需要的依赖

3. **CrossDomain 层：**
   - 用于领域间的解耦
   - 提供统一的接口契约
   - 在服务初始化完成后注册

**实践建议：**
- 画一个服务依赖关系图
- 理解为什么某些服务必须在其他服务之前初始化
- 查看 `application/base/appinfra/app_infra.go` 了解基础设施初始化

---

### 3. 阅读 `api/router/register.go`（已添加中文注释）

**文件位置：** `api/router/register.go`

**学习重点：**
- 路由注册机制
- 静态文件服务
- 404 处理

**关键理解点：**
1. **路由注册：**
   - `coze.Register(r)` 注册所有业务 API 路由
   - 路由定义在 `api/router/coze/api.go`（自动生成）

2. **静态文件：**
   - `/static/*` - 静态资源（JS、CSS、图片等）
   - `/` 和 `/sign` - 前端入口页面
   - `/admin/*` - 管理后台页面

3. **404 处理：**
   - API 路径（/api/*, /v1/*, /v3/*）返回 JSON 格式错误
   - 其他路径返回前端页面（前端处理路由）

**实践建议：**
- 查看 `api/router/coze/api.go` 了解路由定义
- 尝试访问不同的路径，观察响应

---

## 📚 第二天：架构分层理解

### 1. DDD 分层架构概览

**项目采用领域驱动设计（DDD）架构，分为四层：**

```
┌─────────────────────────────────────────┐
│         API 层 (api/)                    │
│  - Handler（处理器，类似 Controller）     │
│  - Model（请求/响应模型）                │
│  - Router（路由）                        │
│  - Middleware（中间件）                  │
└─────────────────────────────────────────┘
                  ↓
┌─────────────────────────────────────────┐
│    Application 层 (application/)         │
│  - Application Service（应用服务）       │
│  - 业务流程编排                          │
│  - 事务管理                              │
└─────────────────────────────────────────┘
                  ↓
┌─────────────────────────────────────────┐
│      Domain 层 (domain/)                 │
│  - Entity（实体，业务对象）              │
│  - Service（领域服务，核心业务逻辑）     │
│  - Repository（仓储接口）                │
└─────────────────────────────────────────┘
                  ↓
┌─────────────────────────────────────────┐
│  Infrastructure 层 (infra/)              │
│  - 数据库、缓存、消息队列等              │
│  - 外部服务集成                          │
└─────────────────────────────────────────┘
```

### 2. 各层职责详解

#### API 层（`api/`）
**职责：**
- 接收 HTTP 请求
- 参数验证和转换
- 调用 Application 层
- 返回 HTTP 响应

**关键目录：**
- `api/handler/coze/` - HTTP 处理器
- `api/model/` - 请求/响应模型
- `api/router/` - 路由注册
- `api/middleware/` - 中间件

**示例：**
```go
// api/handler/coze/agent_run.go
func AgentRun(ctx context.Context, c *app.RequestContext) {
    // 1. 解析请求参数
    // 2. 调用 Application 层
    // 3. 返回响应
}
```

#### Application 层（`application/`）
**职责：**
- 协调多个 Domain 服务
- 业务流程编排
- 事务管理
- 数据转换（DTO ↔ Entity）

**关键目录：**
- `application/conversation/` - 对话应用服务
- `application/singleagent/` - 智能体应用服务
- `application/plugin/` - 插件应用服务

**示例：**
```go
// application/conversation/openapi_agent_run.go
func (a *OpenapiAgentRunApplication) OpenapiAgentRun(...) {
    // 1. 检查 Agent 和 Conversation
    // 2. 构建 AgentRunRequest
    // 3. 调用 Domain Service
    // 4. 处理响应
}
```

#### Domain 层（`domain/`）
**职责：**
- 核心业务逻辑
- 领域模型定义
- 业务规则实现

**关键目录：**
- `domain/agent/singleagent/` - 智能体领域
- `domain/conversation/` - 对话领域
- `domain/plugin/` - 插件领域

**结构：**
```
domain/{domain}/
  ├─ entity/        # 实体（业务对象）
  ├─ service/       # 领域服务（核心业务逻辑）
  ├─ repository/    # 仓储接口
  └─ internal/       # 内部实现（数据访问层等）
```

#### Infrastructure 层（`infra/`）
**职责：**
- 技术实现细节
- 外部服务集成
- 数据持久化

**关键目录：**
- `infra/rdb/` - 关系数据库
- `infra/cache/` - 缓存
- `infra/es/` - Elasticsearch
- `infra/embedding/` - 向量化

### 3. 依赖方向

**重要原则：依赖方向只能向下！**

```
API 层
  ↓ 依赖
Application 层
  ↓ 依赖
Domain 层
  ↓ 依赖
Infrastructure 层
```

**不允许：**
- ❌ Domain 层依赖 Application 层
- ❌ Infrastructure 层依赖 Domain 层

**为什么？**
- 保证业务逻辑（Domain）的独立性
- 可以替换基础设施而不影响业务逻辑
- 便于测试（可以 Mock Infrastructure）

### 4. CrossDomain 层（`crossdomain/`）

**作用：**
- 领域间解耦
- 提供统一的接口契约

**结构：**
```
crossdomain/{domain}/
  ├─ contract.go    # 接口定义
  ├─ model/         # 模型定义
  └─ impl/           # 接口实现
```

**使用场景：**
- 当 Domain A 需要调用 Domain B 时
- 通过 CrossDomain 接口，避免直接依赖

---

## 🎯 实践任务

### 任务1：追踪一个 API 调用

选择一个简单的 API，从请求到响应完整追踪：

**推荐 API：** `GET /api/admin/config/basic/get`

**追踪路径：**
1. `main.go` - 请求进入
2. `api/router/coze/api.go` - 路由匹配
3. `api/middleware/` - 中间件执行
4. `api/handler/coze/` - Handler 处理
5. `application/` - Application Service
6. `domain/` - Domain Service
7. `infra/` - 基础设施（数据库查询等）
8. 返回响应

**实践步骤：**
1. 在关键位置添加日志
2. 运行项目，发送请求
3. 观察日志输出，理解执行流程

### 任务2：画架构图

画出以下图表：
1. 服务初始化顺序图
2. 分层架构图
3. 一个 API 的调用流程图

### 任务3：理解依赖关系

回答以下问题：
1. 为什么基础服务必须在主要服务之前初始化？
2. 为什么对话服务依赖智能体服务？
3. 如果要在知识库服务中使用插件服务，应该怎么做？

---

## 📖 推荐阅读顺序

### 第一天
1. ✅ `main.go` - 理解启动流程
2. ✅ `application/application.go` - 理解服务初始化
3. ✅ `api/router/register.go` - 理解路由注册
4. `application/base/appinfra/app_infra.go` - 理解基础设施初始化

### 第二天
1. 阅读各层的示例代码
2. 理解依赖关系
3. 完成实践任务

---

## 🔍 常见问题

### Q1: 为什么中间件的顺序很重要？
**A:** 中间件按照注册顺序依次执行，类似洋葱模型。例如：
- `ContextCacheMW` 必须在最前面，因为它初始化上下文缓存
- `RequestInspectorMW` 必须在第二位，因为它需要检查请求
- `I18nMW` 必须在 `SessionAuthMW` 之后，因为它需要用户信息

### Q2: 为什么服务要分层初始化？
**A:** 避免循环依赖。如果服务 A 依赖服务 B，那么 B 必须在 A 之前初始化。

### Q3: Application 层和 Domain 层的区别？
**A:** 
- **Application 层**：业务流程编排，协调多个 Domain 服务
- **Domain 层**：核心业务逻辑，单一职责

例如：
- Application 层：创建智能体时，需要调用用户服务、权限服务等
- Domain 层：智能体的业务规则（如何创建、如何验证等）

---

## ✅ 学习检查清单

- [ ] 能够说出应用的启动流程
- [ ] 理解中间件的执行顺序
- [ ] 理解服务的三层初始化（Basic → Primary → Complex）
- [ ] 理解 DDD 四层架构（API → Application → Domain → Infrastructure）
- [ ] 理解依赖方向（只能向下）
- [ ] 能够追踪一个简单 API 的完整调用链
- [ ] 能够画出服务依赖关系图

---

## 📝 学习笔记模板

### 启动流程
```
1. main() 函数执行
2. 设置崩溃日志
3. 加载环境变量
4. 设置日志级别
5. 初始化应用服务
   - 初始化基础设施
   - 初始化基础服务
   - 初始化主要服务
   - 初始化复杂服务
6. 启动 HTTP 服务器
   - 配置服务器
   - 注册中间件
   - 注册路由
```

### 服务依赖关系
```
基础设施
  ↓
基础服务（用户、上传、提示词等）
  ↓
主要服务（插件、记忆、知识库、工作流等）
  ↓
复杂服务（智能体、搜索、对话）
```

### 关键文件
- `main.go` - 应用入口
- `application/application.go` - 服务初始化
- `api/router/register.go` - 路由注册
- `application/base/appinfra/app_infra.go` - 基础设施初始化

---

## 🎓 下一步

完成第1-2天的学习后，你应该：
1. 对项目整体架构有清晰的理解
2. 能够追踪一个 API 的调用流程
3. 理解服务的初始化顺序

**接下来：** 进入第3-5天，学习核心业务流程（Conversation、Agent、Plugin）

---

祝你学习顺利！🚀


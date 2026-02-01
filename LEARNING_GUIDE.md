# 扣子 Go-Agent 后端学习指南

## 📚 项目概览

这是一个基于 **CloudWeGo Hertz** 框架的 Go 后端项目，采用 **DDD（领域驱动设计）** 架构。

### 技术栈
- **Web 框架**: CloudWeGo Hertz (类似 Gin，字节跳动开源)
- **架构模式**: DDD (领域驱动设计)
- **数据库**: GORM + MySQL
- **缓存**: Redis
- **消息队列**: RocketMQ/Kafka
- **向量数据库**: Milvus
- **搜索引擎**: Elasticsearch

### 核心业务模块
1. **Agent (智能体)** - 单智能体管理
2. **Conversation (对话)** - 对话、消息、Agent运行
3. **Workflow (工作流)** - 工作流编排和执行
4. **Plugin (插件)** - 插件系统
5. **Knowledge (知识库)** - 知识库管理
6. **Memory (记忆)** - 数据库和变量管理
7. **Search (搜索)** - 资源搜索

---

## 🎯 学习路径（建议顺序）

### 第一阶段：理解项目架构和入口（1-2天）

#### 1. 项目入口和启动流程
**必读文件：**
- `main.go` - 应用入口，了解启动流程
- `application/application.go` - 服务初始化，理解依赖注入
- `api/router/register.go` - 路由注册

**学习重点：**
- Hertz 框架的基本使用（类似 Gin）
- 中间件链的执行顺序
- 服务的分层初始化（basic → primary → complex）

**实践建议：**
- 运行项目，观察启动日志
- 追踪一个简单 API 的完整调用链

#### 2. 架构分层理解
**目录结构：**
```
api/          - API 层（Handler、Model、Router）
application/  - 应用层（Application Service）
domain/       - 领域层（Entity、Service、Repository）
crossdomain/  - 跨领域接口（Contract、Impl）
infra/        - 基础设施层（数据库、缓存、消息队列等）
```

**学习重点：**
- DDD 分层架构：API → Application → Domain → Infrastructure
- 各层的职责和边界
- 依赖方向：上层依赖下层

---

### 第二阶段：核心业务流程（3-5天）

#### 3. 对话流程（Conversation）- **核心模块，优先学习**

**推荐阅读顺序：**
1. `api/handler/coze/agent_run.go` - API 入口
2. `application/conversation/openapi_agent_run.go` - 应用层处理
3. `domain/conversation/agentrun/service/` - Agent 运行服务
4. `domain/agent/singleagent/` - 智能体领域逻辑

**关键文件：**
- `application/conversation/agent_run.go` - Agent 运行逻辑
- `application/conversation/message.go` - 消息处理
- `domain/conversation/agentrun/service/agent_run_service.go` - 核心执行逻辑

**学习重点：**
- 用户消息如何触发 Agent 运行
- Agent 如何调用工具（Plugin）
- 流式响应（SSE）的实现
- 消息的存储和检索

**实践建议：**
- 追踪一次完整的对话流程
- 理解 AgentRun 的状态机

#### 4. 智能体管理（SingleAgent）

**推荐阅读顺序：**
1. `api/handler/coze/draftbot_*.go` - Bot CRUD API
2. `application/singleagent/` - 应用层
3. `domain/agent/singleagent/service/` - 领域服务

**关键文件：**
- `application/singleagent/single_agent.go` - 智能体管理
- `domain/agent/singleagent/entity/` - 智能体实体

**学习重点：**
- 智能体的创建、更新、发布流程
- 智能体配置（提示词、工具、知识库等）

#### 5. 插件系统（Plugin）

**推荐阅读顺序：**
1. `api/handler/coze/plugin_*.go` - 插件 API
2. `application/plugin/` - 插件应用层
3. `domain/plugin/service/` - 插件领域服务

**关键文件：**
- `domain/plugin/service/exec_tool.go` - 工具执行
- `domain/plugin/service/plugin_auth.go` - 插件认证
- `domain/plugin/service/agent_tool.go` - Agent 工具调用

**学习重点：**
- 插件如何注册和发现
- 插件如何被 Agent 调用
- OAuth 认证流程
- API 工具的执行机制

---

### 第三阶段：高级功能（5-7天）

#### 6. 工作流（Workflow）

**推荐阅读顺序：**
1. `api/handler/coze/workflow_*.go` - 工作流 API
2. `application/workflow/` - 工作流应用层
3. `domain/workflow/service/` - 工作流执行引擎

**关键文件：**
- `domain/workflow/internal/execute/` - 执行引擎
- `domain/workflow/internal/nodes/` - 节点实现
- `application/workflow/chatflow.go` - 对话流

**学习重点：**
- 工作流的节点类型和执行逻辑
- 工作流的编排和执行
- 工作流与 Agent 的关系

#### 7. 知识库（Knowledge）

**推荐阅读顺序：**
1. `api/handler/coze/knowledge_*.go` - 知识库 API
2. `application/knowledge/` - 知识库应用层
3. `domain/knowledge/service/` - 知识库服务

**关键文件：**
- `domain/knowledge/service/retrieve.go` - 检索逻辑
- `domain/knowledge/processor/` - 文档处理
- `infra/document/` - 文档解析

**学习重点：**
- 文档如何被解析和分块
- 向量化存储和检索
- RAG（检索增强生成）的实现

#### 8. 记忆系统（Memory）

**推荐阅读顺序：**
1. `api/handler/coze/memory_*.go` - 记忆 API
2. `application/memory/` - 记忆应用层
3. `domain/memory/` - 记忆领域

**关键文件：**
- `domain/memory/database/` - 数据库管理
- `domain/memory/variables/` - 变量管理

**学习重点：**
- 数据库连接和查询
- 变量存储和检索
- 记忆如何被 Agent 使用

---

### 第四阶段：底层实现（7-10天）

#### 9. 基础设施层（Infrastructure）

**推荐阅读：**
- `infra/rdb/` - 关系数据库
- `infra/embedding/` - 向量化
- `infra/es/` - Elasticsearch
- `infra/eventbus/` - 事件总线
- `infra/cache/` - 缓存

**学习重点：**
- 数据库连接池管理
- 向量数据库的使用
- 事件驱动的架构
- 缓存策略

#### 10. 跨领域接口（CrossDomain）

**推荐阅读：**
- `crossdomain/` - 跨领域接口定义
- 理解 Contract 和 Impl 的分离

**学习重点：**
- 领域间的解耦设计
- 接口契约的定义

---

## 🔍 学习方法建议

### 1. 从 API 到 Domain 的追踪法
选择一个 API 端点，从 Handler → Application → Domain → Repository 完整追踪：
```
示例：POST /api/conversation/chat
1. api/handler/coze/agent_run.go
2. application/conversation/openapi_agent_run.go
3. domain/conversation/agentrun/service/
4. domain/agent/singleagent/service/
5. domain/plugin/service/
```

### 2. 画流程图
- 对话流程
- Agent 执行流程
- 插件调用流程
- 工作流执行流程

### 3. 使用调试工具
- 设置断点追踪代码执行
- 查看日志了解执行路径
- 使用 Postman/curl 测试 API

### 4. 阅读测试文件
- `*_test.go` 文件通常包含使用示例
- 测试用例展示了组件的使用方式

### 5. 关注设计模式
- Repository 模式（数据访问）
- Service 模式（业务逻辑）
- Factory 模式（对象创建）
- Strategy 模式（策略选择）

---

## 📖 推荐阅读顺序（按优先级）

### 高优先级（必须理解）
1. ✅ `main.go` - 入口
2. ✅ `application/application.go` - 初始化
3. ✅ `application/conversation/openapi_agent_run.go` - 对话入口
4. ✅ `domain/conversation/agentrun/service/` - Agent 运行
5. ✅ `domain/agent/singleagent/service/` - 智能体管理
6. ✅ `domain/plugin/service/exec_tool.go` - 工具执行

### 中优先级（重要功能）
7. `application/workflow/` - 工作流
8. `domain/knowledge/service/retrieve.go` - 知识检索
9. `application/memory/` - 记忆系统
10. `infra/` - 基础设施

### 低优先级（扩展功能）
11. `application/search/` - 搜索
12. `application/app/` - 应用管理
13. `crossdomain/` - 跨领域接口

---

## 🛠️ 实践建议

### 1. 搭建开发环境
```bash
# 安装依赖
go mod download

# 配置环境变量（.env）
# 启动服务
go run main.go
```

### 2. 阅读代码时关注
- **函数签名**：输入输出参数
- **错误处理**：如何返回和传播错误
- **上下文传递**：context.Context 的使用
- **日志记录**：关键节点的日志

### 3. 理解关键概念
- **Agent**: 智能体，包含提示词、工具、知识库等配置
- **Conversation**: 对话会话
- **Message**: 消息（用户消息、助手消息）
- **Plugin**: 插件/工具
- **Workflow**: 工作流
- **Knowledge**: 知识库
- **Memory**: 记忆（数据库、变量）

### 4. 常见问题排查
- 查看 `types/errno/` 了解错误码
- 查看 `pkg/errorx/` 了解错误处理
- 查看 `pkg/logs/` 了解日志系统

---

## 📝 学习检查清单

- [ ] 理解项目整体架构（DDD 分层）
- [ ] 理解 Hertz 框架的基本使用
- [ ] 能够追踪一个 API 的完整调用链
- [ ] 理解对话流程（Conversation → AgentRun）
- [ ] 理解 Agent 如何调用工具（Plugin）
- [ ] 理解知识库的检索流程（RAG）
- [ ] 理解工作流的执行机制
- [ ] 理解记忆系统的实现
- [ ] 理解基础设施层的抽象

---

## 🎓 进阶学习

### 1. 性能优化
- 缓存策略
- 数据库查询优化
- 并发处理

### 2. 扩展开发
- 如何添加新的节点类型（Workflow）
- 如何添加新的工具类型（Plugin）
- 如何扩展知识库处理能力

### 3. 架构设计
- DDD 实践
- 领域建模
- 事件驱动架构

---

## 📚 相关资源

### CloudWeGo Hertz
- 官方文档：https://www.cloudwego.io/zh/docs/hertz/
- GitHub: https://github.com/cloudwego/hertz

### DDD（领域驱动设计）
- 《领域驱动设计》- Eric Evans
- 《实现领域驱动设计》- Vaughn Vernon

### Go 最佳实践
- Go 官方文档
- 《Go 语言高级编程》

---

## 💡 学习提示

1. **不要一开始就深入细节**：先理解整体架构，再深入具体模块
2. **多画图**：用流程图、架构图帮助理解
3. **多实践**：修改代码、添加日志、运行测试
4. **多提问**：遇到不理解的地方，记录下来，逐步解决
5. **循序渐进**：按照推荐顺序学习，不要跳跃

---

祝你学习顺利！🚀


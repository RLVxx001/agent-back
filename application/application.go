/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package application

import (
	"context"
	"fmt"

	"github.com/coze-dev/coze-studio/backend/application/permission"

	"github.com/coze-dev/coze-studio/backend/application/app"
	"github.com/coze-dev/coze-studio/backend/application/base/appinfra"
	"github.com/coze-dev/coze-studio/backend/application/connector"
	"github.com/coze-dev/coze-studio/backend/application/conversation"
	"github.com/coze-dev/coze-studio/backend/application/knowledge"
	"github.com/coze-dev/coze-studio/backend/application/memory"
	"github.com/coze-dev/coze-studio/backend/application/modelmgr"
	"github.com/coze-dev/coze-studio/backend/application/openauth"
	"github.com/coze-dev/coze-studio/backend/application/plugin"
	"github.com/coze-dev/coze-studio/backend/application/prompt"
	"github.com/coze-dev/coze-studio/backend/application/search"
	"github.com/coze-dev/coze-studio/backend/application/shortcutcmd"
	"github.com/coze-dev/coze-studio/backend/application/singleagent"
	"github.com/coze-dev/coze-studio/backend/application/template"
	"github.com/coze-dev/coze-studio/backend/application/upload"
	"github.com/coze-dev/coze-studio/backend/application/user"
	"github.com/coze-dev/coze-studio/backend/application/workflow"
	crossagent "github.com/coze-dev/coze-studio/backend/crossdomain/agent"
	singleagentImpl "github.com/coze-dev/coze-studio/backend/crossdomain/agent/impl"
	crossagentrun "github.com/coze-dev/coze-studio/backend/crossdomain/agentrun"
	agentrunImpl "github.com/coze-dev/coze-studio/backend/crossdomain/agentrun/impl"
	crossapp "github.com/coze-dev/coze-studio/backend/crossdomain/app"
	appImpl "github.com/coze-dev/coze-studio/backend/crossdomain/app/impl"
	crossconnector "github.com/coze-dev/coze-studio/backend/crossdomain/connector"
	connectorImpl "github.com/coze-dev/coze-studio/backend/crossdomain/connector/impl"
	crossconversation "github.com/coze-dev/coze-studio/backend/crossdomain/conversation"
	conversationImpl "github.com/coze-dev/coze-studio/backend/crossdomain/conversation/impl"
	crossdatabase "github.com/coze-dev/coze-studio/backend/crossdomain/database"
	databaseImpl "github.com/coze-dev/coze-studio/backend/crossdomain/database/impl"
	crossdatacopy "github.com/coze-dev/coze-studio/backend/crossdomain/datacopy"
	dataCopyImpl "github.com/coze-dev/coze-studio/backend/crossdomain/datacopy/impl"
	crossknowledge "github.com/coze-dev/coze-studio/backend/crossdomain/knowledge"
	knowledgeImpl "github.com/coze-dev/coze-studio/backend/crossdomain/knowledge/impl"
	crossmessage "github.com/coze-dev/coze-studio/backend/crossdomain/message"
	messageImpl "github.com/coze-dev/coze-studio/backend/crossdomain/message/impl"
	crosspermission "github.com/coze-dev/coze-studio/backend/crossdomain/permission"
	permissionImpl "github.com/coze-dev/coze-studio/backend/crossdomain/permission/impl"
	crossplugin "github.com/coze-dev/coze-studio/backend/crossdomain/plugin"
	pluginImpl "github.com/coze-dev/coze-studio/backend/crossdomain/plugin/impl"
	crosssearch "github.com/coze-dev/coze-studio/backend/crossdomain/search"
	searchImpl "github.com/coze-dev/coze-studio/backend/crossdomain/search/impl"
	crossupload "github.com/coze-dev/coze-studio/backend/crossdomain/upload"
	uploadImpl "github.com/coze-dev/coze-studio/backend/crossdomain/upload/impl"
	crossuser "github.com/coze-dev/coze-studio/backend/crossdomain/user"
	crossuserImpl "github.com/coze-dev/coze-studio/backend/crossdomain/user/impl"
	crossvariables "github.com/coze-dev/coze-studio/backend/crossdomain/variables"
	variablesImpl "github.com/coze-dev/coze-studio/backend/crossdomain/variables/impl"
	crossworkflow "github.com/coze-dev/coze-studio/backend/crossdomain/workflow"
	workflowImpl "github.com/coze-dev/coze-studio/backend/crossdomain/workflow/impl"
	"github.com/coze-dev/coze-studio/backend/infra/checkpoint"
	"github.com/coze-dev/coze-studio/backend/infra/document/progressbar"
	progressBarImpl "github.com/coze-dev/coze-studio/backend/infra/document/progressbar/impl/progressbar"
	"github.com/coze-dev/coze-studio/backend/infra/eventbus"
	implEventbus "github.com/coze-dev/coze-studio/backend/infra/eventbus/impl"
	"github.com/coze-dev/coze-studio/backend/infra/sqlparser"
	sqlparserImpl "github.com/coze-dev/coze-studio/backend/infra/sqlparser/impl/sqlparser"
	"github.com/coze-dev/coze-studio/backend/pkg/ctxcache"
)

// eventbusImpl 事件总线实现
// 用于处理资源事件和项目事件
type eventbusImpl struct {
	resourceEventBus search.ResourceEventBus // 资源事件总线（用于知识库、插件等资源变更）
	projectEventBus  search.ProjectEventBus  // 项目事件总线（用于应用、智能体等项目变更）
}

// basicServices 基础服务层
// 只依赖基础设施（infra），不依赖其他业务服务
// 这些服务是最底层的业务服务，可以被其他服务依赖
type basicServices struct {
	infra         *appinfra.AppDependencies                // 基础设施依赖（数据库、缓存等）
	eventbus      *eventbusImpl                            // 事件总线
	modelMgrSVC   *modelmgr.ModelmgrApplicationService     // 模型管理服务
	connectorSVC  *connector.ConnectorApplicationService   // 连接器服务
	userSVC       *user.UserApplicationService             // 用户服务
	promptSVC     *prompt.PromptApplicationService         // 提示词服务
	templateSVC   *template.ApplicationService             // 模板服务
	openAuthSVC   *openauth.OpenAuthApplicationService     // OpenAPI 认证服务
	uploadSVC     *upload.UploadService                    // 上传服务
	permissionSVC *permission.PermissionApplicationService // 权限服务
}

// primaryServices 主要服务层
// 依赖 basicServices，提供核心业务功能
// 这些服务是业务的核心组件
type primaryServices struct {
	basicServices *basicServices            // 基础服务（包含所有基础服务）
	infra         *appinfra.AppDependencies // 基础设施依赖

	pluginSVC    *plugin.PluginApplicationService           // 插件服务
	memorySVC    *memory.MemoryApplicationServices          // 记忆服务（数据库、变量）
	knowledgeSVC *knowledge.KnowledgeApplicationService     // 知识库服务
	workflowSVC  *workflow.ApplicationService               // 工作流服务
	shortcutSVC  *shortcutcmd.ShortcutCmdApplicationService // 快捷命令服务
	appSVC       *app.APPApplicationService                 // 应用服务
}

// complexServices 复杂服务层
// 依赖 primaryServices，提供高级业务功能
// 这些服务通常需要协调多个主要服务
type complexServices struct {
	primaryServices *primaryServices                             // 主要服务（包含所有主要服务）
	singleAgentSVC  *singleagent.SingleAgentApplicationService   // 智能体服务
	appSVC          *app.APPApplicationService                   // 应用服务
	searchSVC       *search.SearchApplicationService             // 搜索服务
	conversationSVC *conversation.ConversationApplicationService // 对话服务
}

// Init 初始化整个应用
// 按照依赖关系分层初始化：基础设施 → 基础服务 → 主要服务 → 复杂服务
// 这是整个应用的核心初始化函数，在 main.go 中被调用
func Init(ctx context.Context) (err error) {
	// 1. 初始化上下文缓存（用于在请求上下文中存储临时数据）
	ctx = ctxcache.Init(ctx)

	// 2. 初始化基础设施（数据库、缓存、ES、OSS 等）
	infra, err := appinfra.Init(ctx)
	if err != nil {
		return err
	}

	// 3. 注册工厂函数（用于创建进度条和 SQL 解析器）
	progressbar.New = progressBarImpl.NewProgressBar
	sqlparser.New = sqlparserImpl.NewSQLParser

	// 4. 初始化事件总线（用于发布和订阅事件）
	eventbus := initEventBus(infra)

	// 5. 初始化基础服务（只依赖基础设施的服务）
	// 包括：用户、上传、提示词、模板、连接器、模型管理等
	basicServices, err := initBasicServices(ctx, infra, eventbus)
	if err != nil {
		return fmt.Errorf("Init - initBasicServices failed, err: %v", err)
	}

	// 6. 初始化主要服务（依赖基础服务的服务）
	// 包括：插件、记忆、知识库、工作流、快捷命令、应用等
	primaryServices, err := initPrimaryServices(ctx, basicServices)
	if err != nil {
		return fmt.Errorf("Init - initPrimaryServices failed, err: %v", err)
	}

	// 7. 初始化复杂服务（依赖主要服务的服务）
	// 包括：智能体、搜索、对话等
	complexServices, err := initComplexServices(ctx, primaryServices)
	if err != nil {
		return fmt.Errorf("Init - initVitalServices failed, err: %v", err)
	}

	// 8. 初始化跨领域服务（CrossDomain）
	// 这些服务用于领域间的解耦，提供统一的接口
	// 注意：权限服务必须最先初始化，因为其他服务可能依赖它
	crosspermission.SetDefaultSVC(permissionImpl.InitDomainService(basicServices.permissionSVC.DomainSVC))

	// 初始化其他跨领域服务
	crossconnector.SetDefaultSVC(connectorImpl.InitDomainService(basicServices.connectorSVC.DomainSVC))
	crossdatabase.SetDefaultSVC(databaseImpl.InitDomainService(primaryServices.memorySVC.DatabaseDomainSVC))
	crossknowledge.SetDefaultSVC(knowledgeImpl.InitDomainService(primaryServices.knowledgeSVC.DomainSVC))
	crossplugin.SetDefaultSVC(pluginImpl.InitDomainService(primaryServices.pluginSVC.DomainSVC, infra.OSS))
	crossvariables.SetDefaultSVC(variablesImpl.InitDomainService(primaryServices.memorySVC.VariablesDomainSVC))
	crossworkflow.SetDefaultSVC(workflowImpl.InitDomainService(primaryServices.workflowSVC.DomainSVC))
	crossconversation.SetDefaultSVC(conversationImpl.InitDomainService(complexServices.conversationSVC.ConversationDomainSVC))
	crossmessage.SetDefaultSVC(messageImpl.InitDomainService(complexServices.conversationSVC.MessageDomainSVC))
	crossagentrun.SetDefaultSVC(agentrunImpl.InitDomainService(complexServices.conversationSVC.AgentRunDomainSVC))
	crossagent.SetDefaultSVC(singleagentImpl.InitDomainService(complexServices.singleAgentSVC.DomainSVC))
	crossuser.SetDefaultSVC(crossuserImpl.InitDomainService(basicServices.userSVC.DomainSVC))
	crossdatacopy.SetDefaultSVC(dataCopyImpl.InitDomainService(basicServices.infra))
	crosssearch.SetDefaultSVC(searchImpl.InitDomainService(complexServices.searchSVC.DomainSVC))
	crossupload.SetDefaultSVC(uploadImpl.InitDomainService(basicServices.uploadSVC.UploadSVC))

	crossapp.SetDefaultSVC(appImpl.InitDomainService(complexServices.appSVC.DomainSVC))

	return nil
}

// initEventBus 初始化事件总线
// 事件总线用于解耦服务间的通信，通过发布/订阅模式实现
func initEventBus(infra *appinfra.AppDependencies) *eventbusImpl {
	e := &eventbusImpl{}
	// 设置默认的事件消费者服务（用于消费事件）
	eventbus.SetDefaultSVC(implEventbus.NewConsumerService())
	// 初始化资源事件总线（用于知识库、插件等资源变更事件）
	e.resourceEventBus = search.NewResourceEventBus(infra.ResourceEventProducer)
	// 初始化项目事件总线（用于应用、智能体等项目变更事件）
	e.projectEventBus = search.NewProjectEventBus(infra.AppEventProducer)

	return e
}

// initBasicServices 初始化基础服务
// 这些服务只依赖基础设施（infra），不依赖其他业务服务
// 它们是整个服务架构的基础，其他服务可以依赖它们
func initBasicServices(ctx context.Context, infra *appinfra.AppDependencies, e *eventbusImpl) (*basicServices, error) {
	// 初始化上传服务（处理文件上传）
	uploadSVC := upload.InitService(&upload.UploadComponents{Cache: infra.CacheCli, Oss: infra.OSS, DB: infra.DB, Idgen: infra.IDGenSVC})

	// 初始化 OpenAPI 认证服务（处理 API Key 认证）
	openAuthSVC := openauth.InitService(infra.DB, infra.IDGenSVC)

	// 初始化提示词服务（管理提示词资源）
	promptSVC := prompt.InitService(infra.DB, infra.IDGenSVC, e.resourceEventBus)

	// 初始化模型管理服务（管理 LLM 模型配置）
	modelMgrSVC := modelmgr.InitService(infra.OSS)

	// 初始化连接器服务（管理数据连接器）
	connectorSVC := connector.InitService(infra.OSS)

	// 初始化用户服务（用户管理）
	userSVC := user.InitService(ctx, infra.DB, infra.OSS, infra.IDGenSVC)

	// 初始化模板服务（管理模板）
	templateSVC := template.InitService(ctx, &template.ServiceComponents{
		DB:      infra.DB,
		IDGen:   infra.IDGenSVC,
		Storage: infra.OSS,
	})

	// 初始化权限服务（权限管理）
	permissionSVC := permission.InitService(&permission.ServiceComponents{})

	return &basicServices{
		infra:         infra,
		eventbus:      e,
		modelMgrSVC:   modelMgrSVC,
		connectorSVC:  connectorSVC,
		userSVC:       userSVC,
		promptSVC:     promptSVC,
		templateSVC:   templateSVC,
		openAuthSVC:   openAuthSVC,
		uploadSVC:     uploadSVC,
		permissionSVC: permissionSVC,
	}, nil
}

// initPrimaryServices 初始化主要服务
// 这些服务依赖基础服务（basicServices），提供核心业务功能
// 注意：有些服务之间可能有依赖关系，需要按顺序初始化
func initPrimaryServices(ctx context.Context, basicServices *basicServices) (*primaryServices, error) {
	// 初始化插件服务（管理插件/工具）
	// 插件服务依赖基础服务中的用户服务等
	pluginSVC, err := plugin.InitService(ctx, basicServices.toPluginServiceComponents())
	if err != nil {
		return nil, err
	}

	// 初始化记忆服务（管理数据库和变量）
	// 记忆服务包括数据库服务和变量服务
	memorySVC := memory.InitService(basicServices.toMemoryServiceComponents())

	// 初始化知识库服务（管理知识库、文档等）
	// 知识库服务依赖记忆服务（因为需要数据库功能）
	knowledgeSVC, err := knowledge.InitService(ctx,
		basicServices.toKnowledgeServiceComponents(memorySVC),
		basicServices.eventbus.resourceEventBus)
	if err != nil {
		return nil, err
	}

	// 初始化工作流服务（管理工作流）
	// 工作流服务依赖插件、记忆、知识库服务
	workflowDomainSVC, err := workflow.InitService(ctx,
		basicServices.toWorkflowServiceComponents(pluginSVC, memorySVC, knowledgeSVC))
	if err != nil {
		return nil, err
	}

	// 初始化快捷命令服务（管理快捷命令）
	shortcutSVC := shortcutcmd.InitService(basicServices.infra.DB, basicServices.infra.IDGenSVC)

	// 注意：appSVC 在 complexServices 中初始化，因为它的依赖更复杂

	return &primaryServices{
		basicServices: basicServices,
		pluginSVC:     pluginSVC,
		memorySVC:     memorySVC,
		knowledgeSVC:  knowledgeSVC,
		workflowSVC:   workflowDomainSVC,
		shortcutSVC:   shortcutSVC,
		infra:         basicServices.infra,
	}, nil
}

// initComplexServices 初始化复杂服务
// 这些服务依赖主要服务（primaryServices），提供高级业务功能
// 这些服务通常需要协调多个主要服务来完成复杂业务逻辑
func initComplexServices(ctx context.Context, p *primaryServices) (*complexServices, error) {
	// 初始化智能体服务（管理智能体/Bot）
	// 智能体服务依赖几乎所有主要服务：插件、记忆、知识库、工作流等
	singleAgentSVC, err := singleagent.InitService(p.toSingleAgentServiceComponents())
	if err != nil {
		return nil, err
	}

	// 初始化应用服务（管理应用/项目）
	// 应用服务依赖用户、连接器、变量等服务
	appSVC, err := app.InitService(p.toAPPServiceComponents())
	if err != nil {
		return nil, err
	}

	// 初始化搜索服务（提供搜索功能）
	// 搜索服务依赖智能体和应用服务，以及知识库、插件等工作流服务
	searchSVC, err := search.InitService(ctx, p.toSearchServiceComponents(singleAgentSVC, appSVC))
	if err != nil {
		return nil, err
	}

	// 初始化对话服务（管理对话、消息、Agent运行）
	// 对话服务是核心业务服务，依赖智能体服务
	conversationSVC := conversation.InitService(p.toConversationComponents(singleAgentSVC))

	return &complexServices{
		primaryServices: p,
		singleAgentSVC:  singleAgentSVC,
		appSVC:          appSVC,
		searchSVC:       searchSVC,
		conversationSVC: conversationSVC,
	}, nil
}

func (b *basicServices) toPluginServiceComponents() *plugin.ServiceComponents {
	return &plugin.ServiceComponents{
		IDGen:    b.infra.IDGenSVC,
		DB:       b.infra.DB,
		EventBus: b.eventbus.resourceEventBus,
		OSS:      b.infra.OSS,
		UserSVC:  b.userSVC.DomainSVC,
	}
}

func (b *basicServices) toKnowledgeServiceComponents(memoryService *memory.MemoryApplicationServices) *knowledge.ServiceComponents {
	return &knowledge.ServiceComponents{
		DB:                  b.infra.DB,
		IDGen:               b.infra.IDGenSVC,
		RDB:                 memoryService.RDBDomainSVC,
		Producer:            b.infra.KnowledgeEventProducer,
		SearchStoreManagers: b.infra.SearchStoreManagers,
		ParseManager:        b.infra.ParserManager,
		Storage:             b.infra.OSS,
		Rewriter:            b.infra.Rewriter,
		Reranker:            b.infra.Reranker,
		NL2Sql:              b.infra.NL2SQL,
		CacheCli:            b.infra.CacheCli,
	}
}

func (b *basicServices) toMemoryServiceComponents() *memory.ServiceComponents {
	return &memory.ServiceComponents{
		IDGen:                  b.infra.IDGenSVC,
		DB:                     b.infra.DB,
		EventBus:               b.eventbus.resourceEventBus,
		TosClient:              b.infra.OSS,
		ResourceDomainNotifier: b.eventbus.resourceEventBus,
		CacheCli:               b.infra.CacheCli,
	}
}

func (b *basicServices) toWorkflowServiceComponents(pluginSVC *plugin.PluginApplicationService, memorySVC *memory.MemoryApplicationServices, knowledgeSVC *knowledge.KnowledgeApplicationService) *workflow.ServiceComponents {
	return &workflow.ServiceComponents{
		IDGen:                    b.infra.IDGenSVC,
		DB:                       b.infra.DB,
		Cache:                    b.infra.CacheCli,
		Tos:                      b.infra.OSS,
		ImageX:                   b.infra.ImageXClient,
		DatabaseDomainSVC:        memorySVC.DatabaseDomainSVC,
		VariablesDomainSVC:       memorySVC.VariablesDomainSVC,
		PluginDomainSVC:          pluginSVC.DomainSVC,
		KnowledgeDomainSVC:       knowledgeSVC.DomainSVC,
		DomainNotifier:           b.eventbus.resourceEventBus,
		CPStore:                  checkpoint.NewRedisStore(b.infra.CacheCli),
		CodeRunner:               b.infra.CodeRunner,
		WorkflowBuildInChatModel: b.infra.WorkflowBuildInChatModel,
	}
}

func (p *primaryServices) toSingleAgentServiceComponents() *singleagent.ServiceComponents {
	return &singleagent.ServiceComponents{
		IDGen:                p.basicServices.infra.IDGenSVC,
		DB:                   p.basicServices.infra.DB,
		Cache:                p.basicServices.infra.CacheCli,
		TosClient:            p.basicServices.infra.OSS,
		ImageX:               p.basicServices.infra.ImageXClient,
		UserDomainSVC:        p.basicServices.userSVC.DomainSVC,
		EventBus:             p.basicServices.eventbus.projectEventBus,
		DatabaseDomainSVC:    p.memorySVC.DatabaseDomainSVC,
		ConnectorDomainSVC:   p.basicServices.connectorSVC.DomainSVC,
		KnowledgeDomainSVC:   p.knowledgeSVC.DomainSVC,
		PluginDomainSVC:      p.pluginSVC.DomainSVC,
		WorkflowDomainSVC:    p.workflowSVC.DomainSVC,
		VariablesDomainSVC:   p.memorySVC.VariablesDomainSVC,
		ShortcutCMDDomainSVC: p.shortcutSVC.ShortCutDomainSVC,
		CPStore:              checkpoint.NewRedisStore(p.infra.CacheCli),
	}
}

func (p *primaryServices) toSearchServiceComponents(singleAgentSVC *singleagent.SingleAgentApplicationService, appSVC *app.APPApplicationService) *search.ServiceComponents {
	infra := p.basicServices.infra

	return &search.ServiceComponents{
		DB:                   infra.DB,
		Cache:                infra.CacheCli,
		TOS:                  infra.OSS,
		ESClient:             infra.ESClient,
		ProjectEventBus:      p.basicServices.eventbus.projectEventBus,
		SingleAgentDomainSVC: singleAgentSVC.DomainSVC,
		APPDomainSVC:         appSVC.DomainSVC,
		KnowledgeDomainSVC:   p.knowledgeSVC.DomainSVC,
		PluginDomainSVC:      p.pluginSVC.DomainSVC,
		WorkflowDomainSVC:    p.workflowSVC.DomainSVC,
		UserDomainSVC:        p.basicServices.userSVC.DomainSVC,
		ConnectorDomainSVC:   p.basicServices.connectorSVC.DomainSVC,
		PromptDomainSVC:      p.basicServices.promptSVC.DomainSVC,
		DatabaseDomainSVC:    p.memorySVC.DatabaseDomainSVC,
	}
}

func (p *primaryServices) toAPPServiceComponents() *app.ServiceComponents {
	infra := p.basicServices.infra
	basic := p.basicServices
	return &app.ServiceComponents{
		IDGen:           infra.IDGenSVC,
		DB:              infra.DB,
		OSS:             infra.OSS,
		CacheCli:        infra.CacheCli,
		ProjectEventBus: basic.eventbus.projectEventBus,
		UserSVC:         basic.userSVC.DomainSVC,
		ConnectorSVC:    basic.connectorSVC.DomainSVC,
		VariablesSVC:    p.memorySVC.VariablesDomainSVC,
	}
}

func (p *primaryServices) toConversationComponents(singleAgentSVC *singleagent.SingleAgentApplicationService) *conversation.ServiceComponents {
	infra := p.basicServices.infra

	return &conversation.ServiceComponents{
		DB:                   infra.DB,
		IDGen:                infra.IDGenSVC,
		TosClient:            infra.OSS,
		ImageX:               infra.ImageXClient,
		SingleAgentDomainSVC: singleAgentSVC.DomainSVC,
	}
}

# BettaGate 远期目标与差距分析报告

> 评估日期：2026-08-12  
> 评估范围：代码（`internal/`、`cmd/`、`pkg/`、`web/`、`tests/`）、文档（`docs/`、`AGENTS.md`、`README*`）、数据库迁移（`migrations/`）  
> 对标对象：TokenHub（astaxie/TokenHub）、one-api（songquanpeng）、Portkey

## 0. 执行状态（2026-08-12 晚更新）

> 本节记录差距清单的落地进度。已标注 ✅ 的项已在本仓库中修复并有测试覆盖；
> ⚠️ 表示部分修复或仍需后续工作；❌ 表示尚未开始。

| 差距项 | 状态 | 说明 |
|--------|------|------|
| 成本估算未落库（`EstimatedCost` 恒 NULL） | ✅ | 管线接入价格查找（模型价格缓存 + `PriceLookupFunc`），成功请求/流式/嵌入均写入 `estimated_cost`；见 `internal/gateway/pipeline/pipeline.go` |
| 预算配额形同虚设（无配置入口、getter 恒 nil） | ✅ | 新增 `budgets` 表（`migrations/000005_budgets.up.sql`）、`BudgetRepository`、`/api/v1/budgets` CRUD、带 30s 缓存与失效钩子的配额 getter；见 `internal/repository/postgres/budget.go`、`internal/app/app.go` |
| Dashboard 用量恒零（`*` 作为 UUID 查询报错） | ✅ | `UsageRepository.GetSummary` 对 `*`/空 org 走跨组织聚合 |
| 流式路径绕过 Guardrail | ✅ | 非流式与流式共用 `sanitizeMessages`（guardrail + PII + 字段保真） |
| 多轮 tool-use 被管线剥离（ToolCalls/ToolCallID/Parts 丢失） | ✅ | 消息字段全量保真；PII 支持共享 session 的 `AnonymizeInto`；OpenAI 适配器按 parts 序列化 content 数组（vision 不再丢失） |
| Anthropic 流式不转发 tool_use | ✅ | 解析 `content_block_start/delta/stop`，累积 `input_json_delta`，归一化 tool_calls + `stop_reason`→`finish_reason`；并补 Anthropic/Gemini 多轮工具调用转换（tool_use/tool_result、functionCall/functionResponse） |
| e2e 测试绕过网关 | ✅ | 重写为 客户端 → 鉴权/限流/配额中间件 → 7 步管线 → mock 上游 的真实链路；含成本断言与 401 用例 |
| guardrail 规则重启即失 | ✅ | 启动时从 DB 加载 active 规则进内存引擎 |
| 路由规则删除后内存态残留 | ✅ | `Resolver.UnregisterRule` + Delete handler 先查后删 |
| 空壳 integration 测试 | ✅ | 替换为 app 装配冒烟测试（无 DB / 坏 DB URL 均可启动） |
| Org / Application 控制面缺失 | ✅ | 真实 pgxpool 仓储 + `/api/v1/organizations`、`/api/v1/applications` CRUD（含 API Key 的 application 归因链路）；见 `internal/repository/postgres/organization.go`、`application.go` |
| RBAC 强制 | ✅ | `RequireAdminMutation`：viewer 只读、admin 可写，未认证不可变更；见 `internal/gateway/middleware/admin_auth.go` |
| 失败请求无审计记录 | ✅ | 管线在 guardrail/路由/上游失败时均产出 `status=error` 的 UsageEvent（error_code、latency），`/api/v1/usage/requests` 可见失败 |
| 路由规则无 Update API | ✅ | `PUT /api/v1/routing/rules/{id}` + 内存热重载 |
| Redis 配置不一致（忽略 `BG_REDIS_URL`/cfg） | ✅ | 优先 `BG_REDIS_ADDR`，回退 `BG_REDIS_URL`/显式 cfg 值 |
| Provider 契约测试缺失 | ✅ | 新增 DeepSeek/Azure/Bedrock/Qianfan 的非流式/流式/错误/usage 契约测试；OpenAI/Anthropic/Gemini 亦有 tool/vision 用例 |
| 预算无管理界面 / OpenAPI 缺端点 | ✅ | 新增 `/budgets` Web 页面；OpenAPI 补齐 organizations/applications/budgets/guardrails/webhooks/usage/auth |
| OTel 链路不导出 | ✅ | 接入 OTLP HTTP exporter（`BG_OTEL_EXPORTER_OTLP_ENDPOINT` / `OTEL_EXPORTER_OTLP_ENDPOINT`），gateway 请求与 provider 执行均产出真实 span；上游经 tracing RoundTripper 自动注入 traceparent；见 `internal/observability/tracer.go`、`internal/provider/http_client.go` |
| Redis 熔断状态共享 | ✅ | `CircuitStateStore` 接口 + Redis 实现（open 状态带 TTL 持久化、成功即清除），多副本共享熔断；无 Redis 时回退内存态；见 `internal/routing/circuit.go`、`redis_store.go` |
| RBAC org 成员级隔离 | ✅ | 成员表 + 成员上下文（含 org 角色）；**普通 member 只读、org-admin 可写**（`OrgCanWrite`），provider/apikey/application/budget/routing 变更均校验；列表按成员范围过滤，无上下文 fail-closed；成员管理 API 见下 |
| 语义缓存 | ✅ | `internal/cache`：Embedder + Store（MemoryStore/RedisStore）+ 余弦相似度；管线只缓存确定性（temperature=0/未设）、非流式、无工具、无多模态、无 PII 的请求；`BG_CACHE_*` 环境变量启用（阈值/TTL/嵌入模型）；命中产出 `cache_hit` usage 事件与 Prometheus 指标 |
| 条件路由 / Canary | ✅ | Target 支持 `conditions`（`X-BettaGate-*` 请求头 → 属性，精确/逗号 OR/大小写不敏感匹配）；策略扩展 `weighted`/`round_robin`/`canary`（迁移 000007）；resolver 按属性过滤目标，canary 权重走 Smooth WRR；Web 控制台可配置 |
| Bedrock 真流式 + SigV4 | ✅ | 实现 AWS Signature V4（经官方 get-vanilla 测试向量验证）+ ConverseStream SSE 解析（text/toolUse/stopReason/usage/错误事件），非流式 Converse 亦改用签名请求；凭证格式 `accessKey:secretKey[:sessionToken]` |
| 成员管理 API | ✅ | `/api/v1/organizations/{id}/members` 列表/添加（按 email）/改角色/移除；平台管理员或 org 级 admin（`user_organizations.role=admin`）可管理，普通成员 403 |
| SSO 兑现 | ✅ | 真实 Google OAuth2 / 通用 OIDC（discovery + userinfo + **id_token RS256/ES256 验签**），`BG_SSO_GOOGLE_CLIENT_ID/SECRET`、`BG_SSO_OIDC_DISCOVERY_URL/CLIENT_ID/SECRET`；mock 保留用于开发 |
| Key/App 级配额 | ✅ | `api_keys`/`applications` 新增 `monthly_budget_usd`（迁移 000008）；配额中间件按 **Key → App → Org** 三级检查（任一超限 429，软阈值带 `X-Budget-Warning`）；`PUT /api-keys/{id}` 可改预算，Web 表单已支持 |
| 管理面审计 | ✅ | `admin_events` 表（迁移 000009）+ 审计中间件记录控制面变更（谁/何时/改了什么）+ `GET /api/v1/audit/events`（仅平台管理员） |
| Provider 扩充与类型保真 | ✅ | 新增 Mistral/Cohere/Ollama/Yi/Baichuan/Hunyuan（OpenAI 兼容注册，迁移 000010 放宽 CHECK）；`NewTypedClient` 让兼容族实例正确上报注册类型（此前全部报 openai）；Web 预设同步 |
| Org/App 页面与按 App 用量 | ✅ | 新增 Organizations/Applications Web 页面；`GET /api/v1/usage/apps` 返回按应用聚合的请求/token/成本；Usage 页新增 Cost by Application 视图 |
| CI/CD | ✅ | `.github/workflows/ci.yml`（vet+test+gofmt）、`docker.yml`（ghcr 镜像）、`e2e.yml`（compose 起栈 + 健康检查 + 测试） |
| 多实例路由热更新 | ✅ | `routing_rules` 表 INSERT/UPDATE/DELETE 触发 PG NOTIFY（迁移 000011）+ `startRoutingWatcher` LISTEN 订阅并热重载/失效内存路由；handler 与 watcher 共用 `BuildRouteTargets` |
| 媒体端点 | ✅ | `/v1/images/generations`、`/v1/audio/speech`、`/v1/audio/transcriptions`：可选 `ImageProvider`/`AudioProvider` 接口 + OpenAI 适配器（multipart 转写）+ 管线同模型故障转移与 usage 事件 |
| 原生协议端点 | ✅ | `/v1/messages`、`/v1/messages/count_tokens`（Anthropic）、`/v1/responses`（OpenAI）原生透传：可选 `RawMessagesProvider`/`RawResponsesProvider`，模型别名注入上游 id，SSE 流透传，走同模型故障转移与 usage 事件 |
| OTel 埋点深化 | ✅ | guardrail/route 子 span、流式 provider span；provider/usage 属性（model/strategy/targets/tokens）；`circuit_breaker_open`/`failover_triggered` span 事件；`SetSpanAttribute`/`AddSpanEvent` 辅助（内存 exporter 测试） |
| 条件路由操作符 | ✅ | `condition_rules` 结构化规则（`eq`/`ne`/`in`/`exists`，值支持字符串/列表/CSV，大小写不敏感），与 `conditions` map 并存求交；`BuildRouteTargets`/API/Web 类型透传 |
| Prompt 管理与版本化 | ✅ | `prompts` + `prompt_versions` 表（迁移 000012，不可变版本快照）；CRUD/版本 API（含 org 读写权限）；管线经 `X-BettaGate-Prompt-ID` + `X-BettaGate-Prompt-Variables` 头渲染 `{{var}}` 并前置 system 消息（缺失变量显式报错）；Web Prompts 页面 |
| 语义缓存增强（精确匹配） | ✅ | `cache.ExactCache`（确定性 key：org+model+匿名消息指纹，TTL/淘汰）；管线**先精确后语义**，精确命中零嵌入成本；命中事件标注 `cache_type=exact/semantic`；无嵌入配置时仅启用精确缓存 |
| 分析型 Dashboard | ✅ | `GET /api/v1/usage/timeseries`（按天 requests/tokens/cost/errors，支持跨 org 聚合）；Overview 页新增 14 天用量柱状图（错误率>5% 变红）与请求/成本/错误率汇总 |
| VertexAI 原生适配 | ✅ | Google Service Account OAuth2（RS256 JWT → token 缓存）+ AI Platform `generateContent`/`streamGenerateContent`/`embedContent`，含 tools/vision 转换；迁移 000013；凭证=服务账号 JSON（已加密存储） |
| 数据保留 / GDPR | ✅ | `BG_RETENTION_DAYS` 定时清理 `usage_events`/`admin_events`（每日任务）；`docs/compliance.md` 提供 SOC2 TSC 控制映射与 GDPR 说明（默认不存 prompt 全文、PII 脱敏、保留策略） |
| 分布式健康状态共享 | ✅ | `HealthStateStore`（Redis：down 标记带 TTL、恢复即清除）；HealthProber 探活结果写入共享存储，pipeline `lookupProvider` 对共享不健康 Provider 直接跳过（多副本一致路由）；含 fake store 探活测试 |
| 审计导出 | ✅ | `GET /api/v1/audit/export` CSV（平台管理员；created_at/actor/action/resource/detail），审计归档与合规取数就绪 |
| 项目级团队层（v1） | ✅ | `projects` 表（迁移 000014）+ CRUD API（org 读写权限）；API Key 可绑定 `project_id`（创建/更新）；`GET /api/v1/usage/projects` 按项目聚合请求/token/成本（经 key→project JOIN）；Web Projects 页面 |
| i18n（v1） | ✅ | 轻量无依赖 i18n 基础设施（en/zh 字典 + `I18nProvider` + `useI18n` + 语言切换器，localStorage 持久化、默认跟随浏览器语言）；已接入布局/导航、login、overview、budgets、providers、usage、prompts；其余页面可继续扩展字典 |

---

## 一、项目定位与远期目标

### 1.1 北极星（来自 AGENTS.md / domain-model.md）

> **首先成为一个极佳的 Gateway；让真实的企业使用数据告诉我们控制面（Control Plane）该如何演进。**
> 长期方向：*企业 AI 的控制层（the control layer for enterprise AI）*。

### 1.2 v0.1 明确要解决的 5 件事

1. 集中式 Provider 与 Key 管理（消除 per-app key 散乱）
2. 统一的 OpenAI 兼容 API
3. 显式路由 + 同模型故障转移（Same-Model Failover）
4. 请求可观测性（延迟、错误、provider/model）
5. 标准化 Usage 事件（token、成本估算、归因）

### 1.3 v0.1 明确「不做」（克制原则）

复杂预算、SSO/SCIM、完整 RBAC、自动能力降级、MCP 网关、RAG、Agent 构建器、Prompt 市场、SaaS 计费。

### 1.4 四条不可妥协原则

| 原则 | 含义 |
|------|------|
| **Model Capability Is Sacred** | 禁止隐式把高端模型降级到弱模型；只允许同模型跨 Provider 故障转移 |
| **Explicit Configuration** | 路由/故障转移/限额都由运维显式配置，不做「聪明」自动化 |
| **Transparent Infrastructure** | OpenAI SDK 改 base_url + key 即可用，保留 SSE 语义 |
| **Usage Before Governance** | 每个请求都能产出 UsageEvent；上游缺失时标 `usage_available=false`，绝不伪造 token |

**结论：BettaGate 的远期目标是「企业 AI 控制层」，但 v0.1 战略是先把数据面（Gateway）做扎实，控制面留待真实数据驱动演进。这是一个克制且正确的分层策略。**

---

## 二、当前实现现状（已逐文件核实）

### 2.1 架构落地情况

真实装配根在 `internal/app/app.go`（`App.New` + `App.Run`），由 `cmd/bettagate/main.go` 调用。**注意：`internal/server/router.go` 与 `internal/server/handler/handler.go`（`AdminHandler`/`GatewayHandler`）是死代码，从未被引用**——所有路由都在 `app.go` 内用 chi 内联装配。这是一个需要清理的误导项。

| 组件 | 状态 | 证据 |
|------|------|------|
| 数据面 :8080 | ✅ 已装配 | `app.go:224-249`，挂载 `/v1/chat/completions`、`/v1/embeddings`、`/v1/models`、`/healthz` |
| 控制面 :8081 | ✅ 已装配 | `app.go:252-333`，挂载 `/api/v1/*` 全套管理 API |
| PostgreSQL 持久化 | ✅ pgxpool + 自动迁移 | `app.go:66-80`、`runAutoMigrations` |
| Redis 分布式限流 | ⚠️ 可选 | `app.go:202-206`，需 `BG_REDIS_ADDR` 环境变量 |
| 7 步数据 Pipeline | ✅ 完整 | `internal/gateway/pipeline/pipeline.go` |

### 2.2 数据面能力（已实现）

`DataPipeline` 完整实现了 7 步管线，且**严格遵守 Capability Sacred**——故障转移只在 `getOrderedTargets` 返回的同模型目标间进行（`pipeline.go:183-274`）：

1. ✅ 认证上下文注入（SHA-256 key hash 校验）
2. ✅ Guardrail（注入/越狱启发式检测，block/log/sanitize）+ PII 脱敏
3. ✅ 路由解析（Priority + Nginx Smooth WRR，`routing/strategy.go`）
4. ✅ Provider 查找 + AES-256-GCM 凭证解密（`providerRepo.GetDecryptedAPIKey`）
5. ✅ 上游执行 + Full Jitter 退避重试 + 同模型故障转移（`routing/retry.go`、`failover.go`）
6. ✅ PII 还原（流式 chunk 级 + 非流式，`pipeline.go:217-224`、`386-394`）
7. ✅ 异步 UsageEvent（非阻塞 channel，`emitUsageEvent` + 消费 worker `app.go:179-190`）

**容灾机制扎实**：三态熔断器（`routing/circuit.go`，3 次连续可重试错误或单次 401 即跳闸，60s 冷却，Half-Open 探活）；永久错误（400/403/404/413）立即返回不重试不转移。

### 2.3 控制面能力（已实现且可达）

| 管理域 | CRUD | 路由位置 |
|--------|------|----------|
| Providers | Create/List/Update/Delete | `app.go:300-303` |
| API Keys | Create/List/Revoke | `app.go:305-308` |
| Routing Rules | Create/List/Get/Delete | `app.go:310-313` |
| Models | Create/List/Delete | `app.go:315-317` |
| Guardrails | Create/List/Delete | `app.go:321-323` |
| Webhooks | Create/List/Delete/Test | `app.go:325-328` |
| Usage | summary / requests | `app.go:330-331` |
| SSO/Auth | providers/login/callback/me/logout | `app.go:285-289` |

Postgres 仓储实现完整（`apikey` 7 方法、`provider` 8 方法含加解密、`routing` 8、`usage` 5、`model` 4、`user` 4、`guardrail` 3、`webhook` 3）。

### 2.4 Provider 适配器（关键短板区）

| 适配器 | Chat | Stream | Embeddings | 缺口 |
|--------|------|--------|------------|------|
| OpenAI | ✅ | ✅ | ✅ | 流式丢弃 `reasoning_content`；无类型化 `tool_calls` |
| DeepSeek | ✅ | ✅ | ✅ | **唯一正确解析 thinking token 的适配器**（`deepseek/client.go:138,232`） |
| Anthropic | ✅ | ✅ | ❌ 返回 unsupported | 无 tool use、无 vision content blocks、无 structured output；`MaxTokens` 硬编码 4096 |
| Gemini | ✅ | ✅ | ✅ | 仅 `Text` part，无 `inline_data`(vision)、无 `function_call`；system message 被 hack 成 user message |
| Compatible | ✅ | ✅ | ✅ | 薄封装继承 OpenAI 全部缺口 |

**核心问题：`ChatRequest`/`ChatMessage` 数据模型是文本中心化的。** `provider.go` 虽定义了 `ReasoningContent` 字段和 `Parts`（vision）模型，但 Anthropic/Gemini 适配器完全忽略它们；`tool_calls`/`function_call`/`response_format`（json_schema）根本未建模，只能靠 OpenAI 的 `RawPayload` 透传。

### 2.5 可观测性

| 能力 | 状态 | 说明 |
|------|------|------|
| Prometheus 指标 | ✅ 真实 | 手写 text-format 0.0.4（`observability/metrics.go`），暴露 `/metrics`；counter/gauge/histogram 齐全 |
| OpenTelemetry 链路 | ❌ 空实现 | `InitTracer` 返回空函数，**无 OTLP exporter**；仅做 W3C traceparent 上下文传播，span 从不导出 |
| 结构化请求日志 | ✅ 真实 | zap + request_id/trace_id/org_id 字段 + 脱敏（`logger/redact.go`） |

### 2.6 测试覆盖

23 个 `_test.go`。**亮点**：`tests/integration/gateway_test.go`（6 个场景：成功/503 故障转移/400 不转移/熔断跳过/流式转移/embeddings）和 `pipeline_test.go`（端到端 PII+metrics+usage）扎实。**短板**：`tests/e2e/e2e_test.go` 名不副实——直接打 mock 上游、绕过网关；`tests/integration/integration_test.go` 是空文件；**无 Anthropic/Gemini/Compatible 契约测试**；无 OpenAI tool_calls 路径测试。

### 2.7 Web 控制台

Next.js 14 + React 18，**可用非脚手架**。`web/lib/api.ts` 是真实类型化 API client，覆盖 providers/api-keys/routing/models/guardrails/webhooks/usage；各页面（providers、api-keys、usage、routing、models、webhooks、guardrails、login、dashboard）均有真实实现（如 providers 页 13 个预设、删除确认、dashboard 10s 自动刷新）。`web/features/*/index.ts`（7 个）是空壳死代码。

---

## 三、对标产品能力矩阵

| 能力维度 | BettaGate v0.1 | one-api | TokenHub | Portkey |
|----------|----------------|---------|----------|---------|
| **OpenAI 兼容 API** | ✅ chat/embeddings/models | ✅ +绘图 | ✅ +/v1/responses | ✅ 1600+ LLM |
| **Provider 数量** | 5（OpenAI/Anthropic/Gemini/DeepSeek/Compatible） | 30+ | 7+ 主流 | 1600+ |
| **同模型故障转移** | ✅ 严格 | ⚠️ 同类渠道轮询 | ✅ | ✅ fallbacks |
| **跨模型 fallback** | ❌ 明确禁止 | ⚠️ 模型映射 | ✅ 显式配置 | ✅ conditional routing |
| **负载均衡** | ✅ Smooth WRR+Priority | ✅ 权重轮询 | ✅ 优先级/权重 | ✅ 权重+canary |
| **熔断器** | ✅ 三态 | ❌ | ⚠️ 健康检查 | ✅ |
| **重试** | ✅ Full Jitter | ✅ 自动重试 | ✅ | ✅ smart retry |
| **Tool/Function Calling** | ❌ 未建模 | ⚠️ 透传 | ✅ | ✅ |
| **Vision/多模态** | ❌ 模型有字段、适配器忽略 | ⚠️ | ✅ | ✅ |
| **Reasoning token** | ⚠️ 仅 DeepSeek | ❌ | ✅ | ✅ |
| **Semantic Cache** | ❌ | ❌ | ❌ | ✅ |
| **Prompt 管理/A/B** | ❌ | ❌ | ❌ | ✅ 版本化 |
| **PII 脱敏** | ✅ 流式+非流式 | ❌ | ❌ | ✅ |
| **Guardrails** | ✅ 启发式注入检测 | ❌ | ❌ | ✅ PII/内容/自定义规则 |
| **Token 计费/配额** | ⚠️ 仅月度预算软硬限 | ✅ 额度+倍率+兑换码 | ✅ 项目额度+并发 | ✅ 预算+虚拟 key |
| **成本归因** | ⚠️ org/app 维度 | ✅ 用户/分组 | ✅ 团队/项目/模型 | ✅ 团队/部门/用户 |
| **RBAC** | ❌ | ⚠️ 用户分组 | ✅ 三角色分治 | ✅ org/team/role |
| **SSO** | ✅ GitHub/Google/OIDC | ✅ 邮箱/GitHub/飞书/微信 | ✅ OIDC | ✅ SAML/Okta/Azure AD |
| **审计日志** | ⚠️ usage 事件 | ✅ 请求日志 | ✅ 完整审计 | ✅ activity log |
| **可观测性** | ⚠️ Prom 真实/OTel 空 | ⚠️ 简单日志 | ⚠️ | ✅ 50+ 指标+全链路 trace |
| **多租户** | ✅ Organization 隔离 | ✅ 多用户 | ✅ | ✅ workspace/team |
| **分布式部署** | ⚠️ Redis 可选 | ✅ 多机 | ✅ Docker | ✅ 混合部署 |
| **合规认证** | ❌ | ❌ | ❌ | ✅ SOC2/GDPR/HIPAA |

---

## 四、距离完备企业级 AI Gateway 的工作清单（按优先级）

### P0 — 修稳定性与正确性硬伤（阻塞生产可用）

1. **补全 Provider 适配器的核心能力建模**（最高优先）
   - 在 `ChatRequest`/`ChatResponse`/`StreamEvent` 中类型化 `tool_calls`/`function_call`/`response_format`/`reasoning_content`/vision `Parts`。
   - OpenAI 适配器流式解析 `reasoning_content`（当前被丢弃，o1/R1 类模型 CoT 丢失）。
   - Anthropic 适配器支持 tool_use content blocks + vision；Gemini 支持 `inline_data`+`function_call`；修正 Gemini system message 处理。
   - 否则任何用 Agent/Tool/多模态的上游请求都会被网关「降能」——这恰恰违背 Capability Sacred 的精神（只是发生在协议层而非路由层）。

2. **`/v1/models` 数据面返回真实列表**（`app.go:246-249` 当前硬编码空数组），应从 `ModelRepository` 按 org 读取。OpenAI 客户端依赖此端点发现模型。

3. **修复 e2e 测试**（`tests/e2e/e2e_test.go` 绕过网关直打 mock），让其真正走 `PipelineChatHandler` → Pipeline → 上游链路，否则端到端覆盖为零。

4. **清理死代码**：删除 `internal/server/router.go`、`internal/server/handler/handler.go`（`AdminHandler`/`GatewayHandler` stub）、`web/features/` 空壳，避免维护者误读装配关系。

### P1 — 补齐企业网关基本面（对标 TokenHub/one-api 已有）

5. **补 Organizations / Applications 控制面**：`organization.go` 仓储全是 `return nil` 桩，且用 `*sql.DB` 与 pgxpool 不一致；无 `Application` 仓储/handler/路由。domain-model 把这俩列为一等实体但实现缺失，导致「哪个 application 消耗最多 token」无法回答。

6. **成本归因细化**：当前 `QuotaMiddleware` 只算 org 级月度总额（`app.go:208-221`）。需下沉到 Application/API Key/Model 维度，并支持按 metadata 的 project/team/env 标签归因（domain-model §6 已预留 metadata 策略，未落地查询）。

7. **真正的 OpenTelemetry 导出**：接入 OTLP exporter（gRPC/HTTP），让 span 真正发到 Jaeger/Tempo。当前 traceparent 只传播不落盘，生产排障等于盲飞。

8. **Provider 契约测试**：为 Anthropic/Gemini/Compatible 建立非流式/流式/错误/超时/usage 五类契约测试（AGENTS.md §5.5 已要求，未实现）。

9. **请求日志与审计**：默认不存 prompt 全文（正确），但需提供显式 opt-in 的请求/响应内容留存 + 保留期策略，满足合规审计场景（TokenHub/Portkey 都有）。

### P2 — 向控制层演进（Portkey 级差异化能力）

10. **条件路由（Conditional Routing）**：基于 metadata/请求特征（如模型能力、上下文长度、用户标签）动态选路。✅ 已落地 Target 级 conditions（`X-BettaGate-*` 头）+ `weighted`/`round_robin`/`canary` 策略；后续可扩展模型能力/上下文长度等条件源。

11. **语义缓存（Semantic Cache）**：相似请求命中缓存降本降延迟。这是 Portkey 相对 one-api/TokenHub 的显著差异点，也是 FinOps 价值高地。

12. **预算与配额引擎**：从单一月度硬限升级为多维度（per-app/per-key/per-model、按金额或 token、滚动窗口）+ 告警 webhook 联动（webhook 引擎已有，可复用）。

13. **RBAC 与角色分治**：参考 TokenHub 的「普通用户/团队负责人/平台管理员」三工作台模型。当前 SSO 已能建用户（`user.go`），但无角色/权限分层，管理 API 无鉴权（admin 路由无 auth middleware，`app.go:284` 仅 CORS）。

14. **Prompt 管理与版本化**：Portkey 的核心差异化之一，企业需要中心化管理、测试、版本控制 prompt。

### P3 — 生态与规模化

15. **更多 Provider**：Azure OpenAI、AWS Bedrock、Vertex AI、Mistral、Cohere、国产（通义/文心/星火/智谱/混元）。one-api 30+、Portkey 1600+ 是巨大差距。

16. **多机/水平扩展**：当前 Redis 限流可选，但路由规则在内存（`MemoryResolver` 启动时加载，`app.go:162-173`），规则变更需重启或手动 `RegisterResolvedRoute`。需要路由规则变更的实时广播/失效机制。

17. **管理 API 鉴权**：控制面 `/api/v1/*` 除 SSO 外无任何鉴权中间件，任何人可创建/删除 Provider/Key——这是**安全隐患**，应在 P1 甚至 P0 修复。

---

## 五、关键风险与建议

### 5.1 战略层面

BettaGate 的「Gateway First，控制面后置」策略与文档高度自洽，方向正确。但需注意：

- **TokenHub 的定位几乎完全重合**（企业级 AI 网关、Token 治理、OIDC/RBAC、成本归因、私有化部署、Apache 2.0 开源），且已先发开源。BettaGate 需找到差异化锚点，否则在同赛道正面竞争处于后发劣势。
- **AGENTS.md §8.7 明确不把「订阅账号池化（ToS 敏感中转）」作为主路径**——这与 one-api/TokenHub 的多账号调度模式划清界限，是正确的合规姿态，但也意味着放弃了国内灰产中转市场的「快捷变现」路径，需靠正规企业市场证明价值。

### 5.2 执行层面（必须立即处理）

| 风险 | 严重度 | 位置 |
|------|--------|------|
| 管理面 API 无鉴权，任何人可增删 Provider/Key | 🔴 高 | `app.go:284-333` |
| 适配器文本中心化，tool/vision/reasoning 丢失 | 🔴 高 | `provider/openai/transform.go`、`anthropic/client.go`、`gemini/client.go` |
| OTel 链路不导出，生产排障困难 | 🟡 中 | `observability/tracer.go:146-148` |
| Organizations/Applications 控制面缺失 | 🟡 中 | `repository/postgres/organization.go` 全桩 |
| 路由规则内存态，变更不实时生效 | 🟡 中 | `app.go:162-173`、`routing/resolver` |
| e2e 测试不经过网关，CI 误报绿 | 🟡 中 | `tests/e2e/e2e_test.go` |

### 5.3 建议的下一步路线图

```
Phase 1 (P0, 2-3 周)：修硬伤
  → 适配器能力建模(tool/vision/reasoning) + /v1/models 真实化 + 管理面鉴权 + e2e 修复 + 死代码清理

Phase 2 (P1, 3-4 周)：补基本面
  → Org/App 控制面 + 成本归因细化 + OTel 导出 + 契约测试 + 审计日志 opt-in

Phase 3 (P2, 4-6 周)：控制层演进
  → 条件路由 + 语义缓存 + 预算引擎 + RBAC 角色分治

Phase 4 (P3, 持续)：规模化
  → Provider 扩展 + 水平扩展(路由实时生效) + Prompt 管理
```

---

## 六、总体评估

**BettaGate 是一个架构设计扎实、原则清晰、但实现深度参差的 v0.1 产品。**

- **架构层（优）**：领域建模清晰、依赖规则严格、7 步管线完整、Capability Sacred 与 Usage Before Governance 真正落地到代码、流式 accounting 不阻塞、容灾三态熔断 + 同模型转移设计专业。
- **数据面（良）**：核心 chat/embeddings/streaming 可用，PII + Guardrail + 异步 usage 是亮点；但适配器协议层覆盖浅，对 Agent/多模态场景会「静默丢能力」。
- **控制面（中）**：6 个管理域 + SSO 已装配，但 Org/App 缺失、管理面无鉴权、成本归因粗。
- **可观测/测试（中下）**：Prometheus 真实但 OTel 空；单测/集成测有亮点但 e2e 失真、无契约测试。
- **对标差距**：相对 one-api 缺 Provider 广度与计费成熟度；相对 TokenHub 缺角色分治与审计完整度；相对 Portkey 缺缓存/条件路由/Prompt 管理/合规认证等控制层高阶能力。

**距离「完备企业级 AI Gateway」约还需 2-3 个 Phase（3-6 个月）的持续投入**，其中 P0 的适配器能力建模与管理面鉴权是阻塞生产可用的必须项，应立即启动。

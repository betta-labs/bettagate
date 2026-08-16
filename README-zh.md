# BettaGate (中文)

**企业级 AI 网关** — 高可用、统一、兼容 OpenAI 协议的企业 AI 基础架构，用于连接、管理、调度与观测多模型 Provider。

[English](README.md) · [简体中文](README-zh.md)

> **产品北极星：** 首先成为一个极佳的 AI 网关；让真实的企业使用数据告诉我们控制面（Control Plane）该如何演进。

---

## 为什么选择 BettaGate？

现代企业往往同时接入 OpenAI、Anthropic、Google Gemini、国产大模型（DeepSeek、Moonshot 等）以及自建 AI 服务，然而普遍缺乏统一且可靠的接入层：

- **统一标准化** — 统一兼容 OpenAI 协议的 `/v1/chat/completions` (流式 SSE) 与 `/v1/embeddings` 向量接口
- **高可用与容灾** — 三态熔断器 (Closed/Open/Half-Open)、Full Jitter 退避重试、Redis 分布式限流与 **同模型 (Same-Model)** 平滑故障转移
- **企业财务护栏** — 灵活的 RPM 限流与企业月度预算配额护栏 (Soft 80% 警告标头 + Hard 100% 拦截)
- **安全与合规** — 企业级 OIDC / OAuth2 单点登录 (SSO)、数据库凭证 AES-256-GCM 强加密、API Key SHA-256 哈希散列、Prompt 提示词注入与越狱护栏
- **实时告警** — HMAC-SHA256 签名的 Webhook 告警引擎 (熔断、预算告警、护栏拦截实时通知)
- **模型能力神圣原则** — **Model Capability Is Sacred**：绝不隐式将请求降级至弱模型

---

## 架构概览

```text
               ┌─────────────────────────────────┐
               │     BettaGate Web Dashboard     │
               │   (Next.js 14 — Dark Mode GUI)  │
               └────────────────┬────────────────┘
                                │ :8081 管理 REST API & SSO
               ┌────────────────▼────────────────┐
               │      BettaGate 网关数据面       │
               │  认证 · 安全护栏 · 调度 · 统计  │
               │    (7步数据 Pipeline — Go)      │
               └────────┬───────────────┬────────┘
                        │               │
            PostgreSQL 16 & Redis        ▼
             (pgx 连接池与存储)     大模型 Provider
                         (OpenAI / Anthropic / Gemini / Compatible)
```

### 7步数据 Pipeline 架构

```text
客户端请求
  ├── 1. 校验与上下文注入 (SHA-256 API Key 检索与月度预算预检)
  ├── 2. 安全与合规扫描 (Prompt Injection 越狱扫描与 PII 脫敏)
  ├── 3. 路由调度解析 (优先级 + Nginx Smooth WRR 平滑权重)
  ├── 4. Provider 匹配与凭证解密 (AES-256-GCM 解密)
  ├── 5. 上游请求执行 (429/5xx 重试退避 & Same-Model 故障转移)
  ├── 6. PII 脱敏还原 (流式与非流式 Chunk 还原)
  └── 7. 异步统计与事件分发 (非阻塞 Channel 消费与 Webhooks 告警)
```

---

## 核心特性

| 功能模块 | 详细说明 |
|----------|----------|
| **OpenAI 协议兼容** | 完整支持 `/v1/chat/completions` (流式 SSE 与非流式)、`/v1/embeddings` (向量) 及 `/v1/models` |
| **多厂商适配器** | 原生支持 OpenAI（工具调用 + 多模态）、Anthropic Messages API（tool use + 视觉 + 流式工具事件）、Google Gemini（函数调用 + 视觉）、DeepSeek 及 OpenAI-Compatible 上游；并含 Azure OpenAI、AWS Bedrock（SigV4 + ConverseStream 流式）、Qwen、智谱、Kimi、千帆、百炼、火山引擎 |
| **同模型故障转移** | 严格限定在相同模型间跨 Provider 轮询与容灾，**禁止隐式模型能力降级** |
| **条件路由与 Canary** | Target 级 `conditions` 按 `X-BettaGate-*` 请求头（tier/canary 等）匹配，配合 `weighted`/`round_robin`/`canary` 策略实现灰度流量切分 |
| **分布式限流与熔断** | Redis 滑动窗口 RPM 限流 + 跨副本共享三态熔断状态（150ms 内存平滑降级），结合健康探测 |
| **月度预算配额** | 通过 `/api/v1/budgets` 配置组织级预算（80% 软告警标头 + 100% 硬拦截），每次用量事件基于模型单价计算成本 |
| **提示词安全护栏** | 内置启发式越狱防御 (DAN, 系统提示词泄漏检测) + 可持久化的自定义规则，**流式与非流式路径均生效**，支持 `block`, `log`, `sanitize` 策略 |
| **语义缓存** | 余弦相似度响应缓存（内存或 Redis 共享），对确定性、无工具、无 PII 的请求直接命中返回——降本降延迟；阈值/TTL 可配置，命中事件与指标可观测 |
| **企业单点登录 (SSO)** | 支持 GitHub, Google, 自建 OIDC，结合 JIT 自动建号与 JWT 安全 Cookie |
| **Webhook 实时告警** | HMAC-SHA256 签名的 Webhook 分发引擎，支持 3 次指数退避重试 |
| **控制台 GUI 界面** | 现代 Next.js 14 深色模式控制台（覆盖 Provider, API Key, 路由规则, 算法模型, 护栏, Webhook 与日志） |
| **安全与隐私** | Provider 密钥 AES-256-GCM 加密，API Key SHA-256 哈希，默认不存储 Prompt 原文 |

---

## 快速开始

### 1. 使用 Docker Compose 一键启动

```bash
git clone https://github.com/betta-labs/bettagate.git
cd bettagate

# 配置环境变量（可选；本地开发默认值开箱即用）
cp .env.example .env

# 启动 Postgres 16, Redis, 网关核心 (:8080/:8081) 及 Web 控制台 (:3000)
docker-compose up -d
```

打开浏览器访问 `http://localhost:3000` 进入管理控制台。

> ⚠️ **生产环境**：切勿使用开发默认值部署。请设置 `BG_ENV=production` 与强随机且
> 已备份的 `BG_SECURITY_MASTER_SECRET`（≥ 32 字节）——它用于加密 Provider 凭证
> 与签发 SSO 会话。详见[配置](#配置)与[安全](#安全)。

### 2. 第一条请求 · 四步开通（已验证路径）

打开 `http://localhost:3000` 控制台，跟随总览页的引导（每步会标记完成状态）：

1. **配置 AI 厂商** — `/providers`：添加上游（如 DeepSeek）与真实 API Key；
   选中模型与 1:1 路由规则会自动注册。
2. **创建应用** — `/applications`：应用是按应用成本归因的挂载点。
3. **创建 API Key** — `/api-keys`：创建 Key 并绑定到应用（未显式绑定的 Key
   会自动挂到组织「默认应用」）。
4. **试调一次调用** — 用总览页的 Live Playground 发送真实请求，再到 `/usage`
   核对：模型名、应用名、成功/失败状态与预估成本必须与你发送的一致。

验收标准：第 4 步后，用量页显示真实调用的模型名、应用名（新 Key 不再出现
`unknown`），失败请求带有可解释的 `error_code`。对 compose 栈执行
`make verify-attribution` 可自动验证以上全部断言。

### 3. 本地开发与测试

```bash
# 运行单元测试
make test

# 启动后端网关
make run
```

> **v0.1 边界**：BettaGate 首先是优秀的网关。复杂预算、SSO/SCIM、完整 RBAC、
> MCP 网关与 SaaS 计费等暂不纳入，等待真实使用数据再演进。

---

## API 接口规范

- **OpenAPI 3.0 规范**：参见 [`pkg/api/openapi/openapi.yaml`](pkg/api/openapi/openapi.yaml)
- **网关数据面**：`POST http://localhost:8080/v1/chat/completions`, `POST http://localhost:8080/v1/embeddings`, `GET http://localhost:8080/v1/models`
- **控制管理面**：`http://localhost:8081/api/v1` (Providers, API Keys, Routing Rules, Models, Guardrails, Webhooks, Auth/SSO, Usage)
- **监控与健康检查**：`GET http://localhost:8081/metrics`, `GET http://localhost:8081/healthz`

---

## 配置

BettaGate 全部通过环境变量配置，无需维护配置文件。复制
[`.env.example`](.env.example) 为 `.env` 后按需修改；`docker-compose up` 目前仅在
`docker-compose.yml` 中接线了一小部分开发配置，如需完整配置（或裸机运行）请先
`set -a && source .env && set +a` 再执行 `make run`。

| 变量 | 用途 | 默认值 |
|------|------|--------|
| `BG_ENV` | `development` \| `staging` \| `production` \| `test` | `development` |
| `BG_GATEWAY_ADDR` / `BG_ADMIN_ADDR` | 数据面 / 控制面监听地址 | `:8080` / `:8081` |
| `BG_DATABASE_URL` | PostgreSQL 连接串（启动时自动迁移） | 本地开发 DSN |
| `BG_REDIS_ADDR` | Redis（分布式限流、熔断、缓存状态） | `redis://localhost:6379` |
| `BG_SECURITY_MASTER_SECRET` | 凭证 AES-256 加密 + SSO JWT 签名（**生产必填**，≥ 32 字节） | 仅开发默认值 |
| `BG_ADMIN_TOKEN` | 控制面 API 自动化 Bearer Token | 空（开发模式绕过） |
| `BG_LOG_LEVEL` / `BG_LOG_DEV` | 日志级别与控制台/JSON 输出 | `info` / `true` |
| `BG_OTEL_EXPORTER_OTLP_ENDPOINT` | OpenTelemetry OTLP/HTTP 端点 | 空（仅日志透传） |
| `BG_CACHE_ENABLED` / `BG_CACHE_TTL` / `BG_CACHE_SIMILARITY_THRESHOLD` | 精确/语义响应缓存 | 关闭 |
| `BG_CACHE_EMBEDDING_*` | 语义缓存所需的 Embedding 端点 | 空（语义缓存关闭） |
| `BG_RETENTION_DAYS` | 定期清理 N 天前的 usage/审计事件（GDPR） | `0`（关闭） |
| `BG_SSO_*` | GitHub / Google / OIDC SSO 凭证与域名白名单 | 空（SSO 关闭） |
| `BG_WEB_URL` | Web 控制台地址（SSO 回调跳转） | `http://localhost:3000` |

## 安全

- **静态凭证加密**：Provider API Key 使用 `BG_SECURITY_MASTER_SECRET` 做
  AES-256-GCM 加密；原始密钥绝不进入日志、Trace 或 API 响应，UI 仅显示掩码。
- **网关 API Key**：以 SHA-256 哈希存储，支持过期时间与 Key/App/Org 三级配额。
- **日志不落敏感数据**：默认不记录完整 prompt/响应与密钥；流式与非流式路径均做
  PII 脱敏与字段保真。
- **漏洞上报**：发现安全漏洞请私信报告，**不要**在公开 issue 里贴利用细节。
- **能力诚实**：故障转移只发生在同模型目标之间，绝不静默降级高端模型。

## 参与贡献

欢迎提交 PR。架构与边界见 [`AGENTS.md`](AGENTS.md) 与
[`docs/architecture.md`](docs/architecture.md)，提交前请先阅读。

- **设计原则**：垂直切片优先于横向抽象、能力神圣的路由、显式配置、默认安全。
- **测试**：纯逻辑用表驱动单测；每个 Provider 适配器都有契约测试；`make test`
  必须保持全绿。
- **文档**：行为变更时同步更新 `README`、`README-zh`、`docs/domain-model.md`
  与差距分析（`docs/GAP-ANALYSIS.md`）。

## 许可证

BettaGate 采用 [Apache License 2.0](LICENSE) 开源。
版权与署名信息见 [`NOTICE`](NOTICE)。

第三方依赖保留各自的许可证（见 [`go.mod`](go.mod) 与
[`web/package-lock.json`](web/package-lock.json)）。

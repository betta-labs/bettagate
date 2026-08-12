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

# 启动 Postgres 16, Redis, 网关核心 (:8080/:8081) 及 Web 控制台 (:3000)
docker-compose up -d
```

打开浏览器访问 `http://localhost:3000` 进入管理控制台。

### 2. 本地开发与测试

```bash
# 运行单元测试
make test

# 启动后端网关
make run
```

---

## API 接口规范

- **OpenAPI 3.0 规范**：参见 [`pkg/api/openapi/openapi.yaml`](pkg/api/openapi/openapi.yaml)
- **网关数据面**：`POST http://localhost:8080/v1/chat/completions`, `POST http://localhost:8080/v1/embeddings`, `GET http://localhost:8080/v1/models`
- **控制管理面**：`http://localhost:8081/api/v1` (Providers, API Keys, Routing Rules, Models, Guardrails, Webhooks, Auth/SSO, Usage)
- **监控与健康检查**：`GET http://localhost:8081/metrics`, `GET http://localhost:8081/healthz`

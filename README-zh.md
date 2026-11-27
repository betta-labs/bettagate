# BettaGate (中文)

**企业级高性能 AI Gateway 与控制面** — 面向企业多模型、多智能体（Agent）工作负载的低延迟、透明、安全管控基础设施。

[English](README.md) · [简体中文](README-zh.md)

> **产品定位：** 极致低延迟（P50 < 0.2ms）的数据面网络，结合显式、可观测的现代企业 AI 控制面。恪守能力神圣原则（Model Capability Is Sacred），拒绝静默降级。

---

## 为什么企业选择 BettaGate？（核心差异化优势）

| 评测维度 | BettaGate (Go 1.26+) | LiteLLM (Python) | Portkey (Node.js) | One-API / new-api |
|---|:---:|:---:|:---:|:---:|
| **架构与性能** | **纯 Go 原生高并发，P50 < 0.03ms** | Python/FastAPI，开销大 | Node.js 单线程 | Go/Gin 基础聚合 |
| **流式传输保证** | **Zero Full-Buffer 零内存阻塞** | 流式分块有延迟 | 缓冲流式 | 简单透传 |
| **PII 隐私合规** | **高精算法级（ISO 7064/Luhn）+ 双向还原** | 仅单向抹除 | 基础脱敏 | ❌ 无 |
| **组织归因治理** | **四级架构 (Org→Project→App→Key)** | 组织/用户两级 | 工作区 | 渠道/用户 |
| **限流矩阵** | **RPM + 真实消耗 TPM + CAS 并发槽位** | 基础 RPM/TPM | 基础限流 | 基础 IP 限流 |
| **降级防范** | **恪守 Capability Sacred（严禁静默降级）** | 允许自动降级 | 允许降级 | 乱序 Fallback |
| **私有化与生态** | **100% 自托管 + 全球与国产大模型双原生** | 偏海外云 | 偏海外 SaaS | 偏中继拼车 |

---

## 核心三大杀手锏

### 1. 2-Way PII 算法级双向脱敏与流式还原 (The 2-Way PII Shield)
* **高精度纯算法识别**：内置 **ISO 7064:MOD 11-2（中国居民身份证）**、**Luhn 模 10（银行卡/信用卡）**、**GB 32100（统一社会信用代码）**、**云厂商密钥（OpenAI/Anthropic/AWS/GitHub）**、**JWT 凭证** 与 E.164 手机号。
* **双向会话反脱敏（Anonymize）**：在数据离开企业边界前替换为 `[IDCARD_1]`、`[PHONE_1]`，并在 **正文、Reasoning 推理块与流式 `tool_calls` 参数** 的 SSE 分块中跨越 chunk 边界实时还原，业务与 Coding Agent 零感接入。

### 2. 四级 FinOps 财务归因与精细化 RBAC (Hierarchical Governance)
* **`Organization → Project → Application → API Key`** 四级层级体系，配套平台 4 角色 RBAC（`admin` / `team_leader` / `member` / `viewer`）、组织级权限（`org_admin` / `member`）与项目成员（`project_members`）。
* **多维阶梯管控**：RPM 滑动窗口、**基于真实上游消耗驱动的 TPM 速率限制**、CAS 原子并发槽位与 Redis 预算追踪，支持 80% 软预警与 100% 硬阻断。
* **财务级 Showback 账单导出**：一键导出按部门/项目分摊的 Token 细项与美元成本报表，直连企业 ERP。

### 3. 同模型跨厂商故障转移 & Coding Agent 全栈兼容
* **恪守能力神圣原则**：主用上游故障时仅允许同模型跨厂商平滑 failover（例如 `claude-sonnet-4-6` 或 `gpt-5.2`），**绝不擅自降级为弱模型**。
* **Coding Agent 协议桥接与代理隔离**：同时支持 Anthropic `/v1/messages` 原生直通与无缓冲跨方言实时转译（**Claude Code** 可直接驱动 DeepSeek / Qwen / OpenAI / 私有 vLLM），支持 Per-Provider 独立出站代理（`outbound_proxy`）、上游模型一键发现同步与控制台 Agent 快速接入代码生成。

---

## 架构概览

```text
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                         Gateway 数据面 (:8080)                                          │
│  Auth ─► RPM/TPM/并发/预算 ─► Exact/Semantic Cache ─► Prompt注入 ─►                     │
│  Guardrail/PII插件(PG热点同步) ─► 智能路由解析 ─► 原生直通或跨方言实时SSE流            │
└────────────────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                      Control Plane 控制面 (:8081)                                      │
│  SSO / BG_ADMIN_TOKEN JWT ─► 4角色与项目级 RBAC ─► 四级归因 ─► 审计自证导出             │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 快速开始

### 方式一：生产级 Docker Compose 一键启动

```bash
git clone https://github.com/betta-labs/bettagate.git
cd bettagate

# 启动生产套件（PostgreSQL 16, Redis 7, BettaGate 核心, Web 控制台, Prometheus）
export BG_SECURITY_MASTER_SECRET="your-secure-32b-master-secret!"
export BG_ADMIN_TOKEN="your-bootstrap-admin-token"
docker compose -f docker-compose.prod.yml up -d

# 一键运行部署与配置自检
bettagate doctor
```

打开浏览器访问 `http://localhost:3000` 使用 `BG_ADMIN_TOKEN` 或已配置的 OAuth/OIDC SSO 登录控制台（非开发环境默认禁止 Mock SSO 登录）。

### 方式二：Kubernetes Helm Chart 部署

```bash
# 进入 Helm Chart 目录
cd deploy/helm/bettagate

# 安装到 Kubernetes 集群
helm install bettagate . -n ai-gateway --create-namespace \
  --set ingress.hosts[0].host=gateway.ai.yourcompany.com \
  --set secrets.masterSecret="your-secure-32b-master-secret!"
```

---

## 开发者快速接入示例

BettaGate 完全兼容 OpenAI SDK，只需修改 `base_url` 与 `api_key`：

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8080/v1",
    api_key="sk-betta-live-your-project-key",
    default_headers={"X-Betta-PII-Action": "anonymize"}  # 动态指定脱敏策略
)

response = client.chat.completions.create(
    model="gpt-5.2",
    messages=[{"role": "user", "content": "帮我核对客户身份证 110101199003072345 的信息"}],
    stream=True
)

for chunk in response:
    if chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end="", flush=True)
```

---

## 性能基准测试 (Benchmark)

在包含**四级鉴权、PII 算法脱敏、动态路由解析与异步事件落库**的完整流水线下：
* **P50 网关附加延迟**：`0.025 ms (24.5 μs)`
* **P99 延迟稳定性**：`0.18 ms`
* **单机吞吐峰值**：`40,000+ RPS`
* **内存基准占用**：`32 MB`

详细压测报告请参见 [docs/benchmark.md](docs/benchmark.md)。

---

## 许可协议

本项目采用 [Apache 2.0 License](LICENSE) 商业友好开源协议。

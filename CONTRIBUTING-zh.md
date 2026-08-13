# BettaGate 贡献指南

感谢你对 **BettaGate** 项目的关注与支持！我们热忱欢迎来自全球开发者的 Bug 报告、新功能建议、文档改进与 Pull Request 代码贡献。

BettaGate 是一个**企业级 AI 网关**：旨在为企业接入、管理、路由和观测多个 AI 模型厂商提供可靠、统一、兼容 OpenAI 协议的底层基础设施。

---

## 1. 核心非协商原则

在提交代码前，请确保你的贡献完全符合 BettaGate 的核心架构原则（详见 `AGENTS.md`）：

1. **Model Capability Is Sacred（模型能力神圣不可侵犯）**：
   - **禁止**：在遇到错误或成本限制时，静默将高级模型（如 `gpt-4o`）自动降级为低级/弱模型（`gpt-4o-mini`）。
   - **允许**：同模型跨 Provider 故障转移（例如：Azure OpenAI 故障时无缝切至 OpenAI 官方相同的 GPT-4o 模型）。
2. **显式配置**：
   - 追求行为可预测而非隐式“聪明”。严禁未经管理员明确配置的隐式策略重写或自动权限修改。
3. **Usage 优先于 Governance**：
   - 每次请求都必须能产生标准化 `UsageEvent`。若上游未返回精准 Token 数量，应标记 `usage_available = false`，严禁伪造 Token 消耗数。
4. **安全与隐私第一**：
   - 数据库中的 Provider 凭证必须采用 AES-256-GCM 落地加密。网关 API Key 必须使用 SHA-256 哈希存储。默认绝不记录明文 API Key 或原始提示词/响应文本。

---

## 2. 本地开发环境准备

### 环境依赖
- **Go**: 1.24+ (或 Go 1.26+)
- **Node.js**: 18+ (用于开发 `web/` 下的 Next.js 控制台)
- **Docker & Docker Compose**: 用于启动本地 PostgreSQL 16 与 Redis 7

### 快速启动

1. **克隆代码库**：
   ```bash
   git clone https://github.com/betta-labs/bettagate.git
   cd bettagate
   ```

2. **启动本地基础服务 (PostgreSQL & Redis)**：
   ```bash
   docker-compose up -d
   ```

3. **运行数据库迁移并启动网关**：
   ```bash
   make dev
   ```
   或直接运行：
   ```bash
   go run ./cmd/bettagate
   ```

4. **运行单元测试**：
   ```bash
   make test
   ```

5. **启动前端 Web 控制台**：
   ```bash
   cd web
   npm install
   npm run dev
   ```
   访问 `http://localhost:3000` 进入管理控制台。

---

## 3. 如何添加新的 AI 厂商适配器 (Provider)

添加新厂商非常简单，分为 Layer 1（OpenAI 兼容型）与 Layer 3（原生协议型）：

### 途径 A：OpenAI 兼容厂商（Layer 1，零代码改动）
若目标厂商支持标准 OpenAI Chat Completions 接口 (`/v1/chat/completions`)，你**无需**编写新的 Go 包，只需在 `internal/provider/templates.go` 中添加一条 Catalog 目录配置即可：

```go
{
    Type: "myprovider", Name: "MyProvider AI", DefaultBaseURL: "https://api.myprovider.com/v1",
    Description: "MyProvider OpenAI-compatible endpoint.",
    SuggestedModels: []string{"my-model-v1"}, CredentialHint: "sk-...",
    SupportsVision: true, SupportsTools: true, SupportsStream: true,
    Models: []ModelTemplate{
        {ModelID: "my-model-v1", DisplayName: "My Model V1", ContextWindow: 32768, DefaultInputPrice: 0.50, DefaultOutputPrice: 1.50},
    },
}
```

### 途径 B：自定义原生协议厂商（Layer 3）
若厂商采用非 OpenAI 格式（如 Anthropic Messages API 或 Gemini generateContent）：
1. 在 `internal/provider/<name>/` 下创建新包。
2. 实现 `provider.Provider` 与 `provider.Transformer` 接口。
3. 在 `internal/provider/register/register.go` 中通过 `provider.RegisterConstructor(...)` 注册构造函数。
4. 编写 `internal/provider/<name>/<name>_test.go` 单元测试。

---

## 4. Commit 规范

- **代码风格**：遵循 `gofmt` 标准与 Go 最佳实践。所有 I/O 方法首参数传递 `context.Context`，错误信息使用 `fmt.Errorf("...: %w", err)` 包装。
- **Commit 提交格式**：采用 Angular Conventional Commits 规范：
  - `feat: add SiliconFlow provider template`
  - `fix: resolve SSE streaming tool_calls parsing edge case`
  - `docs: update deployment architecture diagram`
  - `test: add CanaryWeightedSelector unit tests`

---

## 5. Pull Request 提交要求

1. Fork 项目仓库并创建分支 (`git checkout -b feature/amazing-provider`)。
2. 在本地通过全量测试：`go test ./...`。
3. 确保代码编译无误：`go build ./...`。
4. 提交 Pull Request 到 `main` 分支，并勾选 PR 模板中的所有确认项。

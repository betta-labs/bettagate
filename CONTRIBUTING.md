# Contributing to BettaGate

Thank you for your interest in contributing to **BettaGate**! We welcome bug reports, feature requests, documentation improvements, and pull requests from developers around the world.

BettaGate is an **enterprise AI Gateway**: a reliable, unified, OpenAI-compatible infrastructure for managing, routing, and observing multiple AI providers.

---

## 1. Non-Negotiable Core Principles

Before submitting code, please ensure your contribution adheres to our core architectural principles (defined in `AGENTS.md`):

1. **Model Capability Is Sacred**:
   - **Forbidden**: Silently downgrading from a premium model (e.g. `gpt-4o`) to a cheaper/weaker model (`gpt-4o-mini`) on error or cost limits.
   - **Allowed**: Same-model failover across providers (e.g., Azure OpenAI -> Official OpenAI for the same model).
2. **Explicit Configuration**:
   - Predictable over clever. No silent policy rewrites or hidden automatic permissions mutations.
3. **Usage Before Governance**:
   - Every request must produce a valid `UsageEvent`. If upstream usage tokens are unavailable, mark `usage_available = false` instead of fabricating fake token counts.
4. **Security & Privacy First**:
   - Encrypt provider credentials at rest using AES-256-GCM. Hash API keys with SHA-256. Never log raw credentials or full prompt/response payloads by default.

---

## 2. Development Setup

### Prerequisites
- **Go**: 1.24+ (or Go 1.26+)
- **Node.js**: 18+ (for Web Dashboard under `web/`)
- **Docker & Docker Compose**: For local PostgreSQL 16 & Redis 7

### Local Environment Setup

1. **Clone the repository**:
   ```bash
   git clone https://github.com/betta-labs/bettagate.git
   cd bettagate
   ```

2. **Start backing services (PostgreSQL & Redis)**:
   ```bash
   docker-compose up -d
   ```

3. **Run database migrations & start the development server**:
   ```bash
   make dev
   ```
   Or run directly:
   ```bash
   go run ./cmd/bettagate
   ```

4. **Run unit tests**:
   ```bash
   make test
   ```

5. **Start Web Console UI**:
   ```bash
   cd web
   npm install
   npm run dev
   ```
   Access the web console at `http://localhost:3000`.

---

## 3. How to Add a New Provider Adapter

Adding a new provider is straightforward using Layer 1 (`NewTypedClient`) or Layer 3 (Native Adapter):

### Step A: Check if OpenAI-Compatible (Layer 1)
If the upstream provider supports the standard OpenAI Chat Completions endpoint (`/v1/chat/completions`), you do **not** need a new Go adapter package! Simply add a catalog entry in `internal/provider/templates.go`:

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

### Step B: Custom Protocol Translation (Layer 3)
If the provider uses a custom wire format (like Anthropic Messages API or Gemini generateContent):
1. Create a package under `internal/provider/<name>/`.
2. Implement the `provider.Provider` and `provider.Transformer` interfaces.
3. Register the constructor in `internal/provider/register/register.go` using `provider.RegisterConstructor(...)`.
4. Add unit tests in `internal/provider/<name>/<name>_test.go`.

---

## 4. Code & Commit Conventions

- **Go Code Style**: Follow `gofmt` and standard Go idioms. Pass `context.Context` as the first parameter. Return wrapped errors with context (`fmt.Errorf("...: %w", err)`).
- **Commit Messages**: Use Angular Conventional Commits:
  - `feat: add SiliconFlow provider template`
  - `fix: resolve SSE streaming tool_calls parsing edge case`
  - `docs: update deployment architecture diagram`
  - `test: add CanaryWeightedSelector unit tests`

---

## 5. Pull Request Guidelines

1. Fork the repository and create a feature branch (`git checkout -b feature/amazing-provider`).
2. Run all unit tests locally: `go test ./...`.
3. Ensure your code compiles cleanly: `go build ./...`.
4. Submit a Pull Request targeting `main`. Complete all checkboxes in the PR template.

## Description

Summarize the technical changes made in this Pull Request and why they are necessary.

Fixes #(issue)

## Type of Change

- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [ ] ✨ New feature (non-breaking change which adds functionality)
- [ ] ⚡ Performance optimization
- [ ] 🔒 Security fix / credential hardening
- [ ] 📝 Documentation update
- [ ] 🧪 Tests enhancement

## Core Principles Checklist (`AGENTS.md`)

- [ ] **Model Capability Is Sacred**: This PR does **NOT** implement silent cross-model downgrades on error or cost limits.
- [ ] **Explicit Configuration**: Behavior is predictable; no hidden automatic permission changes or implicit policy rewrites.
- [ ] **Security**: Credentials are encrypted at rest using AES-256-GCM. No raw API keys or secret tokens appear in logs.
- [ ] **Usage Before Governance**: All request paths emit accurate `UsageEvent`s or honestly set `usage_available = false`.

## Verification

- [ ] `go test ./...` passed locally with zero errors.
- [ ] `go build ./...` compiled cleanly.
- [ ] Added or updated unit tests covering the new changes.

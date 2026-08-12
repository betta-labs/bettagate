# BettaGate Deployment Guide

## Docker Compose
Deploy locally or in staging using Docker Compose:

```bash
docker-compose up -d
```

## Production Deployment
- **Database**: PostgreSQL 15+ instance with read-replicas.
- **Cache**: Redis 7+ cluster for rate limiting and quota counters.
- **Container Orchestration**: Kubernetes deployment with Horizontal Pod Autoscaler based on CPU & Request Latency.

## Observability (OpenTelemetry)

BettaGate exports OpenTelemetry traces via OTLP/HTTP when an endpoint is configured:

```bash
export BG_OTEL_EXPORTER_OTLP_ENDPOINT=http://jaeger:4318   # or OTEL_EXPORTER_OTLP_ENDPOINT
```

Span names: `gateway.chat_completions`, `gateway.embeddings` (request level) and
`provider_chat_execution`, `provider_embeddings_execution` (upstream level).
The W3C `traceparent` header is propagated to upstream providers automatically,
so traces span client → BettaGate → provider. Without an endpoint, tracing
falls back to log-only propagation (no exporter, no overhead).

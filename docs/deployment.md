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

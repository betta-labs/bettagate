# BettaGate API Specifications

## Data Plane APIs (Port 8080)

- `POST /v1/chat/completions`: OpenAI-compatible Chat Completion endpoint.
- `POST /v1/embeddings`: OpenAI-compatible Embeddings endpoint.
- `GET /v1/models`: List available virtual model aliases.

## Control Plane Admin APIs (Port 8081)

- `GET /api/v1/organizations`: List organizations.
- `POST /api/v1/organizations`: Create organization.
- `POST /api/v1/api-keys`: Provision new API Key.
- `GET /api/v1/usage/summary`: Query usage and cost reports.

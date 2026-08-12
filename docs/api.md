# BettaGate API Specifications

## Data Plane APIs (Port 8080)

- `POST /v1/chat/completions`: OpenAI-compatible Chat Completion endpoint.
- `POST /v1/embeddings`: OpenAI-compatible Embeddings endpoint.
- `GET /v1/models`: List available virtual model aliases.

## Control Plane Admin APIs (Port 8081)

- `GET/POST /api/v1/organizations`、`GET/PUT/DELETE /api/v1/organizations/{id}`: Organization CRUD.
- `GET/POST /api/v1/organizations/{id}/members`、`PUT/DELETE /api/v1/organizations/{id}/members/{userID}`: Organization member management (list, add by email, update role, remove). Platform admins and org-scoped admins only.
- `GET/POST /api/v1/applications`、`GET/PUT/DELETE /api/v1/applications/{id}`: Application CRUD for usage attribution.
- `GET /api/v1/organizations`: List organizations.
- `POST /api/v1/organizations`: Create organization.
- `POST /api/v1/api-keys`: Provision new API Key.
- `GET /api/v1/usage/summary`: Query usage and cost reports.
- `GET/PUT/DELETE /api/v1/budgets`: Monthly budget quota configuration.
- `GET/PUT/DELETE /api/v1/routing/rules/{id}`: Routing rule inspection/update/deletion (hot reload).
- Management routes require `Authorization: Bearer <BG_ADMIN_TOKEN>` or an SSO session cookie; mutating routes require the `admin` role (viewer is read-only).

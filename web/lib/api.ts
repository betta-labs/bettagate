const API_BASE = process.env.NEXT_PUBLIC_ADMIN_API || '/api/v1';

export interface User {
  sub: string;
  email: string;
  name: string;
  role: string;
  global_role?: string;
}

export interface Provider {
  id: string;
  organization_id: string;
  name: string;
  type:
    | 'openai'
    | 'anthropic'
    | 'gemini'
    | 'openai-compatible'
    | 'deepseek'
    | 'kimi'
    | 'zhipu'
    | 'qwen'
    | 'azure'
    | 'bedrock'
    | 'qianfan'
    | 'bailian'
    | 'volcengine'
    | 'mistral'
    | 'cohere'
    | 'ollama'
    | 'yi'
    | 'baichuan'
    | 'hunyuan'
    | 'vertexai';
  base_url: string;
  status: 'active' | 'disabled' | 'unhealthy';
  has_api_key?: boolean;
  metadata?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface ProviderTemplate {
  type: string;
  name: string;
  default_base_url: string;
  description?: string;
  suggested_models?: string[];
  models?: Array<{
    model_id: string;
    display_name: string;
    context_window?: number;
    supports_vision?: boolean;
    supports_tools?: boolean;
    supports_reasoning?: boolean;
    default_input_price?: number;
    default_output_price?: number;
    deprecated?: boolean;
  }>;
  credential_hint?: string;
}

export interface DiscoveredModel {
  id: string;
  display_name?: string;
  owned_by?: string;
  context_window?: number;
  input_price?: number;
  output_price?: number;
  already_registered?: boolean;
}

export interface APIKey {
  id: string;
  organization_id: string;
  application_id?: string;
  project_id?: string;
  name: string;
  key_prefix: string;
  key_hash?: string;
  masked_key: string;
  monthly_budget_usd?: number;
  rpm_limit?: number;
  tpm_limit?: number;
  max_concurrency?: number;
  allowed_models?: string[];
  denied_models?: string[];
  status: 'active' | 'revoked' | 'disabled';
  last_used_at?: string;
  expires_at?: string;
  created_at: string;
  raw_key?: string;
}

export interface RouteTarget {
  provider_id: string;
  model_id: string;
  priority: number;
  weight?: number;
  conditions?: Record<string, string>;
  condition_rules?: Array<{ key: string; operator: 'eq' | 'ne' | 'in' | 'exists'; value?: unknown }>;
}

export type RoutingStrategy = 'explicit' | 'failover' | 'weighted' | 'round_robin' | 'canary' | 'least_latency';

export interface RoutingRule {
  id: string;
  organization_id: string;
  name?: string;
  match_model: string;
  strategy: RoutingStrategy;
  targets: RouteTarget[];
  status: 'active' | 'disabled';
  created_at: string;
}

export interface ModelEntity {
  id: string;
  organization_id: string;
  provider_id: string;
  provider_model_id: string;
  display_name: string;
  context_window?: number;
  capabilities: string[];
  input_price?: number;
  output_price?: number;
  currency: string;
  status: 'active' | 'disabled';
  created_at: string;
}

export type Model = ModelEntity;

export interface UsageSummary {
  organization_id: string;
  total_requests: number;
  total_prompt_tokens: number;
  total_completion_tokens: number;
  total_tokens: number;
  total_cost: number;
}

export interface UsageEvent {
  id: string;
  request_id: string;
  organization_id: string;
  provider_id?: string;
  model_id?: string;
  input_tokens: number;
  output_tokens: number;
  total_tokens: number;
  latency_ms?: number;
  status: string;
  error_code?: string;
  created_at: string;
}

async function request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
  const url = `${API_BASE}${endpoint}`;
  const res = await fetch(url, {
    ...options,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  });

  if (!res.ok) {
    let msg = `API error ${res.status}`;
    try {
      const errJson = await res.json();
      if (errJson?.error?.message) {
        msg = errJson.error.message;
      }
    } catch {}
    throw new Error(msg);
  }

  return res.json();
}

export interface GuardrailRule {
  id: string;
  organization_id: string;
  name: string;
  category: 'prompt_injection' | 'jailbreak' | 'pii' | 'keyword_blacklist';
  action: 'block' | 'log' | 'sanitize';
  patterns: string[];
  status: 'active' | 'disabled';
  created_at: string;
}

export interface WebhookEndpoint {
  id: string;
  organization_id: string;
  name: string;
  url: string;
  secret?: string;
  events: string[];
  status: 'active' | 'disabled';
  created_at: string;
}

export interface Budget {
  id: string;
  organization_id: string;
  monthly_limit_usd: number;
  soft_ratio: number;
  status: 'active' | 'disabled';
  created_at: string;
  updated_at: string;
}

export interface Organization {
  id: string;
  name: string;
  slug: string;
  status: 'active' | 'disabled';
  created_at: string;
}

export interface Application {
  id: string;
  organization_id: string;
  name: string;
  type?: string;
  description?: string;
  status: 'active' | 'disabled';
  monthly_budget_usd?: number;
  created_at: string;
}

export interface AppUsageSummary extends UsageSummary {
  app_name?: string;
  application_id?: string;
  project_name?: string;
  project_id?: string;
}

export interface UserUsageSummary {
  user_id: string;
  user_email?: string;
  total_requests: number;
  total_prompt_tokens: number;
  total_completion_tokens: number;
  total_tokens: number;
  total_cost: number;
}

export interface InterceptionSummary {
  total_blocked: number;
  pii_blocked: number;
  guardrail_blocked: number;
  quota_blocked: number;
  rate_limit_blocked: number;
}

export interface TimeseriesPoint {
  day: string;
  requests: number;
  errors: number;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost: number;
}

export interface Prompt {
  id: string;
  organization_id: string;
  name: string;
  description?: string;
  status: string;
  current_version?: number;
  template: string;
  variables: string[];
  created_at: string;
}

export interface PromptVersion {
  id: string;
  prompt_id: string;
  version: number;
  template: string;
  variables: string[];
  created_at: string;
}

export interface Project {
  id: string;
  organization_id: string;
  name: string;
  type?: string;
  description?: string;
  status: string;
  created_at: string;
}

export interface OrgMember {
  user_id: string;
  email: string;
  name?: string;
  role: string;
  joined_at?: string;
}

export interface ProjectMember {
  project_id: string;
  user_id: string;
  role: string;
  joined_at: string;
}

export interface AdminAuditEvent {
  id: string;
  actor_user_id: string;
  actor_role: string;
  action: string;
  resource_type: string;
  resource_id: string;
  detail?: Record<string, unknown>;
  created_at: string;
}

export interface RequestAuditLog {
  id: string;
  request_id: string;
  organization_id: string;
  api_key_id?: string;
  model: string;
  status_code: number;
  anonymized_prompt?: string;
  anonymized_response?: string;
  pii_detections?: number;
  curl_command?: string;
  diagnostic_hint?: string;
  created_at: string;
}

export const DEFAULT_ORG_ID = '00000000-0000-0000-0000-000000000001';

export function getActiveOrgID(): string {
  if (typeof window === 'undefined') return DEFAULT_ORG_ID;
  return window.localStorage.getItem('bettagate_org_id') || DEFAULT_ORG_ID;
}

export function setActiveOrgID(orgID: string): void {
  if (typeof window === 'undefined') return;
  window.localStorage.setItem('bettagate_org_id', orgID || DEFAULT_ORG_ID);
}

export function getErrorMessage(err: unknown, fallback = 'Request failed'): string {
  if (err instanceof Error && err.message) return err.message;
  if (typeof err === 'string' && err) return err;
  return fallback;
}

export const api = {
  // Auth & SSO
  getMe: () => request<{ user: User }>('/auth/me').then(r => r.user),
  logout: () => request<{ status: string }>('/auth/logout', { method: 'POST' }),
  getSSOProviders: () => request<{ data: Array<{ id: string; name: string }> }>('/auth/providers').then(r => r.data || []),
  getAuthConfig: () => request<{ data: Array<{ id: string; name: string }>; mock_enabled?: boolean; token_login_enabled?: boolean }>('/auth/providers'),
  tokenLogin: (token: string) => request<{ authenticated: boolean; user: User }>('/auth/token-login', {
    method: 'POST',
    body: JSON.stringify({ token }),
  }),

  // Providers
  getProviders: () => request<{ data: Provider[] }>('/providers').then(r => r.data || []),
  getProviderTemplates: () => request<{ data: ProviderTemplate[] }>('/providers/templates').then(r => r.data || []),
  createProvider: (p: { organization_id?: string; name: string; type: string; base_url: string; api_key: string; selected_models?: string[]; metadata?: Record<string, unknown> }) =>
    request<Provider>('/providers', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), ...p }) }),
  updateProvider: (id: string, p: { name?: string; base_url?: string; status?: string; api_key?: string; metadata?: Record<string, unknown> }) =>
    request<Provider>(`/providers/${id}`, { method: 'PUT', body: JSON.stringify(p) }),
  deleteProvider: (id: string) => request<{ status: string }>(`/providers/${id}`, { method: 'DELETE' }),
  discoverProviderModels: (id: string) =>
    request<{ source: string; warning?: string; data: DiscoveredModel[] }>(`/providers/${id}/models/discover`),
  syncProviderModels: (id: string, models?: string[], autoRoute = true) =>
    request<{ source: string; warning?: string; imported: string[]; skipped: string[] }>(`/providers/${id}/models/sync`, {
      method: 'POST',
      body: JSON.stringify({ models, auto_route: autoRoute }),
    }),

  // API Keys
  getAPIKeys: () => request<{ data: APIKey[] }>('/api-keys').then(r => r.data || []),
  createAPIKey: (k: { 
    organization_id?: string; 
    name: string; 
    key_prefix?: string; 
    application_id?: string;
    project_id?: string;
    monthly_budget_usd?: number;
    rpm_limit?: number;
    tpm_limit?: number;
    max_concurrency?: number;
    allowed_models?: string[];
    denied_models?: string[];
  }) =>
    request<APIKey & { raw_key?: string }>('/api-keys', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), ...k }) }),
  updateAPIKey: (id: string, k: {
    name?: string;
    monthly_budget_usd?: number;
    project_id?: string;
    application_id?: string;
    rpm_limit?: number;
    tpm_limit?: number;
    max_concurrency?: number;
    allowed_models?: string[];
    denied_models?: string[];
  }) =>
    request<APIKey>(`/api-keys/${id}`, { method: 'PUT', body: JSON.stringify(k) }),
  revokeAPIKey: (id: string) => request<{ message: string }>(`/api-keys?id=${id}`, { method: 'DELETE' }),

  // Routing Rules
  getRoutingRules: () => request<{ data: RoutingRule[] }>('/routing/rules').then(r => r.data || []),
  createRoutingRule: (r: { organization_id?: string; match_model: string; strategy: string; targets: RouteTarget[] }) =>
    request<RoutingRule>('/routing/rules', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), ...r }) }),
  updateRoutingRule: (id: string, r: { organization_id?: string; name?: string; match_model: string; strategy: string; targets: RouteTarget[]; status?: string }) =>
    request<RoutingRule>(`/routing/rules/${id}`, { method: 'PUT', body: JSON.stringify(r) }),
  deleteRoutingRule: (id: string) => request<{ status: string }>(`/routing/rules/${id}`, { method: 'DELETE' }),

  // Models
  getModels: () => request<{ data: ModelEntity[] }>('/models').then(r => r.data || []),
  createModel: (m: { provider_id: string; provider_model_id: string; display_name: string; context_window?: number; input_price?: number; output_price?: number }) =>
    request<ModelEntity>('/models', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), capabilities: ['chat'], ...m }) }),
  deleteModel: (id: string) => request<{ status: string }>(`/models/${id}`, { method: 'DELETE' }),

  // Guardrails
  getGuardrails: () => request<{ data: GuardrailRule[] }>('/guardrails').then(r => r.data || []),
  createGuardrail: (g: { name: string; category: string; action: string; patterns: string[] }) =>
    request<GuardrailRule>('/guardrails', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), ...g }) }),
  deleteGuardrail: (id: string) => request<{ status: string }>(`/guardrails/${id}`, { method: 'DELETE' }),

  // Webhooks
  getWebhooks: () => request<{ data: WebhookEndpoint[] }>('/webhooks').then(r => r.data || []),
  createWebhook: (w: { name: string; url: string; secret?: string; events?: string[] }) =>
    request<WebhookEndpoint>('/webhooks', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), events: ['*'], ...w }) }),
  deleteWebhook: (id: string) => request<{ status: string }>(`/webhooks/${id}`, { method: 'DELETE' }),
  testWebhook: (w: { url: string; secret?: string }) =>
    request<{ status: string; url: string }>('/webhooks/test', { method: 'POST', body: JSON.stringify(w) }),

  // Budgets
  getBudget: (orgID = getActiveOrgID()) => request<Budget | { data: Budget[] }>(`/budgets?organization_id=${orgID}`),
  setBudget: (b: { organization_id?: string; monthly_limit_usd: number; soft_ratio?: number; status?: string }) =>
    request<Budget>('/budgets', { method: 'PUT', body: JSON.stringify({ organization_id: getActiveOrgID(), ...b }) }),
  deleteBudget: (orgID = getActiveOrgID()) =>
    request<{ status: string }>(`/budgets?organization_id=${orgID}`, { method: 'DELETE' }),

  // Organizations & Members
  getOrganizations: () => request<{ data: Organization[] }>('/organizations').then(r => r.data || []),
  createOrganization: (o: { name: string; slug: string }) =>
    request<Organization>('/organizations', { method: 'POST', body: JSON.stringify(o) }),
  updateOrganization: (id: string, o: { name: string; status?: string }) =>
    request<Organization>(`/organizations/${id}`, { method: 'PUT', body: JSON.stringify(o) }),
  deleteOrganization: (id: string) => request<{ status: string }>(`/organizations/${id}`, { method: 'DELETE' }),
  getOrgMembers: (orgID: string) =>
    request<{ data: OrgMember[] }>(`/organizations/${orgID}/members`).then(r => r.data || []),
  addOrgMember: (orgID: string, m: { email: string; role: string }) =>
    request<{ user_id: string; email: string; organization_id: string; role: string }>(`/organizations/${orgID}/members`, { method: 'POST', body: JSON.stringify(m) }),
  updateOrgMemberRole: (orgID: string, userID: string, role: string) =>
    request<{ user_id: string; organization_id: string; role: string }>(`/organizations/${orgID}/members/${userID}`, { method: 'PUT', body: JSON.stringify({ role }) }),
  removeOrgMember: (orgID: string, userID: string) =>
    request<{ status: string }>(`/organizations/${orgID}/members/${userID}`, { method: 'DELETE' }),

  // Applications
  getApplications: () => request<{ data: Application[] }>('/applications').then(r => r.data || []),
  createApplication: (a: { organization_id?: string; name: string; type?: string; description?: string; monthly_budget_usd?: number }) =>
    request<Application>('/applications', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), ...a }) }),
  updateApplication: (id: string, a: { name: string; type?: string; description?: string; status?: string; monthly_budget_usd?: number }) =>
    request<Application>(`/applications/${id}`, { method: 'PUT', body: JSON.stringify(a) }),
  deleteApplication: (id: string) => request<{ status: string }>(`/applications/${id}`, { method: 'DELETE' }),

  // Prompts
  getPrompts: () => request<{ data: Prompt[] }>('/prompts').then(r => r.data || []),
  createPrompt: (p: { name: string; template: string; variables?: string[]; description?: string }) =>
    request<Prompt>('/prompts', { method: 'POST', body: JSON.stringify(p) }),
  deletePrompt: (id: string) => request<{ status: string }>(`/prompts/${id}`, { method: 'DELETE' }),
  getPromptVersions: (id: string) => request<{ data: PromptVersion[] }>(`/prompts/${id}/versions`).then(r => r.data || []),
  addPromptVersion: (id: string, v: { template: string; variables?: string[] }) =>
    request<PromptVersion>(`/prompts/${id}/versions`, { method: 'POST', body: JSON.stringify(v) }),

  // Projects (team-level attribution)
  getProjects: () => request<{ data: Project[] }>('/projects').then(r => r.data || []),
  createProject: (p: { organization_id?: string; name: string; type?: string; description?: string }) =>
    request<Project>('/projects', { method: 'POST', body: JSON.stringify({ organization_id: getActiveOrgID(), ...p }) }),
  updateProject: (id: string, p: { name: string; type?: string; description?: string; status?: string }) =>
    request<Project>(`/projects/${id}`, { method: 'PUT', body: JSON.stringify(p) }),
  deleteProject: (id: string) => request<{ status: string }>(`/projects/${id}`, { method: 'DELETE' }),
  getProjectUsageBreakdown: () => request<{ data: AppUsageSummary[] }>('/usage/projects?organization_id=*').then(r => r.data || []),
  getProjectMembers: (id: string) => request<{ data: ProjectMember[] }>(`/projects/${id}/members`).then(r => r.data || []),
  addProjectMember: (id: string, m: { user_id: string; role: string }) => request<{ status: string }>(`/projects/${id}/members`, { method: 'POST', body: JSON.stringify(m) }),
  removeProjectMember: (id: string, userID: string) => request<{ status: string }>(`/projects/${id}/members/${userID}`, { method: 'DELETE' }),

  // Audit & Compliance
  getAdminAuditEvents: (limit = 100) =>
    request<{ data: AdminAuditEvent[] }>(`/audit/events?limit=${limit}`).then(r => r.data || []),
  getAuditRequests: (limit = 50, offset = 0, requestID?: string, orgID = getActiveOrgID()) => {
    const q = new URLSearchParams({ organization_id: orgID, limit: String(limit), offset: String(offset) });
    if (requestID && requestID.trim()) q.set('request_id', requestID.trim());
    return request<{ data: RequestAuditLog[] }>(`/audit/requests?${q.toString()}`).then(r => r.data || []);
  },
  getAuditExportURL: (limit = 1000) => `${API_BASE}/audit/export?limit=${limit}`,

  // Usage & Logs
  getUsageSummary: () => request<UsageSummary>('/usage/summary?organization_id=*'),
  getAppUsageBreakdown: () => request<{ data: AppUsageSummary[] }>('/usage/apps?organization_id=*').then(r => r.data || []),
  getUserUsageBreakdown: () => request<{ data: UserUsageSummary[] }>('/usage/users?organization_id=*').then(r => r.data || []),
  getInterceptionSummary: () => request<InterceptionSummary>('/usage/interceptions?organization_id=*'),
  getUsageTimeseries: (days = 14) => {
    const to = new Date().toISOString();
    const from = new Date(Date.now() - days * 86400000).toISOString();
    return request<{ data: TimeseriesPoint[] }>(`/usage/timeseries?organization_id=*&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`).then(r => r.data || []);
  },
  getRequestLogs: (limit = 50) => request<{ data: UsageEvent[] }>(`/usage/requests?limit=${limit}`).then(r => r.data || []),
};

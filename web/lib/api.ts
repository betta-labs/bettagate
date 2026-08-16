const API_BASE = process.env.NEXT_PUBLIC_ADMIN_API || '/api/v1';

export interface User {
  sub: string;
  email: string;
  name: string;
  role: string;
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
  }>;
  credential_hint?: string;
}

export interface APIKey {
  id: string;
  organization_id: string;
  application_id?: string;
  name: string;
  key_prefix: string;
  key_hash?: string;
  masked_key: string;
  monthly_budget_usd?: number;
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
  condition_rules?: Array<{ key: string; operator: 'eq' | 'ne' | 'in' | 'exists'; value?: any }>;
}

export interface RoutingRule {
  id: string;
  organization_id: string;
  name?: string;
  match_model: string;
  strategy: 'explicit' | 'failover';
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

const DEFAULT_ORG_ID = '00000000-0000-0000-0000-000000000001';

export const api = {
  // Auth & SSO
  getMe: () => request<{ user: User }>('/auth/me').then(r => r.user),
  logout: () => request<{ status: string }>('/auth/logout', { method: 'POST' }),
  getSSOProviders: () => request<{ data: Array<{ id: string; name: string }> }>('/auth/providers').then(r => r.data || []),

  // Providers
  getProviders: () => request<{ data: Provider[] }>('/providers').then(r => r.data || []),
  getProviderTemplates: () => request<{ data: ProviderTemplate[] }>('/providers/templates').then(r => r.data || []),
  createProvider: (p: { organization_id?: string; name: string; type: string; base_url: string; api_key: string; selected_models?: string[]; metadata?: Record<string, unknown> }) =>
    request<Provider>('/providers', { method: 'POST', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, ...p }) }),
  updateProvider: (id: string, p: { name?: string; base_url?: string; status?: string; api_key?: string; metadata?: Record<string, unknown> }) =>
    request<Provider>(`/providers/${id}`, { method: 'PUT', body: JSON.stringify(p) }),
  deleteProvider: (id: string) => request<{ status: string }>(`/providers/${id}`, { method: 'DELETE' }),

  // API Keys
  getAPIKeys: () => request<{ data: APIKey[] }>('/api-keys').then(r => r.data || []),
  createAPIKey: (k: { organization_id?: string; name: string; key_prefix?: string; application_id?: string }) =>
    request<APIKey & { raw_key?: string }>('/api-keys', { method: 'POST', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, ...k }) }),
  revokeAPIKey: (id: string) => request<{ message: string }>(`/api-keys?id=${id}`, { method: 'DELETE' }),

  // Routing Rules
  getRoutingRules: () => request<{ data: RoutingRule[] }>('/routing/rules').then(r => r.data || []),
  createRoutingRule: (r: { organization_id?: string; match_model: string; strategy: string; targets: RouteTarget[] }) =>
    request<RoutingRule>('/routing/rules', { method: 'POST', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, ...r }) }),
  deleteRoutingRule: (id: string) => request<{ status: string }>(`/routing/rules/${id}`, { method: 'DELETE' }),

  // Models
  getModels: () => request<{ data: ModelEntity[] }>('/models').then(r => r.data || []),
  createModel: (m: { provider_id: string; provider_model_id: string; display_name: string; context_window?: number; input_price?: number; output_price?: number }) =>
    request<ModelEntity>('/models', { method: 'POST', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, capabilities: ['chat'], ...m }) }),
  deleteModel: (id: string) => request<{ status: string }>(`/models/${id}`, { method: 'DELETE' }),

  // Guardrails
  getGuardrails: () => request<{ data: GuardrailRule[] }>('/guardrails').then(r => r.data || []),
  createGuardrail: (g: { name: string; category: string; action: string; patterns: string[] }) =>
    request<GuardrailRule>('/guardrails', { method: 'POST', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, ...g }) }),
  deleteGuardrail: (id: string) => request<{ status: string }>(`/guardrails/${id}`, { method: 'DELETE' }),

  // Webhooks
  getWebhooks: () => request<{ data: WebhookEndpoint[] }>('/webhooks').then(r => r.data || []),
  createWebhook: (w: { name: string; url: string; secret?: string; events?: string[] }) =>
    request<WebhookEndpoint>('/webhooks', { method: 'POST', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, events: ['*'], ...w }) }),
  deleteWebhook: (id: string) => request<{ status: string }>(`/webhooks/${id}`, { method: 'DELETE' }),
  testWebhook: (w: { url: string; secret?: string }) =>
    request<{ status: string; url: string }>('/webhooks/test', { method: 'POST', body: JSON.stringify(w) }),

  // Budgets
  getBudget: (orgID = DEFAULT_ORG_ID) => request<Budget | { data: Budget[] }>(`/budgets?organization_id=${orgID}`),
  setBudget: (b: { organization_id?: string; monthly_limit_usd: number; soft_ratio?: number; status?: string }) =>
    request<Budget>('/budgets', { method: 'PUT', body: JSON.stringify({ organization_id: DEFAULT_ORG_ID, ...b }) }),
  deleteBudget: (orgID = DEFAULT_ORG_ID) =>
    request<{ status: string }>(`/budgets?organization_id=${orgID}`, { method: 'DELETE' }),

  // Organizations & Applications
  getOrganizations: () => request<{ data: Organization[] }>('/organizations').then(r => r.data || []),
  createOrganization: (o: { name: string; slug: string }) =>
    request<Organization>('/organizations', { method: 'POST', body: JSON.stringify(o) }),
  deleteOrganization: (id: string) => request<{ status: string }>(`/organizations/${id}`, { method: 'DELETE' }),
  getApplications: () => request<{ data: Application[] }>('/applications').then(r => r.data || []),
  createApplication: (a: { name: string; type?: string; description?: string; monthly_budget_usd?: number }) =>
    request<Application>('/applications', { method: 'POST', body: JSON.stringify(a) }),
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
  createProject: (p: { name: string; type?: string; description?: string }) =>
    request<Project>('/projects', { method: 'POST', body: JSON.stringify(p) }),
  deleteProject: (id: string) => request<{ status: string }>(`/projects/${id}`, { method: 'DELETE' }),
  getProjectUsageBreakdown: () => request<{ data: AppUsageSummary[] }>('/usage/projects?organization_id=*').then(r => r.data || []),

  // Usage & Logs
  getUsageSummary: () => request<UsageSummary>('/usage/summary?organization_id=*'),
  getAppUsageBreakdown: () => request<{ data: AppUsageSummary[] }>('/usage/apps?organization_id=*').then(r => r.data || []),
  getUsageTimeseries: (days = 14) => {
    const to = new Date().toISOString();
    const from = new Date(Date.now() - days * 86400000).toISOString();
    return request<{ data: TimeseriesPoint[] }>(`/usage/timeseries?organization_id=*&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`).then(r => r.data || []);
  },
  getRequestLogs: (limit = 50) => request<{ data: UsageEvent[] }>(`/usage/requests?limit=${limit}`).then(r => r.data || []),
};

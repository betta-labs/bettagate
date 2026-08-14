'use client';

import React, { createContext, useContext, useEffect, useState } from 'react';

export type Lang = 'en' | 'zh';

const en = {
  // Nav Sections
  'nav.section.workspace': 'Workspace',
  'nav.section.resources': 'Resources & Routing',
  'nav.section.governance': 'Governance & Audit',
  'nav.section.system': 'System & Admin',
  // Nav
  'nav.overview': 'Overview',
  'nav.organizations': 'Organizations',
  'nav.applications': 'Applications',
  'nav.providers': 'Providers',
  'nav.apiKeys': 'API Keys',
  'nav.routing': 'Routing Rules',
  'nav.models': 'Models',
  'nav.guardrails': 'Guardrails',
  'nav.webhooks': 'Webhooks',
  'nav.budgets': 'Budgets',
  'nav.prompts': 'Prompts',
  'nav.projects': 'Projects',
  'nav.usage': 'Usage & Audit',
  // Onboarding
  'overview.onboarding.title': 'Quickstart Onboarding Guide',
  'overview.onboarding.subtitle': 'Follow these 3 steps to configure and start proxying LLM requests',
  'overview.onboarding.step1Title': '1. Configure Provider',
  'overview.onboarding.step1Desc': 'Add OpenAI, Anthropic, Gemini, or custom OpenAI-compatible provider credentials.',
  'overview.onboarding.step2Title': '2. Create API Key',
  'overview.onboarding.step2Desc': 'Generate a BettaGate API key with RPM/TPM and monthly budget quotas.',
  'overview.onboarding.step3Title': '3. Proxy Requests',
  'overview.onboarding.step3Desc': 'Point your OpenAI SDK base_url to http://localhost:8080/v1 and start sending requests.',
  // Common
  'common.save': 'Save',
  'common.create': 'Create',
  'common.delete': 'Delete',
  'common.cancel': 'Cancel',
  'common.refresh': 'Refresh',
  'common.loading': 'Loading…',
  'common.close': 'Close',
  'common.name': 'Name',
  'common.status': 'Status',
  'common.actions': 'Actions',
  'common.optional': '(optional)',
  'common.error': 'Error',
  'common.description': 'Description',
  'common.saved': 'Saved successfully',
  'common.deleted': 'Deleted',
  'common.deleteFailed': 'Delete failed',
  'layout.gatewayHealthy': 'Gateway Healthy',
  'layout.gatewayUnreachable': 'Gateway Unreachable',
  // Login
  'login.title': 'Sign in to BettaGate',
  'login.subtitle': 'Enterprise AI Gateway console',
  'login.sso': 'Continue with SSO',
  'login.mock': 'Continue with mock login (dev)',
  'login.console': 'BettaGate Console',
  'login.github': 'Continue with GitHub',
  'login.google': 'Continue with Google',
  'login.loading': 'Loading SSO Providers...',
  'login.protected': 'Protected by AES-256 & EdDSA JWT Sessions',
  'login.email': 'Email',
  'login.password': 'Password',
  // Overview
  'overview.title': 'Dashboard Overview',
  'overview.subtitle': 'Real-time infrastructure health, token consumption, and routing telemetry',
  'overview.totalRequests': 'Total Requests',
  'overview.activeProviders': 'Active Providers',
  'overview.tokens': 'Token Consumption',
  'overview.estCost': 'Est. Cost (USD)',
  'overview.trends': 'Usage Trends (14d)',
  'overview.noData': 'No usage data yet.',
  'overview.recent': 'Recent Audit Telemetry',
  'overview.latestEvents': 'Latest 10 Events',
  'overview.totalCost': 'Cost',
  'overview.errorRate': 'Error Rate',
  'overview.playground.title': 'Live Playground & Test Runner',
  'overview.playground.subtitle': 'Pick an API key and model, then send a test request to verify routing and gateway response without touching a terminal.',
  'overview.playground.selectKey': 'Test API Key',
  'overview.playground.selectModel': 'Target Model',
  'overview.playground.promptLabel': 'Prompt Message',
  'overview.playground.promptPlaceholder': 'Hello, please introduce the core strengths of the BettaGate gateway.',
  'overview.playground.sending': 'Sending…',
  'overview.playground.run': 'Send Request',
  'overview.playground.outputPlaceholder': '// Click "Send Request" to run a live test...\n// Success or failure response will appear here',
  // Models
  'models.form.modelIdHint': 'Provider Model ID * (auto-fills Display Name / Price / Context)',
  'models.form.customOption': '-- Custom Model ID --',
  'models.form.customPlaceholder': 'Custom Model ID',
  'models.title': 'Model Catalog',
  'models.subtitle': 'Register upstream models with capabilities and token pricing.',
  'models.provider': 'Provider',
  'models.register': 'Register Model',
  'models.registerTitle': 'Register Upstream Model',
  'models.registerFailed': 'Failed to register model',
  'models.noProviders': 'No providers available — add a provider first.',
  'models.fillRequired': 'Please fill in all required fields',
  'models.displayName': 'Display Name',
  'models.contextWindow': 'Context Window',
  'models.inputPrice': 'Input Price ($/1M)',
  'models.outputPrice': 'Output Price ($/1M)',
  'models.deleteConfirm': 'Delete model',
  'models.emptyTitle': 'No models registered',
  'models.emptyDesc': 'Register your first upstream model to enable routing.',
  'models.goProviders': 'Go to Providers',
  // Routing
  'routing.form.matchAliasHint': 'Match Model Alias * (quick-select from dropdown / custom)',
  'routing.form.customPlaceholder': 'Custom model identifier',
  // Budgets
  'budgets.title': 'Budget Quotas',
  'budgets.subtitle': 'Monthly financial guardrail: soft warning header at 80%, hard block at 100%.',
  'budgets.currentSpend': 'Current Month Spend',
  'budgets.noBudget': 'No budget configured — requests are never blocked.',
  'budgets.config': 'Budget Configuration',
  'budgets.monthlyLimit': 'Monthly Limit (USD)',
  'budgets.softRatio': 'Soft Warning Ratio (0–1)',
  'budgets.save': 'Save Budget',
  'budgets.remove': 'Remove',
  'budgets.saved': 'Budget saved',
  'budgets.removed': 'Budget removed',
  'budgets.org': 'Organization',
  // Providers
  'providers.title': 'Providers',
  'providers.subtitle': 'Upstream model providers with encrypted credentials.',
  'providers.add': 'Add Provider',
  'providers.type': 'Type',
  'providers.baseUrl': 'Base URL',
  'providers.apiKey': 'API Key',
  'providers.credentialsEncrypted': 'Credentials are encrypted at rest.',
  'providers.deleteConfirm': 'Delete provider',
  'providers.col.name': 'Name',
  'providers.col.type': 'Type',
  'providers.col.baseUrl': 'Base URL',
  'providers.col.keyStatus': 'Key Status',
  'providers.col.status': 'Status',
  'providers.empty.title': 'No providers configured',
  'providers.empty.desc': 'Add an upstream provider to start routing requests.',
  'providers.error.nameRequired': 'Provider name is required',
  'providers.error.keyRequired': 'API key is required',
  'providers.error.saveFailed': 'Failed to save provider',
  'providers.form.name': 'Name',
  'providers.form.type': 'Type',
  'providers.form.baseUrl': 'Base URL',
  'providers.form.apiKey': 'API Key',
  // Usage
  'usage.title': 'Usage Telemetry & Audit Logs',
  'usage.subtitle': 'Enterprise request logging, token accounting, and privacy-first non-prompt auditing',
  'usage.costByApp': 'Cost by Application (30d)',
  'usage.noAppAttribution': 'No app attribution yet — bind API keys to applications to see per-app costs.',
  'usage.requests': 'Requests',
  'usage.tokens': 'Tokens',
  'usage.cost': 'Cost (USD)',
  'usage.logsTitle': 'Request Stream Audit Logs',
  'usage.noLogs': 'No request logs recorded yet.',
  'usage.requestId': 'Request ID',
  'usage.time': 'Time',
  'usage.model': 'Model',
  'usage.tokensInOut': 'Input / Output Tokens',
  'usage.latency': 'Latency',
  'usage.metricRequests': 'Total Requests',
  'usage.metricPromptTokens': 'Prompt Tokens',
  'usage.metricCompletionTokens': 'Completion Tokens',
  'usage.metricCost': 'Total Cost (USD)',
  'usage.unattributed': 'Unattributed',
  'usage.privacyNote': 'No raw prompts or completions stored by default',
  'usage.noLogsDesc': 'No request logs recorded yet. Send a request to see audit telemetry.',
  // Prompts
  'prompts.title': 'Prompt Templates',
  'prompts.subtitle': 'Versioned templates with {{variable}} placeholders. Send X-BettaGate-Prompt-ID to inject.',
  'prompts.create': 'Create Prompt',
  'prompts.variables': 'Variables (comma separated)',
  'prompts.versions': 'Versions',
  'prompts.newVersion': 'New version template',
  'prompts.saveVersion': '+ Save New Version',
  'prompts.deleteConfirm': 'Delete prompt',
};

const zh: Record<string, string> = {
  // Nav Sections
  'nav.section.workspace': '工作空间',
  'nav.section.resources': '资源与路由',
  'nav.section.governance': '治理与审计',
  'nav.section.system': '系统管理',
  // Nav
  'nav.overview': '总览',
  'nav.organizations': '机构',
  'nav.applications': '应用',
  'nav.providers': 'AI 厂商 (Provider)',
  'nav.apiKeys': 'API 密钥',
  'nav.routing': '路由规则',
  'nav.models': '模型目录',
  'nav.guardrails': '安全护栏',
  'nav.webhooks': 'Webhooks 告警',
  'nav.budgets': '预算',
  'nav.prompts': '提示词模板',
  'nav.projects': '项目',
  'nav.usage': '用量与审计',
  // Onboarding
  'overview.onboarding.title': '新手快速上手指引',
  'overview.onboarding.subtitle': '只需 3 步，轻松完成 AI 厂商配置与网关代理调用',
  'overview.onboarding.step1Title': '1. 配置 AI 厂商',
  'overview.onboarding.step1Desc': '添加 OpenAI, Anthropic, Gemini 或任意 OpenAI 兼容厂商凭证。',
  'overview.onboarding.step2Title': '2. 创建网关 API Key',
  'overview.onboarding.step2Desc': '生成带有并发限流与月度预算阻断防护的 BettaGate 密钥。',
  'overview.onboarding.step3Title': '3. 开始代理请求',
  'overview.onboarding.step3Desc': '将 OpenAI SDK base_url 改为 http://localhost:8080/v1 即可使用。',
  // Common
  'common.save': '保存',
  'common.create': '创建',
  'common.delete': '删除',
  'common.cancel': '取消',
  'common.refresh': '刷新',
  'common.loading': '加载中…',
  'common.close': '关闭',
  'common.name': '名称',
  'common.status': '状态',
  'common.actions': '操作',
  'common.optional': '（可选）',
  'common.error': '错误',
  'common.description': '描述',
  'common.saved': '已保存',
  'common.deleted': '已删除',
  'common.deleteFailed': '删除失败',
  'layout.gatewayHealthy': '网关健康',
  'layout.gatewayUnreachable': '网关不可达',
  // Login
  'login.title': '登录 BettaGate',
  'login.subtitle': '企业 AI 网关控制台',
  'login.sso': '使用 SSO 登录',
  'login.mock': '使用 mock 登录（开发）',
  'login.console': 'BettaGate 控制台',
  'login.github': '使用 GitHub 继续',
  'login.google': '使用 Google 继续',
  'login.loading': '加载 SSO Provider...',
  'login.protected': '由 AES-256 与 EdDSA JWT 会话保护',
  'login.email': '邮箱',
  'login.password': '密码',
  // Overview
  'overview.title': '总览',
  'overview.subtitle': '基础设施健康、Token 消耗与路由遥测',
  'overview.totalRequests': '总请求数',
  'overview.activeProviders': '活跃 Provider',
  'overview.tokens': 'Token 消耗',
  'overview.estCost': '预估成本 (USD)',
  'overview.trends': '用量趋势 (14 天)',
  'overview.noData': '暂无用量数据。',
  'overview.recent': '最近审计遥测',
  'overview.latestEvents': '最近 10 条事件',
  'overview.totalCost': '成本',
  'overview.errorRate': '错误率',
  'overview.playground.title': '在线 API 极简测试器 (Live Playground & Test Runner)',
  'overview.playground.subtitle': '无需打开终端复制 cURL，在控制台直接选择 Key 与 Model 即可发送测试请求验证路由与网关响应：',
  'overview.playground.selectKey': '选择测试 API Key',
  'overview.playground.selectModel': '测试目标模型 (Model)',
  'overview.playground.promptLabel': 'Prompt 消息内容',
  'overview.playground.promptPlaceholder': '你好，请介绍一下 BettaGate 网关的核心优势。',
  'overview.playground.sending': '请求中 (Sending...)',
  'overview.playground.run': '运行测试调用 (Send Request)',
  'overview.playground.outputPlaceholder': '// 点击左侧“运行测试调用”开始测试...\n// 成功或失败响应结果将在此处实时显示',
  // Models
  'models.form.modelIdHint': 'Provider Model ID * (选择模型自动填入 Display Name / 价格 / Context)',
  'models.form.customOption': '-- 自定义 Model ID --',
  'models.form.customPlaceholder': '自定义 Model ID',
  'models.title': '模型目录',
  'models.subtitle': '注册上游模型及其能力与 Token 价格。',
  'models.provider': 'Provider',
  'models.register': '注册模型',
  'models.registerTitle': '注册上游模型',
  'models.registerFailed': '模型注册失败',
  'models.noProviders': '暂无可用 Provider — 请先添加 Provider。',
  'models.fillRequired': '请填写所有必填项',
  'models.displayName': '显示名称',
  'models.contextWindow': '上下文窗口',
  'models.inputPrice': '输入价格 ($/1M)',
  'models.outputPrice': '输出价格 ($/1M)',
  'models.deleteConfirm': '删除模型',
  'models.emptyTitle': '暂无注册模型',
  'models.emptyDesc': '注册第一个上游模型以启用路由。',
  'models.goProviders': '前往 Provider 页面',
  // Routing
  'routing.form.matchAliasHint': 'Match Model Alias * (下拉快速选择 / 可自定义)',
  'routing.form.customPlaceholder': '自定义模型标识',
  // Budgets
  'budgets.title': '预算配额',
  'budgets.subtitle': '月度财务护栏：达到 80% 发软警告头，达到 100% 硬拦截。',
  'budgets.currentSpend': '当月消费',
  'budgets.noBudget': '未配置预算 — 请求不会被拦截。',
  'budgets.config': '预算配置',
  'budgets.monthlyLimit': '月度限额 (USD)',
  'budgets.softRatio': '软警告比例 (0–1)',
  'budgets.save': '保存预算',
  'budgets.remove': '移除',
  'budgets.saved': '预算已保存',
  'budgets.removed': '预算已移除',
  'budgets.org': '组织',
  // Providers
  'providers.title': 'Provider',
  'providers.subtitle': '上游模型服务商，凭证加密存储。',
  'providers.add': '添加 Provider',
  'providers.type': '类型',
  'providers.baseUrl': 'Base URL',
  'providers.apiKey': 'API Key',
  'providers.credentialsEncrypted': '凭证已加密存储。',
  'providers.deleteConfirm': '删除 Provider',
  'providers.col.name': '名称',
  'providers.col.type': '类型',
  'providers.col.baseUrl': 'Base URL',
  'providers.col.keyStatus': '密钥状态',
  'providers.col.status': '状态',
  'providers.empty.title': '尚未配置 Provider',
  'providers.empty.desc': '添加上游 Provider 以开始路由请求。',
  'providers.error.nameRequired': '请填写 Provider 名称',
  'providers.error.keyRequired': '请填写 API Key',
  'providers.error.saveFailed': 'Provider 保存失败',
  'providers.form.name': '名称',
  'providers.form.type': '类型',
  'providers.form.baseUrl': 'Base URL',
  'providers.form.apiKey': 'API Key',
  // Usage
  'usage.title': '用量遥测与审计日志',
  'usage.subtitle': '企业请求日志、Token 计量与隐私优先的审计',
  'usage.costByApp': '按应用成本（30 天）',
  'usage.noAppAttribution': '暂无应用归因 — 将 API Key 绑定到应用以查看按应用成本。',
  'usage.requests': '请求数',
  'usage.tokens': 'Token',
  'usage.cost': '成本 (USD)',
  'usage.logsTitle': '请求流审计日志',
  'usage.noLogs': '暂无请求日志。',
  'usage.requestId': '请求 ID',
  'usage.time': '时间',
  'usage.model': '模型',
  'usage.tokensInOut': '输入 / 输出 Token',
  'usage.latency': '延迟',
  'usage.metricRequests': '总请求数',
  'usage.metricPromptTokens': 'Prompt Token',
  'usage.metricCompletionTokens': 'Completion Token',
  'usage.metricCost': '总成本 (USD)',
  'usage.unattributed': '未归因',
  'usage.privacyNote': '默认不存储原始 Prompt 与补全内容',
  'usage.noLogsDesc': '暂无请求日志。发送请求后即可看到审计遥测。',
  // Prompts
  'prompts.title': '提示词模板',
  'prompts.subtitle': '带 {{variable}} 占位符的版本化模板。发送 X-BettaGate-Prompt-ID 头注入。',
  'prompts.create': '创建提示词',
  'prompts.variables': '变量（逗号分隔）',
  'prompts.versions': '版本',
  'prompts.newVersion': '新版本模板',
  'prompts.saveVersion': '+ 保存新版本',
  'prompts.deleteConfirm': '删除提示词',
};

const dictionaries: Record<Lang, Record<string, string>> = { en, zh };

interface I18nValue {
  lang: Lang;
  setLang: (l: Lang) => void;
  t: (key: string) => string;
}

const I18nContext = createContext<I18nValue>({
  lang: 'en',
  setLang: () => {},
  t: (k) => en[k] ?? k,
});

export function I18nProvider({ children }: { children: React.ReactNode }) {
  const [lang, setLangState] = useState<Lang>('en');

  useEffect(() => {
    let detected: Lang = 'en';
    try {
      const saved = localStorage.getItem('bettagate_lang') as Lang | null;
      if (saved === 'en' || saved === 'zh') {
        setLangState(saved);
        return;
      }
      if (typeof navigator !== 'undefined' && navigator.language?.toLowerCase().startsWith('zh')) {
        detected = 'zh';
      }
    } catch {}
    setLangState(detected);
  }, []);

  const setLang = (l: Lang) => {
    setLangState(l);
    try {
      localStorage.setItem('bettagate_lang', l);
    } catch {}
  };

  const t = (key: string) => dictionaries[lang][key] ?? en[key] ?? key;
  return <I18nContext.Provider value={{ lang, setLang, t }}>{children}</I18nContext.Provider>;
}

export const useI18n = () => useContext(I18nContext);

export function LanguageSwitcher() {
  const { lang, setLang } = useI18n();
  return (
    <button
      onClick={() => setLang(lang === 'en' ? 'zh' : 'en')}
      style={{
        background: 'var(--surface-sunken)',
        border: '1px solid var(--border)',
        color: 'var(--muted-foreground)',
        borderRadius: '6px',
        padding: '0.35rem 0.6rem',
        fontSize: '0.75rem',
        cursor: 'pointer',
      }}
    >
      {lang === 'en' ? '中文' : 'EN'}
    </button>
  );
}

'use client';

import React, { useEffect, useState } from 'react';
import { api, Provider, APIKey, Application, UsageSummary, UsageEvent, TimeseriesPoint, ModelEntity } from '../lib/api';
import { Server, KeyRound, Zap, RefreshCw, PlayCircle, LayoutGrid, Check } from 'lucide-react';
import { useI18n } from '../lib/i18n';
import { useToast } from '../components/ui';
import { PageHeader } from '../components/ui/PageHeader';
import { Panel, Metric } from '../components/gateway';

export default function OverviewPage() {
  const { t } = useI18n();
  const toast = useToast();
  const [summary, setSummary] = useState<UsageSummary | null>(null);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [models, setModels] = useState<ModelEntity[]>([]);
  const [recentEvents, setRecentEvents] = useState<UsageEvent[]>([]);
  const [timeseries, setTimeseries] = useState<TimeseriesPoint[]>([]);
  const [apiKeys, setApiKeys] = useState<APIKey[]>([]);
  const [applications, setApplications] = useState<Application[]>([]);
  const [loading, setLoading] = useState(true);

  // Live Test State
  const [testApiKey, setTestApiKey] = useState('');
  const [testModel, setTestModel] = useState('');
  const [testPrompt, setTestPrompt] = useState(t('overview.playground.promptPlaceholder'));
  const [testRunning, setTestRunning] = useState(false);
  const [testStatus, setTestStatus] = useState('');
  const [testLatency, setTestLatency] = useState(0);
  const [testOutput, setTestOutput] = useState('');

  const loadData = async (isManual = false) => {
    if (isManual) setLoading(true);
    try {
      const [sumRes, provRes, logsRes, tsRes, keysRes, modelsRes, appsRes] = await Promise.all([
        api.getUsageSummary().catch(() => null),
        api.getProviders().catch(() => []),
        api.getRequestLogs(10).catch(() => []),
        api.getUsageTimeseries(14).catch(() => []),
        api.getAPIKeys().catch(() => []),
        api.getModels().catch(() => []),
        api.getApplications().catch(() => []),
      ]);
      setSummary(sumRes);
      setProviders(provRes);
      setRecentEvents(logsRes);
      setTimeseries(tsRes);
      setApiKeys(keysRes);
      setModels(modelsRes);
      setApplications(appsRes);
      if (!testApiKey) {
        const withRaw = keysRes.find((k) => k.raw_key);
        if (withRaw?.raw_key) setTestApiKey(withRaw.raw_key);
      }
      if (modelsRes.length > 0 && !testModel) {
        setTestModel(modelsRes[0].provider_model_id || '');
      }
      if (isManual && toast?.success) {
        toast.success('Data refreshed');
      }
    } catch (err) {
      console.error(err);
      if (toast?.error) {
        toast.error('Failed to load data');
      }
    } finally {
      if (isManual) setLoading(false);
    }
  };

  const handleRunLiveTest = async () => {
    setTestRunning(true);
    setTestStatus('SENDING...');
    setTestOutput('');
    const startTime = Date.now();
    try {
      const headers: Record<string, string> = {
        'Content-Type': 'application/json',
      };
      if (testApiKey) {
        headers['Authorization'] = `Bearer ${testApiKey}`;
      }
      const res = await fetch('/v1/chat/completions', {
        method: 'POST',
        headers,
        body: JSON.stringify({
          model: testModel,
          messages: [{ role: 'user', content: testPrompt }],
        }),
      });
      const elapsed = Date.now() - startTime;
      setTestLatency(elapsed);
      setTestStatus(`${res.status} ${res.statusText}`);
      const ct = res.headers.get('content-type') || '';
      const body = ct.includes('application/json') ? await res.json() : await res.text();
      setTestOutput(typeof body === 'string' ? body : JSON.stringify(body, null, 2));
    } catch (err: any) {
      const elapsed = Date.now() - startTime;
      setTestLatency(elapsed);
      setTestStatus('NETWORK ERROR');
      setTestOutput(err.message || String(err));
    } finally {
      setTestRunning(false);
      loadData();
    }
  };

  useEffect(() => {
    loadData(true);
    const timer = setInterval(() => loadData(false), 10000);
    return () => clearInterval(timer);
  }, []);

  const totalRequests = summary?.total_requests || 0;
  const totalTokens = summary?.total_tokens || 0;
  const totalCost = summary?.total_cost || 0;
  const activeProvidersCount = providers.filter((p) => p.status === 'active').length;
  const usableKeys = apiKeys.filter((k) => k.raw_key);

  return (
    <div>
      <PageHeader
        title={t('overview.title')}
        subtitle={t('overview.subtitle')}
        action={
        <button onClick={() => loadData(true)} className="btn btn-secondary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
          <RefreshCw style={{ width: '14px', height: '14px', animation: loading ? 'spin 1s linear infinite' : 'none' }} />
          {t('common.refresh')}
        </button>
        }
      />

      {/* Quickstart Onboarding Guide Banner */}
      <div className="panel" style={{ marginBottom: '1.5rem', padding: '1.25rem', borderLeft: '4px solid var(--accent)' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.85rem' }}>
          <div>
            <h3 style={{ fontSize: '1rem', fontWeight: 700, color: 'var(--foreground)' }}>{t('overview.onboarding.title')}</h3>
            <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)', marginTop: '0.15rem' }}>{t('overview.onboarding.subtitle')}</p>
          </div>
          <span className="badge badge-active" style={{ fontSize: '0.7rem' }}>{t('overview.productionReady')}</span>
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))', gap: '0.85rem' }}>
          {[
            {
              key: '1',
              href: '/providers',
              icon: Server,
              done: providers.length > 0,
              title: t('overview.onboarding.step1Title'),
              desc: t('overview.onboarding.step1Desc'),
            },
            {
              key: '2',
              href: '/applications',
              icon: LayoutGrid,
              done: applications.length > 0,
              title: t('overview.onboarding.step2Title'),
              desc: t('overview.onboarding.step2Desc'),
            },
            {
              key: '3',
              href: '/api-keys',
              icon: KeyRound,
              done: apiKeys.length > 0,
              title: t('overview.onboarding.step3Title'),
              desc: t('overview.onboarding.step3Desc'),
            },
            {
              key: '4',
              href: '/usage',
              icon: Zap,
              done: (summary?.total_requests || 0) > 0,
              title: t('overview.onboarding.step4Title'),
              desc: t('overview.onboarding.step4Desc'),
            },
          ].map((step) => (
            <a key={step.key} href={step.href} style={{ textDecoration: 'none', color: 'inherit' }}>
              <div
                style={{
                  padding: '0.85rem',
                  borderRadius: 'var(--radius)',
                  transition: 'all 0.12s ease',
                  cursor: 'pointer',
                  border: `1px solid ${step.done ? 'var(--success)' : 'var(--border)'}`,
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.3rem' }}>
                  <span
                    style={{
                      width: 20,
                      height: 20,
                      borderRadius: '50%',
                      display: 'inline-flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: '0.7rem',
                      fontWeight: 700,
                      background: step.done ? 'var(--success-surface)' : 'var(--surface-sunken)',
                      color: step.done ? 'var(--success)' : 'var(--muted-foreground)',
                      flexShrink: 0,
                    }}
                  >
                    {step.done ? (
                      <Check style={{ width: 12, height: 12 }} />
                    ) : (
                      step.key
                    )}
                  </span>
                  <step.icon style={{ width: 16, height: 16, color: 'var(--muted-foreground)', flexShrink: 0 }} />
                  <h4 style={{ fontSize: '0.85rem', fontWeight: 600 }}>{step.title}</h4>
                </div>
                <p style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)', lineHeight: 1.35, marginLeft: '1.55rem' }}>
                  {step.desc}
                </p>
              </div>
            </a>
          ))}
        </div>
      </div>

      {/* Live Playground / API Tester */}
      <div className="panel" style={{ marginBottom: '1.5rem', padding: '1.5rem' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
          <div>
            <h3 style={{ fontSize: '1.05rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '0.5rem', color: 'var(--foreground)' }}>
              <PlayCircle style={{ color: 'var(--accent)', width: '20px', height: '20px' }} />
              <span>{t('overview.playground.title')}</span>
            </h3>
            <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)', marginTop: '0.2rem' }}>
              {t('overview.playground.subtitle')}
            </p>
          </div>
          <span className="badge badge-active">{t('overview.liveInteractive')}</span>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.25rem' }}>
          {/* Left Column: Form Controls */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: '0.85rem' }}>
            <div>
              <label className="form-label">{t('overview.playground.selectKey')}</label>
              {usableKeys.length > 0 ? (
                <select className="form-select" value={testApiKey} onChange={(e) => setTestApiKey(e.target.value)}>
                  {usableKeys.map((k) => (
                    <option key={k.id} value={k.raw_key}>
                      {k.name} ({k.key_prefix}...)
                    </option>
                  ))}
                </select>
              ) : (
                <input
                  className="form-input"
                  placeholder="sk-betta-live-..."
                  value={testApiKey}
                  onChange={(e) => setTestApiKey(e.target.value)}
                />
              )}
            </div>

            <div>
              <label className="form-label">{t('overview.playground.selectModel')}</label>
              <select className="form-select" value={testModel} onChange={(e) => setTestModel(e.target.value)}>
                {models.map(m => (
                  <option key={m.id} value={m.provider_model_id}>
                    {m.display_name || m.provider_model_id}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="form-label">{t('overview.playground.promptLabel')}</label>
              <textarea
                className="form-input"
                rows={3}
                value={testPrompt}
                onChange={(e) => setTestPrompt(e.target.value)}
                placeholder={t('overview.playground.promptPlaceholder')}
              />
            </div>

            <button
              onClick={handleRunLiveTest}
              disabled={testRunning}
              className="btn btn-primary"
              style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: '0.5rem', padding: '0.65rem' }}
            >
              <Zap style={{ width: '16px', height: '16px' }} />
              <span>{testRunning ? t('overview.playground.sending') : t('overview.playground.run')}</span>
            </button>
          </div>

          {/* Right Column: Output Window */}
          <div className="well" style={{ padding: '1rem', background: 'var(--terminal)', borderColor: 'var(--border-strong)', display: 'flex', flexDirection: 'column' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.5rem', borderBottom: '1px solid var(--border)', paddingBottom: '0.4rem' }}>
              <span style={{ fontSize: '0.75rem', fontFamily: 'var(--font-mono)', color: 'var(--muted-foreground)' }}>
                {t('overview.responseStatus')}: {testStatus || 'READY'}
              </span>
              {testLatency > 0 && <span style={{ fontSize: '0.75rem', color: 'var(--success)', fontWeight: 600 }}>{testLatency} ms</span>}
            </div>
            <pre style={{ flex: 1, fontSize: '0.8rem', color: 'var(--terminal-foreground)', fontFamily: 'var(--font-mono)', whiteSpace: 'pre-wrap', overflowY: 'auto', margin: 0 }}>
              {testOutput || t('overview.playground.outputPlaceholder')}
            </pre>
          </div>
        </div>
      </div>

      {/* Metric Cards Grid — one panel, divide-x */}
      <Panel style={{ padding: 0, marginBottom: '1.5rem' }}>
        <div className="metric-grid">
          <div style={{ padding: '1.1rem 1.25rem' }}>
            <Metric label={t('overview.totalRequests')} value={totalRequests.toLocaleString()} />
          </div>
          <div style={{ padding: '1.1rem 1.25rem' }}>
            <Metric label={t('overview.activeProviders')} value={activeProvidersCount} footnote={`/ ${providers.length}`} />
          </div>
          <div style={{ padding: '1.1rem 1.25rem' }}>
            <Metric label={t('overview.tokens')} value={`${(totalTokens / 1000).toFixed(1)}k`} footnote={`${(summary?.total_prompt_tokens || 0).toLocaleString()} prompt`} />
          </div>
          <div style={{ padding: '1.1rem 1.25rem' }}>
            <Metric label={t('overview.estCost')} value={`$${totalCost.toFixed(4)}`} />
          </div>
        </div>
      </Panel>

      {/* Middle Section: Providers Health Board & Recent Request Stream */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.5rem' }}>
        {/* Provider Status Board */}
        <div className="panel">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.25rem' }}>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('overview.upstreamStatus')}</h3>
            <span style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)' }}>{t('overview.circuitBreaker')}</span>
          </div>
          {providers.length === 0 ? (
            <p style={{ color: 'var(--muted-foreground)', fontSize: '0.875rem', textAlign: 'center', padding: '2rem 0' }}>
              {t('overview.noProviders')}
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
              {providers.map((p) => (
                <div
                  key={p.id}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    padding: '0.75rem 1rem',
                    borderRadius: 'var(--radius)',
                    background: 'var(--surface-sunken)',
                    border: '1px solid var(--border)',
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
                    <span className={`badge badge-${p.type}`}>{p.type}</span>
                    <div>
                      <h4 style={{ fontSize: '0.9rem', fontWeight: 600 }}>{p.name}</h4>
                      <p style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)', fontFamily: 'var(--font-mono)' }}>{p.base_url}</p>
                    </div>
                  </div>
                  <span className={`badge badge-${p.status}`}>{p.status}</span>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Usage Trends */}
        <div className="panel" style={{ marginBottom: '1.5rem' }}>
          <div style={{ padding: '1.25rem 1.5rem', borderBottom: '1px solid var(--border)' }}>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('overview.trends')}</h3>
          </div>
          {timeseries.length === 0 ? (
            <p style={{ color: 'var(--muted-foreground)', padding: '2rem', textAlign: 'center' }}>{t('overview.noData')}</p>
          ) : (
            <div style={{ padding: '1.25rem 1.5rem' }}>
              <div style={{ display: 'flex', alignItems: 'flex-end', gap: '4px', height: '140px' }}>
                {timeseries.map((p) => {
                  const maxReq = Math.max(...timeseries.map((x) => x.requests), 1);
                  const h = Math.max(4, (p.requests / maxReq) * 130);
                  const errRate = p.requests > 0 ? (p.errors / p.requests) * 100 : 0;
                  return (
                    <div key={p.day} style={{ flex: 1, textAlign: 'center' }} title={`${new Date(p.day).toLocaleDateString()}: ${p.requests} req, $${p.cost.toFixed(2)}, ${errRate.toFixed(0)}% errors`}>
                      <div style={{ height: `${h}px`, borderRadius: '4px 4px 0 0', background: errRate > 5 ? 'var(--danger)' : 'var(--accent)' }} />
                    </div>
                  );
                })}
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: '0.5rem' }}>
                <span style={{ fontSize: '0.7rem', color: 'var(--muted-foreground)' }}>{new Date(timeseries[0].day).toLocaleDateString()}</span>
                <span style={{ fontSize: '0.7rem', color: 'var(--muted-foreground)' }}>{new Date(timeseries[timeseries.length - 1].day).toLocaleDateString()}</span>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '1rem', marginTop: '1rem' }}>
                <div>
                  <p style={{ fontSize: '0.7rem', color: 'var(--muted-foreground)' }}>{t('overview.totalRequests')}</p>
                  <p style={{ fontWeight: 700 }}>{timeseries.reduce((s, p) => s + p.requests, 0).toLocaleString()}</p>
                </div>
                <div>
                  <p style={{ fontSize: '0.7rem', color: 'var(--muted-foreground)' }}>{t('overview.totalCost')}</p>
                  <p style={{ fontWeight: 700 }}>${timeseries.reduce((s, p) => s + p.cost, 0).toFixed(2)}</p>
                </div>
                <div>
                  <p style={{ fontSize: '0.7rem', color: 'var(--muted-foreground)' }}>{t('overview.errorRate')}</p>
                  <p style={{ fontWeight: 700, color: 'var(--danger)' }}>
                    {(() => {
                      const r = timeseries.reduce((s, p) => s + p.requests, 0);
                      const e = timeseries.reduce((s, p) => s + p.errors, 0);
                      return r ? `${((e / r) * 100).toFixed(1)}%` : '0%';
                    })()}
                  </p>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* Live Request Log Stream */}
        <div className="panel">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.25rem' }}>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('overview.recent')}</h3>
            <span style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)' }}>{t('overview.latestEvents')}</span>
          </div>
          {recentEvents.length === 0 ? (
            <p style={{ color: 'var(--muted-foreground)', fontSize: '0.875rem', textAlign: 'center', padding: '2rem 0' }}>
              {t('overview.noEvents')} <code>:8080/v1/chat/completions</code>.
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem' }}>
              {recentEvents.map((evt) => (
                <div
                  key={evt.id}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    padding: '0.65rem 0.85rem',
                    borderRadius: 'var(--radius)',
                    background: 'var(--surface-sunken)',
                    fontSize: '0.8rem',
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    <span className={`badge ${evt.status === 'success' ? 'badge-active' : 'badge-unhealthy'}`}>
                      {evt.status}
                    </span>
                    <span style={{ fontFamily: 'var(--font-mono)', color: 'var(--muted-foreground)' }}>{evt.request_id?.slice(0, 12)}...</span>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '1rem', color: 'var(--muted-foreground)' }}>
                    <span>{evt.total_tokens} tokens</span>
                    {evt.latency_ms && <span>{evt.latency_ms}ms</span>}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

'use client';

import React, { useEffect, useState } from 'react';
import { api, Provider, UsageSummary, UsageEvent, TimeseriesPoint } from '../lib/api';
import { Activity, Server, KeyRound, DollarSign, ArrowUpRight, Zap, RefreshCw } from 'lucide-react';
import { useI18n } from '../lib/i18n';

export default function OverviewPage() {
  const { t } = useI18n();
  const [summary, setSummary] = useState<UsageSummary | null>(null);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [recentEvents, setRecentEvents] = useState<UsageEvent[]>([]);
  const [timeseries, setTimeseries] = useState<TimeseriesPoint[]>([]);
  const [loading, setLoading] = useState(true);

  const loadData = async () => {
    setLoading(true);
    try {
      const [sumRes, provRes, logsRes, tsRes] = await Promise.all([
        api.getUsageSummary().catch(() => null),
        api.getProviders().catch(() => []),
        api.getRequestLogs(10).catch(() => []),
        api.getUsageTimeseries(14).catch(() => []),
      ]);
      setSummary(sumRes);
      setProviders(provRes);
      setRecentEvents(logsRes);
      setTimeseries(tsRes);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
    const timer = setInterval(loadData, 10000);
    return () => clearInterval(timer);
  }, []);

  const totalRequests = summary?.total_requests || 0;
  const totalTokens = summary?.total_tokens || 0;
  const totalCost = summary?.total_cost || 0;
  const activeProvidersCount = providers.filter((p) => p.status === 'active').length;

  return (
    <div>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem' }}>
        <div>
          <h1 style={{ fontSize: '1.75rem', fontWeight: 700, letterSpacing: '-0.02em' }}>{t('overview.title')}</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
            {t('overview.subtitle')}
          </p>
        </div>
        <button onClick={loadData} className="btn btn-secondary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
          <RefreshCw style={{ width: '14px', height: '14px', animation: loading ? 'spin 1s linear infinite' : 'none' }} />
          {t('common.refresh')}
        </button>
      </div>

      {/* Quickstart Onboarding Guide Banner */}
      <div className="card glass" style={{ marginBottom: '2rem', padding: '1.25rem', borderLeft: '4px solid var(--accent)' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.85rem' }}>
          <div>
            <h3 style={{ fontSize: '1rem', fontWeight: 700, color: 'var(--text-main)' }}>{t('overview.onboarding.title')}</h3>
            <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', marginTop: '0.15rem' }}>{t('overview.onboarding.subtitle')}</p>
          </div>
          <span className="badge badge-active" style={{ fontSize: '0.7rem' }}>v0.1 Production Ready</span>
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))', gap: '0.85rem' }}>
          <a href="/providers" style={{ textDecoration: 'none', color: 'inherit' }}>
            <div className="glass" style={{ padding: '0.85rem', borderRadius: '10px', transition: 'all 0.2s ease', cursor: 'pointer', border: '1px solid var(--border)' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.3rem' }}>
                <Server style={{ width: '16px', height: '16px', color: '#3b82f6' }} />
                <h4 style={{ fontSize: '0.85rem', fontWeight: 600 }}>{t('overview.onboarding.step1Title')}</h4>
              </div>
              <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)', lineHeight: 1.35 }}>{t('overview.onboarding.step1Desc')}</p>
            </div>
          </a>
          <a href="/api-keys" style={{ textDecoration: 'none', color: 'inherit' }}>
            <div className="glass" style={{ padding: '0.85rem', borderRadius: '10px', transition: 'all 0.2s ease', cursor: 'pointer', border: '1px solid var(--border)' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.3rem' }}>
                <KeyRound style={{ width: '16px', height: '16px', color: '#8b5cf6' }} />
                <h4 style={{ fontSize: '0.85rem', fontWeight: 600 }}>{t('overview.onboarding.step2Title')}</h4>
              </div>
              <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)', lineHeight: 1.35 }}>{t('overview.onboarding.step2Desc')}</p>
            </div>
          </a>
          <a href="/usage" style={{ textDecoration: 'none', color: 'inherit' }}>
            <div className="glass" style={{ padding: '0.85rem', borderRadius: '10px', transition: 'all 0.2s ease', cursor: 'pointer', border: '1px solid var(--border)' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.3rem' }}>
                <Zap style={{ width: '16px', height: '16px', color: '#10b981' }} />
                <h4 style={{ fontSize: '0.85rem', fontWeight: 600 }}>{t('overview.onboarding.step3Title')}</h4>
              </div>
              <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)', lineHeight: 1.35 }}>{t('overview.onboarding.step3Desc')}</p>
            </div>
          </a>
        </div>
      </div>

      {/* Metric Cards Grid */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: '1.25rem', marginBottom: '2rem' }}>
        <div className="glass-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <div>
              <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>{t('overview.totalRequests')}</p>
              <h2 style={{ fontSize: '1.75rem', fontWeight: 700, marginTop: '0.35rem', letterSpacing: '-0.02em' }}>
                {totalRequests.toLocaleString()}
              </h2>
            </div>
            <div style={{ padding: '0.6rem', borderRadius: '10px', background: 'rgba(59, 130, 246, 0.15)', color: '#60a5fa' }}>
              <Activity style={{ width: '20px', height: '20px' }} />
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.35rem', marginTop: '1rem', fontSize: '0.75rem', color: '#34d399' }}>
            <Zap style={{ width: '12px', height: '12px' }} />
            <span>Zero-copy passthrough active</span>
          </div>
        </div>

        <div className="glass-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <div>
              <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>{t('overview.activeProviders')}</p>
              <h2 style={{ fontSize: '1.75rem', fontWeight: 700, marginTop: '0.35rem', letterSpacing: '-0.02em' }}>
                {activeProvidersCount} <span style={{ fontSize: '1rem', color: 'var(--text-dim)', fontWeight: 400 }}>/ {providers.length}</span>
              </h2>
            </div>
            <div style={{ padding: '0.6rem', borderRadius: '10px', background: 'rgba(16, 185, 129, 0.15)', color: '#34d399' }}>
              <Server style={{ width: '20px', height: '20px' }} />
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.35rem', marginTop: '1rem', fontSize: '0.75rem', color: 'var(--text-muted)' }}>
            <span>Same-model failover protection</span>
          </div>
        </div>

        <div className="glass-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <div>
              <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>{t('overview.tokens')}</p>
              <h2 style={{ fontSize: '1.75rem', fontWeight: 700, marginTop: '0.35rem', letterSpacing: '-0.02em' }}>
                {(totalTokens / 1000).toFixed(1)}k
              </h2>
            </div>
            <div style={{ padding: '0.6rem', borderRadius: '10px', background: 'rgba(139, 92, 246, 0.15)', color: '#c084fc' }}>
              <KeyRound style={{ width: '20px', height: '20px' }} />
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.35rem', marginTop: '1rem', fontSize: '0.75rem', color: 'var(--text-muted)' }}>
            <span>Prompt: {(summary?.total_prompt_tokens || 0).toLocaleString()}</span>
          </div>
        </div>

        <div className="glass-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <div>
              <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>{t('overview.estCost')}</p>
              <h2 style={{ fontSize: '1.75rem', fontWeight: 700, marginTop: '0.35rem', letterSpacing: '-0.02em' }}>
                ${totalCost.toFixed(4)}
              </h2>
            </div>
            <div style={{ padding: '0.6rem', borderRadius: '10px', background: 'rgba(245, 158, 11, 0.15)', color: '#fbbf24' }}>
              <DollarSign style={{ width: '20px', height: '20px' }} />
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.35rem', marginTop: '1rem', fontSize: '0.75rem', color: '#fbbf24' }}>
            <span>Calculated from token pricing</span>
          </div>
        </div>
      </div>

      {/* Middle Section: Providers Health Board & Recent Request Stream */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.5rem' }}>
        {/* Provider Status Board */}
        <div className="glass-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.25rem' }}>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>Upstream Providers Status</h3>
            <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>3-State Circuit Breaker Enabled</span>
          </div>
          {providers.length === 0 ? (
            <p style={{ color: 'var(--text-dim)', fontSize: '0.875rem', textAlign: 'center', padding: '2rem 0' }}>
              No provider nodes registered yet.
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
                    borderRadius: '8px',
                    background: 'rgba(0, 0, 0, 0.25)',
                    border: '1px solid var(--border)',
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
                    <span className={`badge badge-${p.type}`}>{p.type}</span>
                    <div>
                      <h4 style={{ fontSize: '0.9rem', fontWeight: 600 }}>{p.name}</h4>
                      <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)', fontFamily: 'monospace' }}>{p.base_url}</p>
                    </div>
                  </div>
                  <span className={`badge badge-${p.status}`}>{p.status}</span>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Usage Trends */}
        <div className="glass-card" style={{ marginBottom: '1.5rem' }}>
          <div style={{ padding: '1.25rem 1.5rem', borderBottom: '1px solid var(--border)' }}>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('overview.trends')}</h3>
          </div>
          {timeseries.length === 0 ? (
            <p style={{ color: 'var(--text-dim)', padding: '2rem', textAlign: 'center' }}>{t('overview.noData')}</p>
          ) : (
            <div style={{ padding: '1.25rem 1.5rem' }}>
              <div style={{ display: 'flex', alignItems: 'flex-end', gap: '4px', height: '140px' }}>
                {timeseries.map((p) => {
                  const maxReq = Math.max(...timeseries.map((x) => x.requests), 1);
                  const h = Math.max(4, (p.requests / maxReq) * 130);
                  const errRate = p.requests > 0 ? (p.errors / p.requests) * 100 : 0;
                  return (
                    <div key={p.day} style={{ flex: 1, textAlign: 'center' }} title={`${new Date(p.day).toLocaleDateString()}: ${p.requests} req, $${p.cost.toFixed(2)}, ${errRate.toFixed(0)}% errors`}>
                      <div style={{ height: `${h}px`, borderRadius: '4px 4px 0 0', background: errRate > 5 ? 'linear-gradient(180deg,#f87171,#7f1d1d)' : 'linear-gradient(180deg,#60a5fa,#1d4ed8)' }} />
                    </div>
                  );
                })}
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: '0.5rem' }}>
                <span style={{ fontSize: '0.7rem', color: 'var(--text-dim)' }}>{new Date(timeseries[0].day).toLocaleDateString()}</span>
                <span style={{ fontSize: '0.7rem', color: 'var(--text-dim)' }}>{new Date(timeseries[timeseries.length - 1].day).toLocaleDateString()}</span>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '1rem', marginTop: '1rem' }}>
                <div>
                  <p style={{ fontSize: '0.7rem', color: 'var(--text-muted)' }}>{t('overview.totalRequests')}</p>
                  <p style={{ fontWeight: 700 }}>{timeseries.reduce((s, p) => s + p.requests, 0).toLocaleString()}</p>
                </div>
                <div>
                  <p style={{ fontSize: '0.7rem', color: 'var(--text-muted)' }}>{t('overview.totalCost')}</p>
                  <p style={{ fontWeight: 700, color: '#fbbf24' }}>${timeseries.reduce((s, p) => s + p.cost, 0).toFixed(2)}</p>
                </div>
                <div>
                  <p style={{ fontSize: '0.7rem', color: 'var(--text-muted)' }}>{t('overview.errorRate')}</p>
                  <p style={{ fontWeight: 700, color: '#f87171' }}>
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
        <div className="glass-card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.25rem' }}>
            <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('overview.recent')}</h3>
            <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>{t('overview.latestEvents')}</span>
          </div>
          {recentEvents.length === 0 ? (
            <p style={{ color: 'var(--text-dim)', fontSize: '0.875rem', textAlign: 'center', padding: '2rem 0' }}>
              No request events recorded yet. Send a request to <code>:8080/v1/chat/completions</code>.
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
                    borderRadius: '6px',
                    background: 'rgba(0, 0, 0, 0.2)',
                    fontSize: '0.8rem',
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    <span className={`badge ${evt.status === 'success' ? 'badge-active' : 'badge-unhealthy'}`}>
                      {evt.status}
                    </span>
                    <span style={{ fontFamily: 'monospace', color: 'var(--text-muted)' }}>{evt.request_id?.slice(0, 12)}...</span>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '1rem', color: 'var(--text-muted)' }}>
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

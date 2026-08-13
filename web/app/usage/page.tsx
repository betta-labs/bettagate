'use client';

import React, { useEffect, useState } from 'react';
import { api, UsageSummary, UsageEvent, AppUsageSummary } from '../../lib/api';
import { BarChart3, Clock, KeyRound, ShieldCheck, Activity, RefreshCw } from 'lucide-react';
import { useI18n } from '../../lib/i18n';

export default function UsagePage() {
  const { t } = useI18n();
  const [summary, setSummary] = useState<UsageSummary | null>(null);
  const [logs, setLogs] = useState<UsageEvent[]>([]);
  const [appBreakdown, setAppBreakdown] = useState<AppUsageSummary[]>([]);
  const [loading, setLoading] = useState(true);

  const loadData = async () => {
    setLoading(true);
    try {
      const [sumRes, logsRes, appRes] = await Promise.all([
        api.getUsageSummary().catch(() => null),
        api.getRequestLogs(50).catch(() => []),
        api.getAppUsageBreakdown().catch(() => []),
      ]);
      setSummary(sumRes);
      setLogs(logsRes);
      setAppBreakdown(appRes);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  return (
    <div>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem' }}>
        <div>
          <h1 style={{ fontSize: '1.75rem', fontWeight: 700, letterSpacing: '-0.02em' }}>{t('usage.title')}</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
            {t('usage.subtitle')}
          </p>
        </div>
        <button onClick={loadData} className="btn btn-secondary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
          <RefreshCw style={{ width: '14px', height: '14px', animation: loading ? 'spin 1s linear infinite' : 'none' }} />
          Refresh Logs
        </button>
      </div>

      {/* Summary Cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: '1.25rem', marginBottom: '2rem' }}>
        <div className="glass-card">
          <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>Total Requests</p>
          <h2 style={{ fontSize: '1.6rem', fontWeight: 700, marginTop: '0.35rem' }}>
            {(summary?.total_requests || 0).toLocaleString()}
          </h2>
        </div>
        <div className="glass-card">
          <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>Prompt Tokens</p>
          <h2 style={{ fontSize: '1.6rem', fontWeight: 700, marginTop: '0.35rem', color: '#60a5fa' }}>
            {(summary?.total_prompt_tokens || 0).toLocaleString()}
          </h2>
        </div>
        <div className="glass-card">
          <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>Completion Tokens</p>
          <h2 style={{ fontSize: '1.6rem', fontWeight: 700, marginTop: '0.35rem', color: '#c084fc' }}>
            {(summary?.total_completion_tokens || 0).toLocaleString()}
          </h2>
        </div>
        <div className="glass-card">
          <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>Total Cost (USD)</p>
          <h2 style={{ fontSize: '1.6rem', fontWeight: 700, marginTop: '0.35rem', color: '#fbbf24' }}>
            ${(summary?.total_cost || 0).toFixed(4)}
          </h2>
        </div>
      </div>

      {/* Cost by Application */}
      <div className="glass-card" style={{ padding: 0, overflow: 'hidden', marginBottom: '1.5rem' }}>
        <div style={{ padding: '1.25rem 1.5rem', borderBottom: '1px solid var(--border)' }}>
          <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('usage.costByApp')}</h3>
        </div>
        {appBreakdown.length === 0 ? (
          <p style={{ color: 'var(--text-dim)', padding: '2rem', textAlign: 'center' }}>
            {t('usage.noAppAttribution')}
          </p>
        ) : (
          <table className="data-table">
            <thead>
              <tr>
                <th>{t('common.name')}</th>
                <th>{t('usage.requests')}</th>
                <th>{t('usage.tokens')}</th>
                <th>{t('usage.cost')}</th>
              </tr>
            </thead>
            <tbody>
              {appBreakdown.map((a, i) => (
                <tr key={a.application_id || i}>
                  <td style={{ fontWeight: 600 }}>{a.app_name || 'unknown'}</td>
                  <td style={{ color: 'var(--text-muted)' }}>{a.total_requests.toLocaleString()}</td>
                  <td style={{ color: 'var(--text-muted)' }}>{a.total_tokens.toLocaleString()}</td>
                  <td style={{ color: '#fbbf24' }}>${a.total_cost.toFixed(4)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* Audit Log Table */}
      <div className="glass-card" style={{ padding: 0, overflow: 'hidden' }}>
        <div style={{ padding: '1.25rem 1.5rem', borderBottom: '1px solid var(--border)', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>{t('usage.logsTitle')}</h3>
          <span style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>No raw prompts or completions stored by default</span>
        </div>

        {loading ? (
          <p style={{ color: 'var(--text-dim)', textAlign: 'center', padding: '3rem 0' }}>Loading logs...</p>
        ) : logs.length === 0 ? (
          <div style={{ padding: '3rem', textAlign: 'center', color: 'var(--text-muted)' }}>
            <BarChart3 style={{ width: '36px', height: '36px', margin: '0 auto 1rem auto', color: 'var(--text-dim)' }} />
            <p style={{ fontSize: '0.95rem', fontWeight: 500 }}>{t('usage.noLogs')}</p>
          </div>
        ) : (
          <table className="data-table">
            <thead>
              <tr>
                <th>{t('usage.requestId')}</th>
                <th>{t('usage.time')}</th>
                <th>{t('common.status')}</th>
                <th>{t('usage.model')}</th>
                <th>{t('usage.tokensInOut')}</th>
                <th>{t('usage.latency')}</th>
              </tr>
            </thead>
            <tbody>
              {logs.map((evt) => (
                <tr key={evt.id}>
                  <td style={{ fontFamily: 'monospace', fontWeight: 600, color: '#60a5fa' }}>
                    {evt.request_id || evt.id.slice(0, 12)}
                  </td>
                  <td style={{ color: 'var(--text-dim)', fontSize: '0.8rem' }}>
                    {new Date(evt.created_at).toLocaleString()}
                  </td>
                  <td>
                    <span className={`badge ${evt.status === 'success' ? 'badge-active' : 'badge-unhealthy'}`}>
                      {evt.status}
                    </span>
                  </td>
                  <td style={{ fontFamily: 'monospace', fontSize: '0.8rem' }}>{evt.model_id || 'default'}</td>
                  <td style={{ fontSize: '0.85rem' }}>
                    <span style={{ color: '#60a5fa' }}>{evt.input_tokens}</span>
                    <span style={{ color: 'var(--text-dim)', margin: '0 0.25rem' }}>/</span>
                    <span style={{ color: '#c084fc' }}>{evt.output_tokens}</span>
                    <span style={{ color: 'var(--text-dim)', fontSize: '0.75rem', marginLeft: '0.5rem' }}>
                      ({evt.total_tokens} total)
                    </span>
                  </td>
                  <td style={{ color: 'var(--text-muted)', fontSize: '0.8rem' }}>
                    {evt.latency_ms ? `${evt.latency_ms} ms` : '-'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}

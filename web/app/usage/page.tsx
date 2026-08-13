'use client';

import React, { useEffect, useState } from 'react';
import { api, UsageSummary, UsageEvent, AppUsageSummary } from '../../lib/api';
import { BarChart3, RefreshCw } from 'lucide-react';
import { useI18n } from '../../lib/i18n';
import { PageHeader } from '../../components/ui/PageHeader';
import { Panel } from '../../components/ui/Panel';
import { Metric } from '../../components/ui/Metric';
import { Mono } from '../../components/ui/Mono';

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
      <PageHeader
        title={t('usage.title')}
        subtitle={t('usage.subtitle')}
        action={
        <button onClick={loadData} className="btn btn-secondary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
          <RefreshCw style={{ width: '14px', height: '14px', animation: loading ? 'spin 1s linear infinite' : 'none' }} />
          Refresh Logs
        </button>
        }
      />

      {/* Summary Metrics — one panel, divide-x columns */}
      <Panel bodyClassName="row-divide" style={{ padding: 0 }}>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)' }}>
          <div style={{ padding: '1.1rem 1.25rem', borderRight: '1px solid var(--border)' }}>
            <Metric label="Total Requests" value={(summary?.total_requests || 0).toLocaleString()} />
          </div>
          <div style={{ padding: '1.1rem 1.25rem', borderRight: '1px solid var(--border)' }}>
            <Metric label="Prompt Tokens" value={(summary?.total_prompt_tokens || 0).toLocaleString()} />
          </div>
          <div style={{ padding: '1.1rem 1.25rem', borderRight: '1px solid var(--border)' }}>
            <Metric label="Completion Tokens" value={(summary?.total_completion_tokens || 0).toLocaleString()} />
          </div>
          <div style={{ padding: '1.1rem 1.25rem' }}>
            <Metric label="Total Cost (USD)" value={`$${(summary?.total_cost || 0).toFixed(4)}`} />
          </div>
        </div>
      </Panel>

      {/* Cost by Application */}
      <Panel title={t('usage.costByApp')} style={{ marginBottom: '1.5rem' }} bodyClassName="" >
        {appBreakdown.length === 0 ? (
          <p style={{ color: 'var(--muted-foreground)', padding: '2rem', textAlign: 'center' }}>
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
                  <td>{a.total_requests.toLocaleString()}</td>
                  <td>{a.total_tokens.toLocaleString()}</td>
                  <td style={{ textAlign: 'right' }}>${a.total_cost.toFixed(4)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>

      {/* Audit Log Table */}
      <Panel
        title={t('usage.logsTitle')}
        actions={<span style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)' }}>No raw prompts or completions stored by default</span>}
      >
        {loading ? (
          <p style={{ color: 'var(--muted-foreground)', textAlign: 'center', padding: '3rem 0' }}>Loading logs...</p>
        ) : logs.length === 0 ? (
          <div style={{ padding: '3rem', textAlign: 'center', color: 'var(--muted-foreground)' }}>
            <BarChart3 style={{ width: '36px', height: '36px', margin: '0 auto 1rem auto', color: 'var(--muted-foreground)' }} />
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
                  <td>
                    <Mono>{evt.request_id || evt.id.slice(0, 12)}</Mono>
                  </td>
                  <td style={{ color: 'var(--muted-foreground)', fontSize: '0.8rem' }}>
                    {new Date(evt.created_at).toLocaleString()}
                  </td>
                  <td>
                    <span className={`badge ${evt.status === 'success' ? 'badge-active' : 'badge-unhealthy'}`}>
                      {evt.status}
                    </span>
                  </td>
                  <td><Mono>{evt.model_id || 'default'}</Mono></td>
                  <td style={{ fontSize: '0.85rem' }}>
                    <span>{evt.input_tokens}</span>
                    <span style={{ color: 'var(--muted-foreground)', margin: '0 0.25rem' }}>/</span>
                    <span>{evt.output_tokens}</span>
                    <span style={{ color: 'var(--muted-foreground)', fontSize: '0.75rem', marginLeft: '0.5rem' }}>
                      ({evt.total_tokens} total)
                    </span>
                  </td>
                  <td style={{ color: 'var(--muted-foreground)', fontSize: '0.8rem' }}>
                    {evt.latency_ms ? `${evt.latency_ms} ms` : '-'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </div>
  );
}

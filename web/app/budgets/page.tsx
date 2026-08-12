'use client';

import React, { useEffect, useState } from 'react';
import { Wallet, Save, Trash2, AlertTriangle, CheckCircle2 } from 'lucide-react';
import { api, Budget, UsageSummary } from '../../lib/api';

const DEFAULT_ORG_ID = '00000000-0000-0000-0000-000000000001';

export default function BudgetsPage() {
  const [budget, setBudget] = useState<Budget | null>(null);
  const [summary, setSummary] = useState<UsageSummary | null>(null);
  const [limit, setLimit] = useState('100');
  const [softRatio, setSoftRatio] = useState('0.8');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const loadData = async () => {
    setLoading(true);
    setError(null);
    try {
      const [budgetRes, sumRes] = await Promise.all([
        api.getBudget(DEFAULT_ORG_ID).catch(() => null),
        api.getUsageSummary().catch(() => null),
      ]);
      const b = budgetRes && 'monthly_limit_usd' in budgetRes ? (budgetRes as Budget) : null;
      setBudget(b);
      setSummary(sumRes);
      if (b) {
        setLimit(String(b.monthly_limit_usd));
        setSoftRatio(String(b.soft_ratio));
      }
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setNotice(null);
    const monthly = parseFloat(limit);
    const ratio = parseFloat(softRatio);
    if (!isFinite(monthly) || monthly <= 0) {
      setError('Monthly budget must be a positive number');
      setSaving(false);
      return;
    }
    if (!isFinite(ratio) || ratio <= 0 || ratio > 1) {
      setError('Soft ratio must be between 0 and 1');
      setSaving(false);
      return;
    }
    try {
      const saved = await api.setBudget({ monthly_limit_usd: monthly, soft_ratio: ratio });
      setBudget(saved);
      setNotice(`Budget saved: $${saved.monthly_limit_usd.toLocaleString()} / month (soft ${Math.round(saved.soft_ratio * 100)}%)`);
      setTimeout(() => setNotice(null), 5000);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm('Remove the monthly budget? Spend will no longer be blocked.')) return;
    try {
      await api.deleteBudget(DEFAULT_ORG_ID);
      setBudget(null);
      setNotice('Budget removed');
      setTimeout(() => setNotice(null), 4000);
    } catch (err: any) {
      setError(err.message);
    }
  };

  const spend = summary?.total_cost || 0;
  const limitVal = budget?.monthly_limit_usd;
  const pct = limitVal && limitVal > 0 ? (spend / limitVal) * 100 : 0;
  const overSoft = limitVal && pct >= (budget?.soft_ratio || 0.8) * 100;
  const overHard = limitVal && pct >= 100;

  return (
    <div>
      <header style={{ marginBottom: '2rem' }}>
        <h1 style={{ fontSize: '1.75rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
          <Wallet style={{ width: '24px', height: '24px', color: '#fbbf24' }} />
          Budget Quotas
        </h1>
        <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
          Monthly financial guardrail: soft warning header at {budget ? Math.round((budget.soft_ratio || 0.8) * 100) : 80}%, hard block at 100%.
        </p>
      </header>

      {error && (
        <div style={{ backgroundColor: 'rgba(239, 68, 68, 0.1)', border: '1px solid rgba(239, 68, 68, 0.3)', padding: '1rem', borderRadius: '8px', color: '#fca5a5', marginBottom: '1.5rem' }}>
          {error}
        </div>
      )}
      {notice && (
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', backgroundColor: 'rgba(52, 211, 153, 0.1)', border: '1px solid rgba(52, 211, 153, 0.3)', padding: '0.85rem 1rem', borderRadius: '8px', color: '#34d399', marginBottom: '1.5rem' }}>
          <CheckCircle2 style={{ width: '16px', height: '16px' }} />
          {notice}
        </div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.5rem' }}>
        {/* Current status */}
        <div className="glass-card">
          <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500 }}>Current Month Spend</p>
          <h2 style={{ fontSize: '1.8rem', fontWeight: 700, marginTop: '0.35rem', color: overHard ? '#f87171' : overSoft ? '#fbbf24' : '#34d399' }}>
            ${spend.toFixed(4)}
          </h2>
          {limitVal ? (
            <>
              <div style={{ height: '8px', borderRadius: '4px', background: 'rgba(255,255,255,0.08)', margin: '1rem 0 0.5rem', overflow: 'hidden' }}>
                <div style={{ width: `${Math.min(pct, 100)}%`, height: '100%', borderRadius: '4px', background: overHard ? '#ef4444' : overSoft ? '#f59e0b' : '#10b981' }} />
              </div>
              <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)' }}>
                {pct.toFixed(1)}% of ${limitVal.toLocaleString()} monthly limit
              </p>
            </>
          ) : (
            <p style={{ fontSize: '0.8rem', color: 'var(--text-dim)', marginTop: '0.75rem' }}>No budget configured — requests are never blocked.</p>
          )}
        </div>

        {/* Config */}
        <div className="glass-card">
          <p style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 500, marginBottom: '1rem' }}>Budget Configuration</p>
          <form onSubmit={handleSave} style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
            <div>
              <label style={{ display: 'block', fontSize: '0.8rem', color: 'var(--text-muted)', marginBottom: '0.35rem' }}>Monthly Limit (USD)</label>
              <input
                type="number"
                min="0"
                step="any"
                value={limit}
                onChange={(e) => setLimit(e.target.value)}
                style={{ width: '100%', padding: '0.65rem 0.85rem', borderRadius: '8px', border: '1px solid var(--border)', background: 'var(--bg-card)', color: 'var(--text-primary)' }}
              />
            </div>
            <div>
              <label style={{ display: 'block', fontSize: '0.8rem', color: 'var(--text-muted)', marginBottom: '0.35rem' }}>Soft Warning Ratio (0–1)</label>
              <input
                type="number"
                min="0.01"
                max="1"
                step="0.01"
                value={softRatio}
                onChange={(e) => setSoftRatio(e.target.value)}
                style={{ width: '100%', padding: '0.65rem 0.85rem', borderRadius: '8px', border: '1px solid var(--border)', background: 'var(--bg-card)', color: 'var(--text-primary)' }}
              />
            </div>
            <div style={{ display: 'flex', gap: '0.75rem' }}>
              <button type="submit" disabled={saving} className="btn btn-primary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
                <Save style={{ width: '14px', height: '14px' }} />
                {saving ? 'Saving…' : 'Save Budget'}
              </button>
              {budget && (
                <button type="button" onClick={handleDelete} className="btn btn-danger" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
                  <Trash2 style={{ width: '14px', height: '14px' }} />
                  Remove
                </button>
              )}
            </div>
          </form>
        </div>
      </div>

      {overSoft && (
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginTop: '1.5rem', padding: '0.85rem 1rem', borderRadius: '8px', background: 'rgba(245, 158, 11, 0.1)', border: '1px solid rgba(245, 158, 11, 0.3)', color: '#fbbf24', fontSize: '0.875rem' }}>
          <AlertTriangle style={{ width: '16px', height: '16px' }} />
          {overHard ? 'Hard limit reached — gateway blocks further requests for this organization.' : 'Soft threshold reached — clients receive an X-Budget-Warning header.'}
        </div>
      )}

      <p style={{ color: 'var(--text-dim)', fontSize: '0.75rem', marginTop: '1.5rem' }}>
        {loading ? 'Loading…' : `Organization: ${DEFAULT_ORG_ID}`}
      </p>
    </div>
  );
}

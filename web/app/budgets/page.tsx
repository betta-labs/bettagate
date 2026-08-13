'use client';

import React, { useEffect, useState } from 'react';
import { Wallet, Save, Trash2, AlertTriangle, CheckCircle2 } from 'lucide-react';
import { api, Budget, UsageSummary } from '../../lib/api';
import { useI18n } from '../../lib/i18n';
import { useToast } from '../../components/ui';

const DEFAULT_ORG_ID = '00000000-0000-0000-0000-000000000001';

export default function BudgetsPage() {
  const { t } = useI18n();
  const [budget, setBudget] = useState<Budget | null>(null);
  const [summary, setSummary] = useState<UsageSummary | null>(null);
  const [limit, setLimit] = useState('100');
  const [softRatio, setSoftRatio] = useState('0.8');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const toast = useToast();

  const loadData = async () => {
    setLoading(true);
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
      toast.error(err.message);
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
    const monthly = parseFloat(limit);
    const ratio = parseFloat(softRatio);
    if (!isFinite(monthly) || monthly <= 0) {
      toast.error('Monthly budget must be a positive number');
      setSaving(false);
      return;
    }
    if (!isFinite(ratio) || ratio <= 0 || ratio > 1) {
      toast.error('Soft ratio must be between 0 and 1');
      setSaving(false);
      return;
    }
    try {
      const saved = await api.setBudget({ monthly_limit_usd: monthly, soft_ratio: ratio });
      setBudget(saved);
      toast.success(`Budget saved: $${saved.monthly_limit_usd.toLocaleString()} / month (soft ${Math.round(saved.soft_ratio * 100)}%)`);
    } catch (err: any) {
      toast.error(err.message);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    try {
      await api.deleteBudget(DEFAULT_ORG_ID);
      setBudget(null);
      toast.success('Budget removed');
    } catch (err: any) {
      toast.error(err.message || 'Delete failed');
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
          <Wallet style={{ width: '24px', height: '24px', color: 'var(--warning)' }} />
          {t('budgets.title')}
        </h1>
        <p style={{ color: 'var(--muted-foreground)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
          {t('budgets.subtitle')}
        </p>
      </header>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.5rem' }}>
        {/* Current status */}
        <div className="panel">
          <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)', fontWeight: 500 }}>{t('budgets.currentSpend')}</p>
          <h2 style={{ fontSize: '1.8rem', fontWeight: 700, marginTop: '0.35rem', color: overHard ? 'var(--danger)' : overSoft ? 'var(--warning)' : 'var(--success)' }}>
            ${spend.toFixed(4)}
          </h2>
          {limitVal ? (
            <>
              <div style={{ height: '8px', borderRadius: '4px', background: 'var(--surface-sunken)', margin: '1rem 0 0.5rem', overflow: 'hidden' }}>
                <div style={{ width: `${Math.min(pct, 100)}%`, height: '100%', borderRadius: '4px', background: overHard ? 'var(--danger)' : overSoft ? 'var(--warning)' : 'var(--success)' }} />
              </div>
              <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)' }}>
                {pct.toFixed(1)}% of ${limitVal.toLocaleString()} monthly limit
              </p>
            </>
          ) : (
            <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)', marginTop: '0.75rem' }}>{t('budgets.noBudget')}</p>
          )}
        </div>

        {/* Config */}
        <div className="panel">
          <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)', fontWeight: 500, marginBottom: '1rem' }}>{t('budgets.config')}</p>
          <form onSubmit={handleSave} style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
            <div>
              <label style={{ display: 'block', fontSize: '0.8rem', color: 'var(--muted-foreground)', marginBottom: '0.35rem' }}>{t('budgets.monthlyLimit')}</label>
              <input
                type="number"
                min="0"
                step="any"
                value={limit}
                onChange={(e) => setLimit(e.target.value)}
                style={{ width: '100%', padding: '0.65rem 0.85rem', borderRadius: '8px', border: '1px solid var(--border)', background: 'var(--card)', color: 'var(--foreground)' }}
              />
            </div>
            <div>
              <label style={{ display: 'block', fontSize: '0.8rem', color: 'var(--muted-foreground)', marginBottom: '0.35rem' }}>{t('budgets.softRatio')}</label>
              <input
                type="number"
                min="0.01"
                max="1"
                step="0.01"
                value={softRatio}
                onChange={(e) => setSoftRatio(e.target.value)}
                style={{ width: '100%', padding: '0.65rem 0.85rem', borderRadius: '8px', border: '1px solid var(--border)', background: 'var(--card)', color: 'var(--foreground)' }}
              />
            </div>
            <div style={{ display: 'flex', gap: '0.75rem' }}>
              <button type="submit" disabled={saving} className="btn btn-primary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
                <Save style={{ width: '14px', height: '14px' }} />
                {saving ? 'Saving…' : t('budgets.save')}
              </button>
              {budget && (
                <button type="button" onClick={handleDelete} className="btn btn-danger" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
                  <Trash2 style={{ width: '14px', height: '14px' }} />
                  {t('budgets.remove')}
                </button>
              )}
            </div>
          </form>
        </div>
      </div>

      {overSoft && (
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginTop: '1.5rem', padding: '0.85rem 1rem', borderRadius: '8px', background: 'var(--warning-surface)', border: '1px solid var(--warning)', color: 'var(--warning)', fontSize: '0.875rem' }}>
          <AlertTriangle style={{ width: '16px', height: '16px' }} />
          {overHard ? 'Hard limit reached — gateway blocks further requests for this organization.' : 'Soft threshold reached — clients receive an X-Budget-Warning header.'}
        </div>
      )}

      <p style={{ color: 'var(--muted-foreground)', fontSize: '0.75rem', marginTop: '1.5rem' }}>
        {loading ? t('common.loading') : `${t('budgets.org')}: ${DEFAULT_ORG_ID}`}
      </p>
    </div>
  );
}

'use client';

import React, { useEffect, useState } from 'react';
import { LayoutGrid, Plus, Trash2 } from 'lucide-react';
import { api, Application } from '../../lib/api';

export default function ApplicationsPage() {
  const [apps, setApps] = useState<Application[]>([]);
  const [name, setName] = useState('');
  const [type, setType] = useState('');
  const [description, setDescription] = useState('');
  const [budget, setBudget] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = async () => {
    setLoading(true);
    try {
      setApps(await api.getApplications());
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    if (!name) return;
    try {
      await api.createApplication({
        name,
        ...(type ? { type } : {}),
        ...(description ? { description } : {}),
        ...(budget ? { monthly_budget_usd: parseFloat(budget) } : {}),
      });
      setName('');
      setType('');
      setDescription('');
      setBudget('');
      load();
    } catch (err: any) {
      setError(err.message);
    }
  };

  return (
    <div>
      <header style={{ marginBottom: '2rem' }}>
        <h1 style={{ fontSize: '1.75rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
          <LayoutGrid style={{ width: '24px', height: '24px', color: '#a78bfa' }} />
          Applications
        </h1>
        <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
          Logical consumers (CLI, IDE, backend, agent) for per-app cost attribution and budgets.
        </p>
      </header>

      {error && (
        <div style={{ backgroundColor: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)', padding: '1rem', borderRadius: '8px', color: '#fca5a5', marginBottom: '1.5rem' }}>{error}</div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: '1.5rem' }}>
        <div className="glass-card">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Create Application</p>
          <form onSubmit={handleCreate} style={{ display: 'flex', flexDirection: 'column', gap: '0.9rem' }}>
            <input className="form-input" placeholder="Name (e.g. Claude Code)" value={name} onChange={(e) => setName(e.target.value)} required />
            <input className="form-input" placeholder="Type (cli / ide / backend / agent)" value={type} onChange={(e) => setType(e.target.value)} />
            <input className="form-input" placeholder="Description" value={description} onChange={(e) => setDescription(e.target.value)} />
            <input className="form-input" type="number" min="0" step="any" placeholder="Monthly budget USD (optional)" value={budget} onChange={(e) => setBudget(e.target.value)} />
            <button type="submit" className="btn btn-primary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', justifyContent: 'center' }}>
              <Plus style={{ width: '14px', height: '14px' }} /> Create
            </button>
          </form>
        </div>

        <div className="glass-card">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Applications ({apps.length})</p>
          {loading ? (
            <p style={{ color: 'var(--text-dim)' }}>Loading…</p>
          ) : apps.length === 0 ? (
            <p style={{ color: 'var(--text-dim)' }}>No applications yet.</p>
          ) : (
            apps.map((a) => (
              <div key={a.id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.7rem 0', borderBottom: '1px solid var(--border)' }}>
                <div>
                  <p style={{ fontWeight: 600 }}>{a.name}</p>
                  <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)' }}>
                    {a.type || 'app'} · {a.monthly_budget_usd ? `$${a.monthly_budget_usd}/mo` : 'no budget'} · {a.status}
                  </p>
                </div>
                <button onClick={() => { if (confirm(`Delete application "${a.name}"?`)) { api.deleteApplication(a.id).then(load).catch((err: any) => setError(err.message)); } }} style={{ background: 'none', border: 'none', color: '#fb7185', cursor: 'pointer' }}>
                  <Trash2 style={{ width: '16px', height: '16px' }} />
                </button>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}

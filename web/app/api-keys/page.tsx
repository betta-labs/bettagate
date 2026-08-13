'use client';

import React, { useEffect, useState } from 'react';
import { api, APIKey } from '../../lib/api';
import { Plus, KeyRound, Copy, Check, ShieldAlert, X } from 'lucide-react';

export default function APIKeysPage() {
  const [keys, setKeys] = useState<APIKey[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [createdRawKey, setCreatedRawKey] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  // Form
  const [name, setName] = useState('');
  const [prefix, setPrefix] = useState('sk-betta-live');
  const [monthlyBudget, setMonthlyBudget] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const fetchKeys = async () => {
    setLoading(true);
    try {
      const data = await api.getAPIKeys();
      setKeys(data);
    } catch (err: any) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchKeys();
  }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!name) {
      setError('Key name is required');
      return;
    }

    setSubmitting(true);
    try {
      const res = await api.createAPIKey({
        name,
        key_prefix: prefix,
        ...(monthlyBudget ? { monthly_budget_usd: parseFloat(monthlyBudget) } : {}),
      });
      if (res.raw_key) {
        setCreatedRawKey(res.raw_key);
      }
      setShowModal(false);
      setName('');
      setMonthlyBudget('');
      fetchKeys();
    } catch (err: any) {
      setError(err.message || 'Failed to generate key');
    } finally {
      setSubmitting(false);
    }
  };

  const handleRevoke = async (id: string, keyName: string) => {
    if (!confirm(`Are you sure you want to revoke API key "${keyName}"? Applications using this key will immediately lose access.`)) return;
    try {
      await api.revokeAPIKey(id);
      fetchKeys();
    } catch (err: any) {
      alert(err.message);
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem' }}>
        <div>
          <h1 style={{ fontSize: '1.75rem', fontWeight: 700, letterSpacing: '-0.02em' }}>API Key Management</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
            Issue client credentials with 192-bit SHA-256 entropy & constant-time validation
          </p>
        </div>
        <button onClick={() => setShowModal(true)} className="btn btn-primary">
          <Plus style={{ width: '16px', height: '16px' }} />
          Issue New API Key
        </button>
      </div>

      {/* Keys Table Card */}
      <div className="glass-card" style={{ padding: 0, overflow: 'hidden' }}>
        {loading ? (
          <p style={{ color: 'var(--text-dim)', textAlign: 'center', padding: '3rem 0' }}>Loading keys...</p>
        ) : keys.length === 0 ? (
          <div style={{ padding: '3rem', textAlign: 'center', color: 'var(--text-muted)' }}>
            <KeyRound style={{ width: '36px', height: '36px', margin: '0 auto 1rem auto', color: 'var(--text-dim)' }} />
            <p style={{ fontSize: '0.95rem', fontWeight: 500 }}>No API keys issued yet.</p>
            <p style={{ fontSize: '0.8rem', color: 'var(--text-dim)', marginTop: '0.25rem' }}>
              Click "Issue New API Key" above to generate a client credential.
            </p>
          </div>
        ) : (
          <table className="data-table">
            <thead>
              <tr>
                <th>Key Name</th>
                <th>Masked Key</th>
                <th>Status</th>
                <th>Created At</th>
                <th>Last Used</th>
                <th style={{ textAlign: 'right' }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {keys.map((k) => (
                <tr key={k.id}>
                  <td style={{ fontWeight: 600 }}>{k.name}</td>
                  <td style={{ fontFamily: 'monospace', color: 'var(--text-muted)' }}>{k.masked_key}</td>
                  <td>
                    <span className={`badge badge-${k.status}`}>{k.status}</span>
                  </td>
                  <td style={{ color: 'var(--text-dim)', fontSize: '0.8rem' }}>
                    {new Date(k.created_at).toLocaleDateString()}
                  </td>
                  <td style={{ color: 'var(--text-dim)', fontSize: '0.8rem' }}>
                    {k.last_used_at ? new Date(k.last_used_at).toLocaleString() : 'Never'}
                  </td>
                  <td style={{ textAlign: 'right' }}>
                    {k.status === 'active' && (
                      <button
                        onClick={() => handleRevoke(k.id, k.name)}
                        className="btn btn-danger"
                        style={{ padding: '0.25rem 0.6rem', fontSize: '0.75rem' }}
                      >
                        Revoke
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* Issue Key Modal */}
      {showModal && (
        <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0, 0, 0, 0.75)', backdropFilter: 'blur(4px)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <div style={{ backgroundColor: 'var(--bg-modal)', border: '1px solid var(--border)', borderRadius: '12px', width: '440px', padding: '1.75rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.25rem' }}>
              <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>Issue New API Key</h3>
              <button onClick={() => setShowModal(false)} style={{ background: 'none', border: 'none', color: 'var(--text-muted)', cursor: 'pointer' }}>
                <X style={{ width: '18px', height: '18px' }} />
              </button>
            </div>

            {error && (
              <div style={{ padding: '0.65rem 0.85rem', background: 'rgba(244, 63, 94, 0.15)', border: '1px solid rgba(244, 63, 94, 0.3)', borderRadius: '6px', color: '#fb7185', fontSize: '0.8rem', marginBottom: '1rem' }}>
                {error}
              </div>
            )}

            <form onSubmit={handleCreate}>
              <div className="form-group">
                <label className="form-label">Key Name / Client Ident *</label>
                <input
                  className="form-input"
                  placeholder="e.g. Production Mobile App"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                />
              </div>

              <div className="form-group">
                <label className="form-label">Key Prefix</label>
                <input
                  className="form-input"
                  value={prefix}
                  onChange={(e) => setPrefix(e.target.value)}
                  placeholder="sk-betta-live"
                />
              </div>

              <div className="form-group">
                <label className="form-label">Monthly Budget (USD, optional)</label>
                <input
                  className="form-input"
                  type="number"
                  min="0"
                  step="any"
                  placeholder="e.g. 100"
                  value={monthlyBudget}
                  onChange={(e) => setMonthlyBudget(e.target.value)}
                />
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.75rem', marginTop: '1.5rem' }}>
                <button type="button" onClick={() => setShowModal(false)} className="btn btn-secondary">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting ? 'Generating...' : 'Generate API Key'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Raw Key Display Modal (Displayed ONCE on creation) */}
      {createdRawKey && (
        <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0, 0, 0, 0.85)', backdropFilter: 'blur(6px)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 110 }}>
          <div style={{ backgroundColor: 'var(--bg-modal)', border: '1px solid rgba(16, 185, 129, 0.4)', borderRadius: '12px', width: '500px', padding: '2rem', boxShadow: '0 0 40px rgba(16, 185, 129, 0.2)' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', marginBottom: '1rem', color: '#34d399' }}>
              <ShieldAlert style={{ width: '24px', height: '24px' }} />
              <h3 style={{ fontSize: '1.2rem', fontWeight: 600 }}>Save Your API Key Now!</h3>
            </div>
            <p style={{ fontSize: '0.875rem', color: 'var(--text-muted)', marginBottom: '1.25rem' }}>
              This is the only time this secret key will be shown in raw text. Copy and store it securely.
            </p>

            <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', background: 'rgba(0,0,0,0.5)', padding: '0.85rem 1rem', borderRadius: '8px', border: '1px solid var(--border)', marginBottom: '1.5rem' }}>
              <code style={{ flex: 1, fontFamily: 'monospace', color: '#60a5fa', fontSize: '0.9rem', wordBreak: 'break-all' }}>
                {createdRawKey}
              </code>
              <button
                onClick={() => copyToClipboard(createdRawKey)}
                className="btn btn-primary"
                style={{ padding: '0.4rem 0.75rem', fontSize: '0.8rem' }}
              >
                {copied ? <Check style={{ width: '14px', height: '14px' }} /> : <Copy style={{ width: '14px', height: '14px' }} />}
                {copied ? 'Copied' : 'Copy'}
              </button>
            </div>

            <button
              onClick={() => setCreatedRawKey(null)}
              className="btn btn-secondary"
              style={{ width: '100%' }}
            >
              I Have Saved This Key
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

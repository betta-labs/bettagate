'use client';

import React, { useEffect, useState } from 'react';
import { FileText, Plus, Trash2, ChevronDown, ChevronUp } from 'lucide-react';
import { api, Prompt, PromptVersion } from '../../lib/api';
import { useI18n } from '../../lib/i18n';

export default function PromptsPage() {
  const { t } = useI18n();
  const [prompts, setPrompts] = useState<Prompt[]>([]);
  const [name, setName] = useState('');
  const [template, setTemplate] = useState('');
  const [variables, setVariables] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [expanded, setExpanded] = useState<string | null>(null);
  const [versions, setVersions] = useState<PromptVersion[]>([]);
  const [newVersionTemplate, setNewVersionTemplate] = useState('');

  const load = async () => {
    setLoading(true);
    try {
      setPrompts(await api.getPrompts());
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
    if (!name || !template) return;
    try {
      await api.createPrompt({
        name,
        template,
        ...(variables ? { variables: variables.split(',').map((v) => v.trim()).filter(Boolean) } : {}),
      });
      setName('');
      setTemplate('');
      setVariables('');
      load();
    } catch (err: any) {
      setError(err.message);
    }
  };

  const toggleVersions = async (id: string) => {
    if (expanded === id) {
      setExpanded(null);
      return;
    }
    setExpanded(id);
    setNewVersionTemplate('');
    try {
      setVersions(await api.getPromptVersions(id));
    } catch (err: any) {
      setError(err.message);
    }
  };

  const handleAddVersion = async (id: string) => {
    setError(null);
    if (!newVersionTemplate) return;
    try {
      await api.addPromptVersion(id, { template: newVersionTemplate });
      setNewVersionTemplate('');
      setVersions(await api.getPromptVersions(id));
      load();
    } catch (err: any) {
      setError(err.message);
    }
  };

  return (
    <div>
      <header style={{ marginBottom: '2rem' }}>
        <h1 style={{ fontSize: '1.75rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
          <FileText style={{ width: '24px', height: '24px', color: '#34d399' }} />
          {t('prompts.title')}
        </h1>
        <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
          Versioned templates with <code style={{ background: 'rgba(255,255,255,0.08)', padding: '0 0.3rem', borderRadius: '4px' }}>{'{{variable}}'}</code> placeholders.
          Send <code>X-BettaGate-Prompt-ID</code> + <code>X-BettaGate-Prompt-Variables</code> headers to inject.
        </p>
      </header>

      {error && (
        <div style={{ backgroundColor: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)', padding: '1rem', borderRadius: '8px', color: '#fca5a5', marginBottom: '1.5rem' }}>{error}</div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: '1.5rem', alignItems: 'start' }}>
        <div className="glass-card">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>{t('prompts.create')}</p>
          <form onSubmit={handleCreate} style={{ display: 'flex', flexDirection: 'column', gap: '0.9rem' }}>
            <input className="form-input" placeholder="Name (e.g. support-reply)" value={name} onChange={(e) => setName(e.target.value)} required />
            <textarea className="form-input" rows={5} placeholder="Template with {{variable}} placeholders" value={template} onChange={(e) => setTemplate(e.target.value)} required style={{ fontFamily: 'monospace', fontSize: '0.85rem' }} />
            <input className="form-input" placeholder={`${t('prompts.variables')} ${t('common.optional')}`} value={variables} onChange={(e) => setVariables(e.target.value)} />
            <button type="submit" className="btn btn-primary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', justifyContent: 'center' }}>
              <Plus style={{ width: '14px', height: '14px' }} /> Create
            </button>
          </form>
        </div>

        <div className="glass-card">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Prompts ({prompts.length})</p>
          {loading ? (
            <p style={{ color: 'var(--text-dim)' }}>Loading…</p>
          ) : prompts.length === 0 ? (
            <p style={{ color: 'var(--text-dim)' }}>No prompts yet.</p>
          ) : (
            prompts.map((p) => (
              <div key={p.id} style={{ borderBottom: '1px solid var(--border)', padding: '0.75rem 0' }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                  <button onClick={() => toggleVersions(p.id)} style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', textAlign: 'left', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    {expanded === p.id ? <ChevronUp style={{ width: '16px', height: '16px' }} /> : <ChevronDown style={{ width: '16px', height: '16px' }} />}
                    <span style={{ fontWeight: 600 }}>{p.name}</span>
                    <span style={{ fontSize: '0.75rem', color: 'var(--text-dim)' }}>v{p.current_version || 1}</span>
                  </button>
                  <button onClick={() => { if (confirm(`Delete prompt "${p.name}"?`)) { api.deletePrompt(p.id).then(load).catch((err: any) => setError(err.message)); } }} style={{ background: 'none', border: 'none', color: '#fb7185', cursor: 'pointer' }}>
                    <Trash2 style={{ width: '16px', height: '16px' }} />
                  </button>
                </div>
                <p style={{ fontSize: '0.8rem', color: 'var(--text-dim)', marginTop: '0.35rem', whiteSpace: 'pre-wrap', fontFamily: 'monospace' }}>{p.template}</p>

                {expanded === p.id && (
                  <div style={{ marginTop: '0.75rem', paddingLeft: '1.25rem', display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
                    {versions.map((v) => (
                      <div key={v.id} style={{ fontSize: '0.8rem', background: 'rgba(255,255,255,0.04)', padding: '0.5rem 0.75rem', borderRadius: '6px' }}>
                        <span style={{ color: '#34d399', fontWeight: 600 }}>v{v.version}</span>
                        <span style={{ color: 'var(--text-muted)', marginLeft: '0.75rem', whiteSpace: 'pre-wrap', fontFamily: 'monospace' }}>{v.template}</span>
                      </div>
                    ))}
                    <textarea className="form-input" rows={3} placeholder={t('prompts.newVersion')} value={newVersionTemplate} onChange={(e) => setNewVersionTemplate(e.target.value)} style={{ fontFamily: 'monospace', fontSize: '0.8rem' }} />
                    <button onClick={() => handleAddVersion(p.id)} className="btn btn-secondary" style={{ alignSelf: 'flex-start' }}>{t('prompts.saveVersion')}</button>
                  </div>
                )}
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
